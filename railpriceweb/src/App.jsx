/* eslint-disable react/prop-types */
import {MapContainer, Marker, Popup, TileLayer, useMap} from 'react-leaflet'
import L from 'leaflet'
import {useEffect, useRef, useState} from 'react'
import {useQuery} from '@tanstack/react-query'
import './App.css'
import {
  formatPriceLine,
  getPointPrices,
  getFilteredPrices,
  getPossiblePointPrices,
  getPossiblePrices,
  getPriceList,
  mapPrices
} from "./utils.jsx";
import {getMarkerColor2} from "./GetMarkerColor.jsx";
import PriceList from './PriceList.jsx'
import SearchBar from './SearchBar.jsx'
import Filters from './Filters.jsx'
import DirectionTabs from './DirectionTabs.jsx'
import {SquareText} from 'lucide-react'
import {useLocation, useNavigate, useParams, useSearchParams} from "react-router-dom";

// Function to create colored marker icon
const createColoredMarker = (color) => {
  return L.divIcon({
    html: `<div style="background-color: ${color}; width: 20px; height: 20px; border-radius: 50%; border: 2px solid white; display: flex; align-items: center; justify-content: center;"></div>`,
    iconSize: [20, 20],
    iconAnchor: [10, 10],
    popupAnchor: [0, -10],
    className: 'map-marker-icon'
  })
}

const createSelectedStationMarker = () => {
  return L.divIcon({
    html: `<div style="width: 54px; height: 54px; background: rgba(255,255,255,0); rgba(239,68,68,0.16); display: flex; align-items: center; justify-content: center; position: relative;"><span style="font-size: 38px; color: #dc2626; line-height: 1; font-weight: 1000; transform: translateY(-1px);">✕</span></div>`,
    iconSize: [54, 54],
    iconAnchor: [27, 27],
    popupAnchor: [0, -27],
    className: 'selected-station-marker'
  })
}

const GREAT_BRITAIN_BOUNDS = [[49.8, -7.7], [58.7, 1.8]]

// Custom component to capture map instance
/* eslint-disable react/prop-types */
function MapController({ mapRef }) {
  const map = useMap()

  useEffect(() => {
    mapRef.current = map
  }, [map, mapRef])

  useEffect(() => {
    const text = `Powered by National Rail Enquiries. This website is a work of fiction. <a href="https://github.com/chris-hououin/railprice" target="_blank">Build ${document.querySelector('meta[name="build-number"]')?.getAttribute('content')}</a> (${document.querySelector('meta[name="feed-name"]')?.getAttribute('content')})`
    map?.attributionControl?.addAttribution(text)
  }, [])

  return null
}
/* eslint-enable react/prop-types */

function App({ direction }) {
  const navigate = useNavigate();
  const { station: pathStation } = useParams();
  const { search } = useLocation();
  const [searchParams] = useSearchParams();
  console.log("pathStation", pathStation);
  console.log("searchParams", searchParams);
  const { iRoute, xRoute, iTicket, xTicket, iSpecial } = Object.fromEntries(searchParams.entries())

  const position = [51.505, -0.09] // Default center (London)
  const mapRef = useRef(null)
  const markerRefs = useRef({})

  const [selectedStation, setSelectedStation] = useState(pathStation)
  const [ticketTypeFilter, setTicketTypeFilter] = useState(['P'])
  const [crossLondonFilter, setCrossLondonFilter] = useState(false)
  const [showPriceList, setShowPriceList] = useState(false)

  useEffect(() => {
    setSelectedStation(pathStation)
  }, [pathStation]);

  const navigateToStation = (nlc) => {
    navigate(`/${direction}/${nlc}${search}`)
  }

  const isDestination = direction === 'dest'

  const handleDirectionChange = (nextIsDestination) => {
    const nextDirection = nextIsDestination ? 'dest' : 'orig'
    if (nextDirection !== direction) {
      navigate(`/${nextDirection}/${selectedStation}${search}`)
    }
  }

  const { data: stations = [] } = useQuery({
    queryKey: ['stations'],
    queryFn: async () => {
      const response = await fetch('stations.json')
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }
      return response.json().then(ss => ss.map(s => ({...s, SearchText: (s.Nlc + s.Crs + s.Name).toLowerCase()})))
    }
  })

  const { data: prices = {}, isLoading: loading, error } = useQuery({
    queryKey: ['prices' + direction + selectedStation],
    queryFn: async () => {
      const response = await fetch(`${direction}/${selectedStation}.json.br`)
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`)
      }

      if (response.headers.get('Content-Encoding') === 'br') {
        return response.json()
      } else {
        const compressedData = await response.blob();

        const ds = new DecompressionStream('brotli');
        const decompressedStream = compressedData.stream().pipeThrough(ds);
        const decompressedResponse = new Response(decompressedStream);

        return decompressedResponse.json();
      }
    }
  })

  console.log("prices", prices);

  const mappedPrices = mapPrices(direction, prices);
  const filteredPrices = getFilteredPrices(mappedPrices, ticketTypeFilter, crossLondonFilter, iRoute, xRoute, iTicket, xTicket, iSpecial);
  const possiblePrices = getPossiblePrices(filteredPrices);
  const pointPrices = getPointPrices(filteredPrices);
  const possiblePointPrices = getPossiblePointPrices(pointPrices);
  const priceList = getPriceList(filteredPrices);

  return (
    <div className="app-container">
      {error && <div className="error-toast">{error}</div>}
      {loading && <div className="loading-toast">Loading prices...</div>}
      <div className="top-controls">
        <DirectionTabs
          isDestination={isDestination}
          onChange={handleDirectionChange}
        />
        <SearchBar
          stations={stations}
          selectedStation={selectedStation}
          setSelectedStation={navigateToStation}
        />
        <Filters
          ticketTypeFilter={ticketTypeFilter}
          setTicketTypeFilter={setTicketTypeFilter}
          crossLondonFilter={crossLondonFilter}
          setCrossLondonFilter={setCrossLondonFilter}
        />
        <button
          type="button"
          className={`price-list-toggle ${showPriceList ? 'active' : ''}`}
          onClick={() => setShowPriceList(!showPriceList)}
          aria-label={showPriceList ? 'Hide price list' : 'Show price list'}
          title="Price list"
        >
          <SquareText size={16} />
        </button>
      </div>

      <MapContainer center={position} zoom={13} className="map">
        <TileLayer
          attribution='&copy; <a href="https://www.openstreetmap.org/copyright" target="_blank">OpenStreetMap</a> contributors'
          url="https://tile.openstreetmap.org/{z}/{x}/{y}.png"
          opacity={0.4}
        />
        <TileLayer
          attribution='&copy; <a href="https://www.openrailwaymap.org/" target="_blank">OpenRailwayMap</a>'
          url="https://tiles.openrailwaymap.org/standard/{z}/{x}/{y}.png"
          opacity={0.6}
          bounds={GREAT_BRITAIN_BOUNDS}
        />
        {selectedStation && stations.filter(s => s.Nlc === selectedStation).map(s => {
          if (s.Lat === 0 && s.Long === 0) return null
          return (
            <Marker
              key={`selected-${s.Nlc}`}
              position={[s.Lat, s.Long]}
              icon={createSelectedStationMarker()}
              zIndexOffset={999}
            />
          )
        })}
        {pointPrices.map(
          point => (
            !(point.point.Lat === 0 && point.point.Long === 0) &&
              <Marker
                key={point.point.Nlc}
                position={[point.point.Lat, point.point.Long]}
                icon={createColoredMarker(getMarkerColor2(point.minPrice, possiblePointPrices))}
                ref={m => { markerRefs.current[point.point.Nlc] = m}}
              >
                <Popup>
                  <div><a style={{ cursor: "pointer", whiteSpace: 'nowrap' }} onClick={() => navigateToStation(point.point.Nlc)}><strong>{point.point.Name} ({point.point.Nlc})</strong></a></div>
                  <div style={{ whiteSpace: 'nowrap' }}>
                    {point.prices.map((price, i) => formatPriceLine(selectedStation, i, point, price, direction))}
                  </div>
                </Popup>
              </Marker>
          )
        )}
        <MapController mapRef={mapRef} />
      </MapContainer>

      <PriceList
        priceList={priceList}
        possiblePrices={possiblePrices}
        mapRef={mapRef}
        markerRefs={markerRefs}
        showPriceList={showPriceList}
      />

    </div>
  )
}

export default App
