# 📦 Shipping Tracking Service

Backend service for managing **vessels**, **cargos**, and **cargo tracking states**.

---

## 🧭 Scope

- Creating and querying **vessels**
- Creating **cargos** associated with a vessel
- Initializing and managing **cargo tracking**
- Validating cargo status transitions based on business rules
- Ensuring consistency using transactions
- Providing unit and integration tests

---

## 🏗️ Architecture

The project follows a layered architecture:

```
cmd/api                → application entrypoint
internal/
  app/                 → use cases / services
  domain/              → entities, business rules, domain errors
  adapters/
    http/              → HTTP handlers (OpenAPI)
    db/gorm/           → GORM repositories
    db/migrations/     → SQL migrations
```

### Principles Applied
- Clean Architecture
- Separation of concerns
- Domain independent from infrastructure
- Transactions encapsulated in repositories
- Domain errors mapped to HTTP responses

---

## 🔄 Cargo Tracking Model

Each **Cargo** has:
- A current `status_code`
- A list of tracking events representing its history

All status changes are validated against a **state machine** stored in the database and recorded as immutable tracking events.

---

## 🔁 Cargo Status Transition Flow

Cargo status changes are governed by a **finite state machine** defined in the database.  
Each transition represents a **business rule**, not just a technical change.

Valid transitions are stored in the `cargo_status_transition` table and enforced at runtime.

---

### 1️⃣ Initial State

```
PENDING → IN_TRANSIT
```

- **PENDING**  
  The cargo has been created but has not started its journey.
- **IN_TRANSIT**  
  The cargo has left the origin location.

This is the **initial transition** and does not require a reason code.

---

### 2️⃣ Normal Delivery Flow (Happy Path)

```
IN_TRANSIT
   ↓
AT_DISTRIBUTION_CENTER
   ↓
OUT_FOR_DELIVERY
   ↓
DELIVERED
```

- `IN_TRANSIT → AT_DISTRIBUTION_CENTER`: cargo arrives at the distribution center.
- `AT_DISTRIBUTION_CENTER → OUT_FOR_DELIVERY`: cargo is assigned for last-mile delivery.
- `OUT_FOR_DELIVERY → DELIVERED`: successful delivery.

This represents the **ideal scenario**, without exceptions.

---

### 3️⃣ Failed Delivery Attempt

```
OUT_FOR_DELIVERY → DELIVERY_ATTEMPTED
```

- A delivery attempt was made but could not be completed.
- From this point onward, **a reason code is required**.

---

### 4️⃣ Customer Contacted (Delivery via Depot)

```
DELIVERY_ATTEMPTED
   └──(NOT_HOME_CONTACTED)→ CONTACTED_CUSTOMER
                               ↓
                         DELIVER_TO_DEPOT
                               ↓
                           DELIVERED
```

Explanation:
- The customer was not at home but **was successfully contacted**.
- Delivery is coordinated via a depot.
- The cargo is eventually delivered.

**Rule**
- `DELIVERY_ATTEMPTED → CONTACTED_CUSTOMER` requires  
  `reason_code = NOT_HOME_CONTACTED`.

---

### 5️⃣ Customer Unreachable (Return to Center)

```
DELIVERY_ATTEMPTED
   └──(NOT_HOME_UNREACHABLE)→ UNREACHABLE_CUSTOMER
                                   ↓
                           RETURN_TO_CENTER
                                   ↓
                           OUT_FOR_DELIVERY
```

Explanation:
- The customer was not at home and **could not be contacted**.
- Cargo returns to the distribution center.
- Delivery can be retried later.

**Rules**
- Transitions require `reason_code = NOT_HOME_UNREACHABLE`.
- The flow loops back to `OUT_FOR_DELIVERY` in a controlled manner.

---

### 6️⃣ Guarantees of This Model

This state machine ensures:

- ❌ No invalid jumps (e.g. `PENDING → DELIVERED`)
- ❌ No silent or unjustified transitions
- ✅ Exception paths require explicit reasons
- ✅ Controlled retries without losing traceability
- ✅ Full audit history via tracking events

Each state change:
- Is validated against `cargo_status_transition`
- Creates a record in `cargo_tracking_event`
- Updates the cargo status atomically (transactional)

---

### 7️⃣ Technical Enforcement

Transitions are validated at runtime using:

```go
IsStatusTransitionAllowed(fromStatus, toStatus, reasonCode)
```

Because transitions are stored in the database:
- Business rules can evolve **without code changes**
- The domain remains explicit and auditable
- The system behaves as a true **finite state machine**

---

## 🚀 Running the Project (Docker)

### Requirements
- Docker
- Docker Compose

### Start API + PostgreSQL

```bash
docker compose up --build
```
In this step the project is built, execute unit test, and the database is initialized. 
The API will be available at:

```
http://localhost:8080
```

Database migrations are executed automatically on container startup.

---

## 🧪 Testing

### Unit Tests
Unit tests are executed during the Docker build:

```bash
go test ./...
```

- Do not require a database
- Use mocks (`testify/mock`)
- Cover services and HTTP handlers

### Integration Tests
Integration tests are marked with a build tag:

```go
//go:build integration
```

To run them manually:

```bash
docker compose -f docker-compose.test.yml down -v --remove-orphans                                                                                                                               ✔  at 17:09:12  
docker compose -f docker-compose.test.yml up --build --exit-code-from api
```

Integration tests require a running PostgreSQL instance.

---

## 📬 API (OpenAPI)

The API is defined using OpenAPI, and server code is generated automatically.

Main endpoints:
- `POST /vessels`
- `GET /vessels`
- `POST /cargos`
- `POST /tracking/{cargoId}`
- `GET /tracking/{cargoId}`

---

## 📄 Request Examples

### Create Vessel
```json
{
  "name": "Globex Corporation",
  "capacity": 20000,
  "currentLat": 37.7749,
  "currentLng": -122.4194
}
```

### Create Cargo
```json
{
  "reference": "REF-001",
  "description": "Electronic equipment",
  "vesselId": "VESSEL_UUID"
}
```

### Change Cargo Status
```json
{
  "toStatusCode": "IN_TRANSIT",
  "reasonCode": null,
  "note": "Cargo left warehouse"
}
```

## 🧪 Postman Collection

A Postman collection is included to easily test all API endpoints.

**File:**  
`DeusDeliveryApi.postman_collection.json`

The collection contains:
- Preconfigured requests for **Vessels**, **Cargos**, and **Tracking**
- Environment-ready variables
- Example payloads matching the domain rules
- Correct HTTP methods and paths

You can import it directly into Postman and start testing the API after running:

```bash
docker compose up --build
```


