# Sharding Explained - Complete Guide

## 🎯 What is Sharding?

**Sharding** = Splitting data across multiple independent databases/nodes, where each node holds a subset of the data.

**Goal:** Scale beyond single database limits by distributing data and load.

---

## 📊 Sharding Strategies

### 1. Range Sharding (Your Understanding)

**How it works:**
- Split data by ranges of a key (like user_id)
- Each shard holds a contiguous range

**Example with 3 shards:**
```
Shard 1: user_id 1 - 1,000,000
Shard 2: user_id 1,000,001 - 2,000,000
Shard 3: user_id 2,000,001 - 3,000,000
```

**Your understanding is correct!** ✅

**Pros:**
- Simple to understand
- Easy range queries (all users 500k-600k in one shard)
- Predictable data location

**Cons:**
- Hotspots (new users all go to highest range)
- Uneven distribution if data not evenly spread
- Rebalancing requires moving data when adding shards

---

### 2. Hash Sharding

**How it works:**
- Use hash function: `shard = hash(user_id) % number_of_shards`
- Distributes data evenly across shards

**Example with 3 shards:**
```
user_id = 12345
hash(12345) = 7890123
7890123 % 3 = 0
→ Goes to Shard 1

user_id = 67890
hash(67890) = 4567890
4567890 % 3 = 2
→ Goes to Shard 3
```

**Pros:**
- Even distribution (no hotspots)
- Simple calculation
- Good for random access

**Cons:**
- Range queries need to check all shards
- Adding/removing shards causes massive rebalancing

---

### 3. Consistent/Rendezvous Hashing

**How it works:**
- Maps keys to nodes using hash ring
- When adding/removing nodes, only nearby keys move
- Minimizes key movement

**Example:**
```
Hash Ring:
[0] -------- [100] -------- [200] -------- [300]
  Shard 1      Shard 2        Shard 3

Add Shard 4 at position 150:
[0] -------- [100] -------- [150] -------- [200] -------- [300]
  Shard 1      Shard 2      Shard 4        Shard 3

Only keys between 100-150 move from Shard 2 to Shard 4
```

**Pros:**
- Minimal key movement when scaling
- Smooth addition/removal of nodes
- Better for distributed systems

**Cons:**
- More complex to implement
- Still some movement (but much less)

---

## 🔑 What are "Keys"?

**Keys** = The identifier used to determine which shard/node to use.

### Types of Keys:

1. **User IDs**
   ```
   user_id = 12345
   → Hash to determine shard
   → Store user data in that shard
   ```

2. **Cache Keys**
   ```
   cache_key = "products:123"
   → Hash to determine which Redis node
   → Store cache in that node
   ```

3. **Entity IDs**
   ```
   order_id = 78901
   → Hash to determine shard
   → Store order in that shard
   ```

4. **Any Partition Key**
   ```
   tenant_id, account_id, email, region_code, etc.
   ```

**In your e-commerce example:**
- **User data:** Shard by `user_id`
- **Orders:** Shard by `user_id` (keep user's orders together)
- **Products:** Could shard by `product_id` or keep in one shard
- **Cache:** Shard cache keys by hash

---

## 🖥️ What are "Nodes"?

**Node** = One instance in a cluster/system.

### Node Types:

1. **Application Servers (Phase 3)**
   ```
   Node 1: Go server on port 8080
   Node 2: Go server on port 8081
   Node 3: Go server on port 8082
   ```

2. **Database Shards**
   ```
   Node 1: PostgreSQL instance (Shard 1)
   Node 2: PostgreSQL instance (Shard 2)
   Node 3: PostgreSQL instance (Shard 3)
   ```

3. **Cache Nodes**
   ```
   Node 1: Redis instance (Shard 1)
   Node 2: Redis instance (Shard 2)
   Node 3: Redis instance (Shard 3)
   ```

**Node = Server/Instance/Container/Pod**
- Can be physical server
- Can be virtual machine
- Can be container (Docker)
- Can be Kubernetes pod
- Can be database instance

**Key Point:** Node is the unit of scaling - add more nodes to scale.

---

## 🔄 Key Movement Explained

### What is "Key Movement"?

**Key Movement** = When a key (user_id, cache key, etc.) needs to be moved from one shard/node to another.

### Why Does It Happen?

**Scenario: Adding a New Shard**

**Before (3 shards):**
```
Shard 1: user_id 1-1M
Shard 2: user_id 1M-2M
Shard 3: user_id 2M-3M
```

**After adding Shard 4:**
```
Shard 1: user_id 1-750k
Shard 2: user_id 750k-1.5M
Shard 3: user_id 1.5M-2.25M
Shard 4: user_id 2.25M-3M  ← New shard
```

**Key Movement:**
- Users 750k-1M: Move from Shard 1 → Shard 2
- Users 1M-1.5M: Move from Shard 2 → Shard 3
- Users 2M-2.25M: Move from Shard 3 → Shard 4
- Users 2.25M-3M: Move from Shard 3 → Shard 4

**Result:** Many keys need to be moved! 😰

---

### Minimizing Key Movement

**Problem with Simple Hash:**
```
3 shards: hash(key) % 3
Add 1 shard: hash(key) % 4

Result: Almost ALL keys change shard!
→ Massive data migration
→ Cache invalidation
→ Downtime risk
```

**Solution: Consistent Hashing**
```
3 shards on hash ring
Add 1 shard at specific position

Result: Only ~25% of keys move to new shard
→ Minimal data migration
→ Less cache invalidation
→ Smooth scaling
```

**Example:**
```
Before (3 shards):
- 1,000,000 users distributed across 3 shards
- ~333,333 users per shard

After adding 1 shard (4 shards):
- With consistent hashing: Only ~250,000 users move
- With simple hash: ~750,000 users move (75%!)
```

**Minimizing = Less movement = Faster scaling = Less disruption**

---

## 📊 Real-World Example

### E-Commerce Sharding Scenario

**Setup:**
- 3 database shards
- Shard by `user_id`

**Shard Distribution:**
```
Shard 1: user_id 1 - 1,000,000
Shard 2: user_id 1,000,001 - 2,000,000
Shard 3: user_id 2,000,001 - 3,000,000
```

**User Request Flow:**
```
1. User 1,500,000 logs in
2. Calculate: 1,500,000 is in range 1,000,001-2,000,000
3. Route to: Shard 2
4. Query Shard 2 for user data
5. Return data
```

**Adding 4th Shard:**
```
Old ranges:
Shard 1: 1 - 1,000,000
Shard 2: 1,000,001 - 2,000,000
Shard 3: 2,000,001 - 3,000,000

New ranges (rebalanced):
Shard 1: 1 - 750,000
Shard 2: 750,001 - 1,500,000
Shard 3: 1,500,001 - 2,250,000
Shard 4: 2,250,001 - 3,000,000

Key Movement:
- Users 750,001-1,000,000: Move from Shard 1 → Shard 2
- Users 1,000,001-1,500,000: Stay in Shard 2
- Users 1,500,001-2,000,000: Move from Shard 2 → Shard 3
- Users 2,000,001-2,250,000: Stay in Shard 3
- Users 2,250,001-3,000,000: Move from Shard 3 → Shard 4
```

**With Consistent Hashing:**
- Only keys near new shard position move
- ~25% of keys move (instead of 75%)
- Much faster rebalancing

---

## 🎯 Key Concepts Summary

### 1. Sharding
- Split data across multiple nodes
- Each node holds subset of data
- Scales beyond single node limits

### 2. Keys
- Identifier used to determine shard
- Can be: user_id, cache_key, order_id, etc.
- Hash function maps key → shard

### 3. Nodes
- One instance in cluster
- Can be: server, VM, container, database instance
- Unit of scaling

### 4. Key Movement
- When key moves from one shard to another
- Happens when adding/removing shards
- Minimizing = less disruption

### 5. Consistent Hashing
- Technique to minimize key movement
- Only nearby keys move when scaling
- Smooth addition/removal of nodes

---

## 🔍 Phase 3 Context

**Current Setup (Phase 3):**
- ✅ Multiple application servers (nodes)
- ✅ Load balancer distributes requests
- ❌ **No sharding** - all servers use same database
- ❌ **No key movement** - not needed yet

**Why No Sharding in Phase 3?**
- Single PostgreSQL database (shared by all servers)
- Single Redis cache (shared by all servers)
- Application servers are stateless
- Database not yet a bottleneck

**When to Add Sharding (Phase 4+)?**
- Database becomes bottleneck
- Data too large for single database
- Need to scale database layer
- Then implement sharding strategy

---

## 📚 Learning Points

1. **Sharding** = Split data across nodes
2. **Keys** = Identifiers (user_id, cache keys, etc.)
3. **Nodes** = Servers/instances in cluster
4. **Key Movement** = Reassigning keys to different shards
5. **Minimizing Movement** = Less disruption when scaling
6. **Consistent Hashing** = Technique to minimize movement

---

**Sharding is a powerful scaling technique, but only needed when single database becomes a bottleneck!** 🚀

