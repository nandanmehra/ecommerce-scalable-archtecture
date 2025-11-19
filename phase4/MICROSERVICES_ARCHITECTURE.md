# Microservices Architecture - Complete Implementation Guide

## 🎯 What is Microservices Architecture?

**Microservices Architecture** = Breaking a monolithic application into smaller, independent services that:
- Each service handles a specific business domain
- Services communicate over network (HTTP, gRPC, message queues)
- Each service can be developed, deployed, and scaled independently
- Services are loosely coupled

---

## 📊 Phase 3 vs Phase 4: Architecture Comparison

### Phase 3: Monolithic Architecture

```
┌─────────────────────────────────┐
│      Monolithic Application     │
│                                 │
│  ┌──────────┐  ┌──────────┐    │
│  │ Products │  │  Orders  │    │
│  │ Handler  │  │ Handler  │    │
│  └──────────┘  └──────────┘    │
│                                 │
│  ┌──────────┐  ┌──────────┐    │
│  │  Users   │  │  Models  │    │
│  │ Handler  │  │          │    │
│  └──────────┘  └──────────┘    │
│                                 │
│  All in one Go application      │
└─────────────────────────────────┘
         │
         ▼
    PostgreSQL + Redis
```

**Characteristics:**
- All code in one codebase
- All functionality in one process
- Shared database
- Deploy everything together
- Scale everything together

---

### Phase 4: Microservices Architecture

```
┌──────────┐  ┌──────────┐  ┌──────────┐
│ Products │  │  Orders  │  │  Users   │
│ Service  │  │ Service  │  │ Service  │
│          │  │          │  │          │
│ Port 8081│  │ Port 8082│  │ Port 8083│
└────┬─────┘  └────┬─────┘  └────┬─────┘
     │             │             │
     │      ┌──────┴──────┐      │
     │      │            │      │
     ▼      ▼            ▼      ▼
┌──────┐ ┌──────┐  ┌──────────┐
│Redis │ │PostgreSQL│ │ RabbitMQ │
│Cache │ │Primary  │ │  Queue   │
└──────┘ └────┬───┘ └──────────┘
              │
              ▼
         ┌──────────┐
         │PostgreSQL│
         │ Replicas │
         └──────────┘
```

**Characteristics:**
- Separate services for each domain
- Each service is independent
- Own database/connection
- Deploy independently
- Scale independently

---

## 🔍 How We Implemented Microservices in Phase 4

### Step 1: Service Separation — Real-Time Example

Suppose a customer places an order from the frontend. In the microservices architecture, here’s what happens in real time:

1. **Products Service** — Manages the product catalog and keeps track of inventory. When the order is placed, this service checks if the items are in stock.
2. **Orders Service** — Responsible for processing the order, generating an order ID, setting the status, and saving order details.
3. **Users Service** — Handles user information and authentication, verifying the customer is valid and allowed to place the order.

**Real-Time Flow:**
- The frontend initiates an order (`POST /api/orders` to Orders Service).
- Orders Service calls Products Service over HTTP/gRPC/REST to verify and reserve stock.
- Orders Service calls Users Service to validate the user and fetch delivery info.
- If all checks pass, Orders Service places the order and may send an event to a message queue (RabbitMQ/Kafka) for inventory update, email notification, etc.
- Products Service listens to the queue to decrement inventory. Email Service listens for “order placed” events to send notifications.

**Result:** Each microservice performs only its domain’s responsibilities, communicates across the network, and can be deployed/managed independently in real time.

**Principle:** Split by business domain/functionality

#### Products Service

**Responsibility:** Product catalog and inventory management

**Code Structure:**
### Data Model: Product

The data model for the Products service defines the structure of a product in the catalog. This is typically represented as a Go struct in `models.go`. For example:

```go
// models.go

type Product struct {
    ID          int64   `json:"id"`          // Unique identifier
    Name        string  `json:"name"`        // Product name
    Description string  `json:"description"` // Product details
    Price       float64 `json:"price"`       // Price (USD)
    Stock       int     `json:"stock"`       // Units in stock
    ImageURL    string  `json:"image_url"`   // Optional: Image of product
}
```

#### Example: Product JSON

When this model is served via API, a sample product may look like:

```json
{
  "id": 101,
  "name": "Laptop Pro 15",
  "description": "A powerful 15-inch laptop for professionals.",
  "price": 1499.99,
  "stock": 20,
  "image_url": "https://example.com/images/laptop-pro-15.jpg"
}
```

**What it handles:**
- GET /api/products - List all products
- GET /api/products/:id - Get product by ID
- POST /api/products - Create product (admin)
- PUT /api/products/:id - Update product (admin)
- DELETE /api/products/:id - Delete product (admin)

**Database:**
- Own connection to PostgreSQL
- Queries `products` table
- Uses Redis for caching

**Example Code:**
```go
// services/products/main.go
package main

import (
    "log"
    "net/http"
    "os"
)

func main() {
    port := os.Getenv("PORT")
    if port == "" {
        port = "8081"  // Products service port
    }

    // Initialize database connection
    db := initDatabase()
    defer db.Close()

    // Initialize Redis cache
    cache := initCache()
    defer cache.Close()

    // Setup routes
    mux := http.NewServeMux()
    mux.HandleFunc("/api/products", getProductsHandler(db, cache))
    mux.HandleFunc("/api/products/", getProductHandler(db, cache))

    log.Printf("🚀 Products Service starting on port %s", port)
    log.Fatal(http.ListenAndServe(":"+port, mux))
}
```

---

#### Orders Service

**Responsibility:** Order processing and management

**Code Structure:**
```
phase4/services/orders/
├── main.go          # Service entry point
├── models.go        # Order data models
├── handlers.go      # HTTP handlers
├── database.go      # Database operations
├── queue.go         # Message queue operations
└── go.mod          # Dependencies
```

**What it handles:**
- POST /api/orders - Create new order
- GET /api/orders/:id - Get order by ID
- GET /api/orders/user/:userId - Get user orders
- PUT /api/orders/:id/status - Update order status

**Database:**
- Own connection to PostgreSQL
- Queries `orders` and `order_items` tables
- Writes to primary database

**Message Queue:**
- Publishes events: `order.created`, `order.completed`
- Subscribes to: `inventory.updated` (from Products Service)

**Example Code:**
```go
// services/orders/main.go
package main

import (
    "log"
    "net/http"
    "os"
)

func main() {
    port := os.Getenv("PORT")
    if port == "" {
        port = "8082"  // Orders service port
    }

    // Initialize database connection
    db := initDatabase()
    defer db.Close()

    // Initialize message queue
    queue := initQueue()
    defer queue.Close()

    // Setup routes
    mux := http.NewServeMux()
    mux.HandleFunc("/api/orders", createOrderHandler(db, queue))
    mux.HandleFunc("/api/orders/", getOrderHandler(db))

    log.Printf("🚀 Orders Service starting on port %s", port)
    log.Fatal(http.ListenAndServe(":"+port, mux))
}
```

---

#### Users Service

**Responsibility:** User management and authentication

**Code Structure:**
```
phase4/services/users/
├── main.go          # Service entry point
├── models.go        # User data models
├── handlers.go      # HTTP handlers
├── database.go      # Database operations
├── auth.go          # Authentication logic
└── go.mod          # Dependencies
```

**What it handles:**
- POST /api/users/register - Register new user
- POST /api/users/login - User login
- GET /api/users/:id - Get user profile
- PUT /api/users/:id - Update user profile
- POST /api/users/logout - User logout

**Database:**
- Own connection to PostgreSQL
- Queries `users` table
- Handles authentication tokens

**Example Code:**
```go
// services/users/main.go
package main

import (
    "log"
    "net/http"
    "os"
)

func main() {
    port := os.Getenv("PORT")
    if port == "" {
        port = "8083"  // Users service port
    }

    // Initialize database connection
    db := initDatabase()
    defer db.Close()

    // Setup routes
    mux := http.NewServeMux()
    mux.HandleFunc("/api/users/register", registerHandler(db))
    mux.HandleFunc("/api/users/login", loginHandler(db))
    mux.HandleFunc("/api/users/", getUserHandler(db))

    log.Printf("🚀 Users Service starting on port %s", port)
    log.Fatal(http.ListenAndServe(":"+port, mux))
}
```

---

### Step 2: Service Communication

**Principle:** Services communicate over network using standard protocols

#### Communication Patterns

**1. Synchronous Communication (HTTP/REST)**

**When to use:**
- Immediate response needed
- Request-response pattern
- Simple queries

**Example: Products Service → Database**
```go
// services/products/handlers.go
func getProductsHandler(db *Database, cache *Cache) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // Check cache first
        if products, err := cache.Get("products:all"); err == nil {
            json.NewEncoder(w).Encode(products)
            return
        }

        // Query database
        products, err := db.GetProducts()
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        // Cache result
        cache.Set("products:all", products, 5*time.Minute)

        json.NewEncoder(w).Encode(products)
    }
}
```

**2. Asynchronous Communication (Message Queue)**

**When to use:**
- Long-running operations
- Event-driven architecture
- Decoupling services

**Example: Orders Service → Message Queue**
```go
// services/orders/handlers.go
func createOrderHandler(db *Database, queue *Queue) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var order Order
        if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        // Create order in database
        orderID, err := db.CreateOrder(order)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        // Publish event to queue (async)
        event := OrderCreatedEvent{
            OrderID: orderID,
            UserID:  order.UserID,
            Total:   order.Total,
            Items:   order.Items,
        }
        queue.Publish("order.created", event)

        // Return immediately (non-blocking)
        json.NewEncoder(w).Encode(map[string]interface{}{
            "order_id": orderID,
            "status":   "created",
        })
    }
}
```

**3. Service-to-Service Communication**

**When to use:**
- Services need data from other services
- Direct API calls

**Example: Orders Service → Products Service**
```go
// services/orders/handlers.go
func createOrderHandler(db *Database, productsClient *http.Client) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var order Order

        // Validate products exist (call Products Service)
        for _, item := range order.Items {
            resp, err := productsClient.Get(
                fmt.Sprintf("http://products:8081/api/products/%d", item.ProductID),
            )
            if err != nil || resp.StatusCode != 200 {
                http.Error(w, "Product not found", http.StatusBadRequest)
                return
            }
        }

        // Create order
        orderID, err := db.CreateOrder(order)
        // ...
    }
}
```

---

### Step 3: Data Consistency

**Principle:** Each service owns its data, but may need data from other services

#### Database Per Service Pattern

**Each service has its own database/tables:**

```
Products Service:
  - products table
  - product_inventory table

Orders Service:
  - orders table
  - order_items table

Users Service:
  - users table
  - user_sessions table
```

**Benefits:**
- Service independence
- Technology flexibility
- Isolated failures
- Independent scaling

**Challenges:**
- Data consistency across services
- Cross-service queries

#### Handling Data Consistency

**1. Eventual Consistency (Recommended)**

**Pattern:** Services update their own data, then publish events

**Example: Order Creation**
```
1. Orders Service: Create order in orders table
2. Orders Service: Publish "order.created" event
3. Products Service: Receives event, updates inventory
4. Users Service: Receives event, updates user stats
```

**Code:**
```go
// services/orders/handlers.go
func createOrderHandler(db *Database, queue *Queue) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // 1. Create order (transaction)
        tx, _ := db.Begin()
        orderID, _ := tx.CreateOrder(order)
        tx.Commit()

        // 2. Publish event (async)
        queue.Publish("order.created", OrderCreatedEvent{
            OrderID: orderID,
            Items:   order.Items,
        })

        // 3. Return response immediately
        json.NewEncoder(w).Encode(map[string]interface{}{
            "order_id": orderID,
        })
    }
}

// services/products/queue_consumer.go
func consumeOrderEvents(queue *Queue, db *Database) {
    queue.Subscribe("order.created", func(event OrderCreatedEvent) {
        // Update inventory for each item
        for _, item := range event.Items {
            db.UpdateInventory(item.ProductID, -item.Quantity)
        }
    })
}
```

**2. Saga Pattern (For Complex Transactions)**

**Pattern:** Distributed transaction across services

**Example: Order with Payment**
```
1. Orders Service: Create order (pending)
2. Payment Service: Process payment
   - Success → Publish "payment.successful"
   - Failure → Publish "payment.failed"
3. Orders Service: Receives event
   - Success → Update order status to "confirmed"
   - Failure → Cancel order
```

**3. API Composition (For Queries)**

**Pattern:** Aggregate data from multiple services

**Example: Order Details with Product Info**
```go
// services/orders/handlers.go
func getOrderDetailsHandler(db *Database, productsClient *http.Client) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // 1. Get order from Orders Service database
        order, _ := db.GetOrder(orderID)

        // 2. Get product details from Products Service
        for _, item := range order.Items {
            resp, _ := productsClient.Get(
                fmt.Sprintf("http://products:8081/api/products/%d", item.ProductID),
            )
            var product Product
            json.NewDecoder(resp.Body).Decode(&product)
            item.ProductDetails = product
        }

        json.NewEncoder(w).Encode(order)
    }
}
```

---

## 🏗️ Complete Architecture Diagram

```
┌─────────────────────────────────────────────────────────┐
│                    API Gateway (Kong)                    │
│                    Port 80/443                           │
│  - Routing                                              │
│  - Authentication                                       │
│  - Rate Limiting                                        │
└──────────────┬──────────────────────────────────────────┘
               │
       ┌───────┼───────┬──────────┐
       │       │       │          │
       ▼       ▼       ▼          ▼
┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐
│ Products │ │  Orders  │ │  Users   │ │  Other   │
│ Service  │ │ Service  │ │ Service  │ │ Services │
│ :8081    │ │ :8082    │ │ :8083    │ │          │
└────┬─────┘ └────┬─────┘ └────┬─────┘ └────┬─────┘
     │            │             │            │
     │            │             │            │
     │      ┌─────┴─────┐       │            │
     │      │           │       │            │
     ▼      ▼           ▼       ▼            ▼
┌──────┐ ┌──────┐  ┌──────────┐  ┌──────────┐
│Redis │ │PostgreSQL│ │ RabbitMQ │  │  Other   │
│Cache │ │Primary  │ │  Queue   │  │ Services │
└──────┘ └────┬───┘ └──────────┘  └──────────┘
              │
              ▼
         ┌──────────┐
         │PostgreSQL│
         │ Replicas │
         └──────────┘
```

---

## 🔄 Request Flow Examples

### Example 1: Get Products (Simple)

```
1. Client → GET /api/products
   │
   ▼
2. API Gateway
   ├─ Authenticate (JWT)
   ├─ Rate limit check
   └─ Route to Products Service
   │
   ▼
3. Products Service
   ├─ Check Redis cache
   │   └─ Cache HIT → Return (1ms) ✨
   │   └─ Cache MISS → Continue
   ├─ Query PostgreSQL
   ├─ Store in cache
   └─ Return products
   │
   ▼
4. API Gateway → Client
```

### Example 2: Create Order (Complex)

```
1. Client → POST /api/orders
   │
   ▼
2. API Gateway
   ├─ Authenticate user
   └─ Route to Orders Service
   │
   ▼
3. Orders Service
   ├─ Validate request
   ├─ Create order in database (transaction)
   ├─ Publish "order.created" event to queue
   └─ Return order ID (51ms) ✨
   │
   ▼
4. Message Queue (RabbitMQ)
   ├─ Receive "order.created" event
   └─ Distribute to subscribers
   │
   ├─→ Products Service
   │   └─ Update inventory (async)
   │
   └─→ Users Service
       └─ Update user stats (async)
```

---

## 🎯 Key Principles

### 1. Service Independence

**Each service:**
- Own codebase
- Own database
- Own deployment
- Own scaling

**Benefits:**
- Technology flexibility
- Team autonomy
- Isolated failures
- Independent scaling

### 2. Loose Coupling

**Services communicate via:**
- Well-defined APIs
- Message queues
- Event-driven architecture

**Benefits:**
- Services can change independently
- Better fault tolerance
- Easier testing

### 3. High Cohesion

**Each service:**
- Handles related functionality
- Owns its data
- Clear boundaries

**Benefits:**
- Easier to understand
- Easier to maintain
- Better organization

---

## 📊 Benefits of Microservices

### 1. Independent Scaling

```
Products Service: 10 instances (high traffic)
Orders Service:   3 instances (moderate traffic)
Users Service:    2 instances (low traffic)
```

### 2. Technology Flexibility

```
Products Service: Go + PostgreSQL
Orders Service:   Go + PostgreSQL + RabbitMQ
Users Service:    Go + PostgreSQL + MongoDB
```

### 3. Fault Isolation

```
Orders Service fails → Products and Users still work
Products Service fails → Orders and Users still work
```

### 4. Team Autonomy

```
Team A: Works on Products Service
Team B: Works on Orders Service
Team C: Works on Users Service
```

---

## ⚠️ Challenges & Solutions

### Challenge 1: Data Consistency

**Problem:** Data spread across services

**Solution:**
- Eventual consistency
- Saga pattern
- Event sourcing

### Challenge 2: Service Communication

**Problem:** Network latency, failures

**Solution:**
- Retry mechanisms
- Circuit breakers
- Timeouts
- Health checks

### Challenge 3: Complexity

**Problem:** More moving parts

**Solution:**
- API Gateway (single entry point)
- Service discovery
- Monitoring and tracing
- Documentation

---

## ✅ Summary

**Microservices Architecture in Phase 4:**

1. **Service Separation**
   - Products Service (port 8081)
   - Orders Service (port 8082)
   - Users Service (port 8083)

2. **Service Communication**
   - Synchronous: HTTP/REST
   - Asynchronous: Message queues
   - Service-to-service: Direct API calls

3. **Data Consistency**
   - Each service owns its data
   - Eventual consistency via events
   - Saga pattern for complex transactions

4. **Benefits**
   - Independent scaling
   - Technology flexibility
   - Fault isolation
   - Team autonomy

---

**Microservices architecture enables Phase 4 to scale to 10,000+ users with independent, maintainable services!** 🚀

