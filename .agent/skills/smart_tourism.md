# Skill: Smart Tourism (NGSI-LD & Schema.org)

This guide defines how to model tourism data for interoperability and semantic SEO.

## 1. Schema.org Mapping
Every public entity (Attraction, Hotel, Tour) must have a JSON-LD representation.
- Use `TouristAttraction` for sights.
- Use `LodgingBusiness` for accommodations.
- Use `Tour` for guided experiences.

## 2. NGSI-LD Integration (FIWARE)
For real-time context and Smart City integration:
- **Entities:** Represented as JSON-LD with `@context`.
- **Attributes:** Must distinguish between `Property` (static) and `Relationship` (dynamic).
- **Broker:** Connect services via the FIWARE Scorpio or Orion-LD broker.

## 3. Localization & i18n
- Tourism data must be multilingual.
- Use the `Property` with `lang` sub-attributes in NGSI-LD.
- Database: Use JSONB for localized strings in Postgres.

## 4. Geographic Data
- PostGIS is mandatory for location-based services.
- Always use `Point` format for coordinates.
- Implement "Near me" and "Within bounding box" queries as standard service methods.
