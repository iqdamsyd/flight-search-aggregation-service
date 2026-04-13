# Flight Search Aggregation Service

## Pre-requisites

- **Docker Dekstop**: Required to run the application containers
- **Go 1.25+**: (Optional) To run the application locally without Docker
- **Make**: To run Makefile commands

## How to Run

### Automatic
This command will setup:
- .env file
- Start all applications in docker-compose

```bash
make setup
```

### Manual Step by Step

1.  **Start the Application**:
    ```bash
    make start
    ```

2.  **Restart the Application**:
    ```bash
    make restart
    ```

3.  **Stop the Application**:
    ```bash
    make stop
    ```


### Manual API Testing

**Search Flights:**
```bash
curl -X POST http://localhost:8080/api/v1/flights/search \
  -H "Content-Type: application/json" \
  -d '{
    "origin": "CGK",
    "destination": "DPS",
    "departure_date": "2025-12-15",
    "return_date": null,
    "passengers": 10,
    "cabin_class": "economy",
    "filter_option": {
        "min_price": 1000000,
        "max_price": 2000000,
        "airline": "GA"
    },
    "sort_option": {
        "field": "price",
        "order": "desc"
    }
}'
```

**Available Filter and Sort Options:**

```json
{
  "cabin_class": "string", // economy, business, first
  "departure_date": "string", // YYYY-MM-DD format, example: 2025-12-15
  "origin": "string", // IATA Airport Code, example: CGK
  "destination": "string", // IATA Airport Code, example: DPS
  "filter_option": { // OPTIONAL
    "airline": "string", // airline code, example: GA, JT
    "arrival_time_start": "string", // example: 08:00, overnight flight not supported
    "arrival_time_end": "string", // example: 10:00, overnight flight not supported
    "departure_time_start": "string", // example: 08:00, overnight flight not supported
    "departure_time_end": "string", // example: 10:00, overnight flight not supported
    "min_duration_minutes": 0, // minimum duration in minutes
    "max_duration_minutes": 0, // maximum duration in minutes
    "min_price": 0, 
    "max_price": 0, 
    "min_stops": 0, 
    "max_stops": 0 
  },
  "passengers": 10, // number of passengers max 10
  "sort_option": { // OPTIONAL, default by sort by recommended (best score)
    "field": "string", // price, duration, stops, departure_time, arrival_time, recommended
    "order": "string" // asc, desc
  }
}
```

**Example Request Response**

Request:
```bash
curl --location 'http://localhost:8080/api/v1/flights/search' \
--header 'Content-Type: application/json' \
--data '{
    "origin": "CGK",
    "destination": "DPS",
    "departure_date": "2025-12-15",
    "return_date": null,
    "passengers": 10,
    "cabin_class": "economy",
    "filter_option": {
        "min_price": 1000000,
        "max_price": 2000000,
        "airline": "GA"
    },
    "sort_option": {
        "field": "price",
        "order": "desc"
    }
}'
```

Response:
```json
{
    "search_criteria": {
        "origin": "CGK",
        "destination": "DPS",
        "departure_date": "2025-12-15",
        "passengers": 10,
        "cabin_class": "economy",
        "filter_option": {
            "min_price": 1000000,
            "max_price": 2000000,
            "airline": "GA"
        },
        "sort_option": {
            "field": "price",
            "order": "desc"
        }
    },
    "metadata": {
        "total_results": 13,
        "providers_queried": 4,
        "providers_succeeded": 4,
        "providers_failed": 0,
        "search_time_ms": 228483506,
        "cache_hit": false
    },
    "flights": [
        {
            "id": "GA410_Garuda Indonesia",
            "provider": "Garuda Indonesia",
            "airline": {
                "name": "Garuda Indonesia",
                "code": "GA"
            },
            "flight_number": "GA410",
            "departure": {
                "airport": "CGK",
                "city": "Jakarta",
                "datetime": "2025-12-15T09:30:00+07:00",
                "timestamp": 1765765800
            },
            "arrival": {
                "airport": "DPS",
                "city": "Denpasar",
                "datetime": "2025-12-15T09:30:00+07:00",
                "timestamp": 1765765800
            },
            "duration": {
                "total_minutes": 115,
                "formatted": "1h 55m"
            },
            "stops": 0,
            "price": {
                "amount": 1450000,
                "currency": "IDR"
            },
            "avaliable_seats": 15,
            "cabin_class": "economy",
            "aircraft": "Airbus A330-300",
            "amenities": [
                "wifi",
                "power_outlet",
                "meal",
                "entertainment"
            ],
            "baggage": {
                "carry_on": "7kg",
                "checked": "30kg"
            },
            "score": 0.8
        },
        {
            "id": "GA400_Garuda Indonesia",
            "provider": "Garuda Indonesia",
            "airline": {
                "name": "Garuda Indonesia",
                "code": "GA"
            },
            "flight_number": "GA400",
            "departure": {
                "airport": "CGK",
                "city": "Jakarta",
                "datetime": "2025-12-15T06:00:00+07:00",
                "timestamp": 1765753200
            },
            "arrival": {
                "airport": "DPS",
                "city": "Denpasar",
                "datetime": "2025-12-15T06:00:00+07:00",
                "timestamp": 1765753200
            },
            "duration": {
                "total_minutes": 110,
                "formatted": "1h 50m"
            },
            "stops": 0,
            "price": {
                "amount": 1250000,
                "currency": "IDR"
            },
            "avaliable_seats": 28,
            "cabin_class": "economy",
            "aircraft": "Boeing 737-800",
            "amenities": [
                "wifi",
                "meal",
                "entertainment"
            ],
            "baggage": {
                "carry_on": "7kg",
                "checked": "30kg"
            },
            "score": 0.05
        }
    ]
}
```

Error Response:

- No Flights Found
```json
Status Code: 404
{
    "error": "no flights found"
}
```

- Validation Error
```json
Status Code: 400
{
    "error": "max_price must be greater than min_price"
}
```


## Environment Variables

```env
# HTTP
HTTP_PORT=8080
HTTP_TIMEOUT=30s

# CACHE
CACHE_TTL=1m

# AIRASIA
AIRASIA_PROVIDER_SEARCH_API_URL="mockdata/airasia_search_response.json"
AIRASIA_PROVIDER_TIMEOUT=15s
AIRASIA_PROVIDER_MAX_RETRIES=3
AIRASIA_PROVIDER_RATE_LIMIT_RPS=10

# BATIK AIR
BATIK_AIR_PROVIDER_SEARCH_API_URL="mockdata/batik_air_search_response.json"
BATIK_AIR_PROVIDER_TIMEOUT=15s
BATIK_AIR_PROVIDER_MAX_RETRIES=3
BATIK_AIR_PROVIDER_RATE_LIMIT_RPS=10

# GARUDA
GARUDA_PROVIDER_SEARCH_API_URL="mockdata/garuda_indonesia_search_response.json"
GARUDA_PROVIDER_TIMEOUT=15s
GARUDA_PROVIDER_MAX_RETRIES=3
GARUDA_PROVIDER_RATE_LIMIT_RPS=10

# LION AIR
LION_AIR_PROVIDER_SEARCH_API_URL="mockdata/lion_air_search_response.json"
LION_AIR_PROVIDER_TIMEOUT=15s
LION_AIR_PROVIDER_MAX_RETRIES=3
LION_AIR_PROVIDER_RATE_LIMIT_RPS=10
```


### System Overview

The Flight Search Aggregation Service is a streamlined integration API designed to consolidate travel options into a single unified interface. The system orchestrates data retrieval from multiple airline sources (Lion Air, Batik Air, Garuda Indonesia, and Air Asia) to provide users with a comprehensive view of available flights. Once data is gathered, the service executes a specialized processing pipeline that cleans, filters, and organizes the results. A core feature of the system is its "Best Value" ranking engine, which employs a weighted sum method to evaluate flights based on specific traveler priorities, ensuring that the most balanced options are prioritized.

### Technical Flow
1. **Request Entry**: Search criteria is validated and a unique cache key is generated.
2. **Cache Lookup**: If a valid result exists in memory, it is returned instantly.
3. **Rate Limiting**: If not cached, the aggregator requests tokens from each provider's rate limiter.
4. **Parallel Fetch**: Goroutines execute provider calls simultaneously.
5. **Data Pipeline**: Results are Filtered, Ranked (Best Value), and Sorted.
6. **Store & Respond**: The final result set is cached and delivered to the user.

### Key Components

**Provider Layer:**
Each airline provider adapter is responsible for:
- Rate Limiting: Ensuring outbound traffic stays within configured provider quotas.
- Simulation: Real-world API interactions with specific network latencies and failure probabilities.
- Retry Logic: Executing exponential backoff to handle intermittent provider downtime.
- Normalization: Standardizing diverse data formats into internal DTOs.

**Aggregation Layer:**
- Orchestrating parallel queries to all active airline providers.
- Executing the result merging and deduplication logic.
- Managing the sequential pipeline for filtering, ranking, and sorting flight data based on user-specified criteria.

**Best Value Ranking Logic:**
The service utilizes a Weighted Sum Method to determine the "Best Value" for a flight. This calculation balances multiple factors to ensure the top-ranked flights aren't just the cheapest, but the most convenient.
- Scoring Weights: Factors like Price, Total Duration, and Number of Stops are assigned specific weights.
- Normalization: Raw values (like currency and minutes) are normalized to a consistent scale to ensure fair comparison.
- Sorted Output: Flights are delivered to the user in ascending order of their "Pain Score," where a lower score represents a higher value.

### Performance & Resiliency Enhancements

**In-Memory Caching:** To optimize performance and reduce redundant upstream pressure, the service implements a high-speed caching layer:
- Strategy: Thread-safe sync.Map storage using a composite cache key derived from search criteria (Route, Date, Cabin, Passengers).
- TTL (Time-to-Live): Configurable expiration (default 1 minutes) to ensure data freshness while providing sub-millisecond response times for repeat searches.
- Observability: Search metadata explicitly tracks cache_hit: true/false to provide transparency into the data source.

**Provider Rate Limiting:** The service acts as a responsible consumer of airline APIs by enforcing strict rate limits at the adapter level:
- Algorithm: Implements the Token Bucket algorithm (via golang.org/x/time/rate).
- Granular Control: Each provider is assigned a specific "Requests Per Second" (RPS) limit and burst capacity, preventing the service from being throttled or banned by upstream sources.
- Resiliency: The system is context-aware; if a request is queued by the rate limiter but the overall search context times out, the request is gracefully cancelled to save resources.

