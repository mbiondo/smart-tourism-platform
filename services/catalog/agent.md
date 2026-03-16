# Developer Guide: Catalog Service

Patterns for Smart Tourism asset modeling and Smart City integration.

## 1. Modeling (Schema.org & NGSI-LD)

### Domain Entity (`internal/domain/attraction.go`)
```go
type Attraction struct {
    ID          string
    Name        map[string]string // Multi-language
    Coordinates GeoPoint
    Properties  map[string]interface{} // NGSI properties
}
```

### MongoDB Read-Model (NGSI-LD Compliant)
```json
{
  "id": "urn:ngsi-ld:TouristAttraction:Madrid:Prado",
  "type": "TouristAttraction",
  "name": {
    "type": "Property",
    "value": "Museo del Prado"
  },
  "location": {
    "type": "GeoProperty",
    "value": {
      "type": "Point",
      "coordinates": [-3.6921, 40.4137]
    }
  }
}
```

## 2. Messaging

### Consuming City Data
Update the read-model when sensor data is received.

```go
func (h *CityDataHandler) Handle(msg *nats.Msg) {
    var data events.SensorUpdate
    json.Unmarshal(msg.Data, &data)
    
    // Update MongoDB and notify interested parties
    h.catalogRepo.UpdateDynamicProperty(data.AssetID, "airQuality", data.Value)
}
```

## 3. Architecture Rules
- **Spatial Queries:** Use PostGIS functions in the repository layer (`ST_DWithin`).
- **Indexing:** Ensure MongoDB has 2dsphere indexes for catalog discovery.
- **i18n:** Descriptions should always be handled as maps or localized strings.
