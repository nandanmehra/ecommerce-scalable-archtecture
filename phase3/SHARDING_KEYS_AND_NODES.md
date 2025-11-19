# Sharding: Keys and Nodes (Quick Learning Notes)

## What is a key?
- The identifier you partition/route by (e.g., `user_id`, `tenant_id`, `order_id`, cache key like `session:abc123`).
- You apply a strategy (range, hash, consistent/rendezvous hashing) on the key to pick a shard/node.
- The “value” (actual data) associated with that key is stored on that selected node.

## What is a node?
- One participating instance in the cluster that stores/serves a shard of data.
- Can be a physical server, VM, container/pod, or a DB/cache instance.
- Examples:
  - App tier: Go instances behind Nginx (ports 8080/8081/8082).
  - DB tier: PostgreSQL shard instances.
  - Cache tier: Redis cluster nodes.

## Mapping keys to nodes
- Range sharding: `user_id` 1–1M → Shard A; 1,000,001–2M → Shard B; etc.
- Hash sharding: `shard = hash(user_id) % N` → deterministic shard.
- Consistent/rendezvous hashing: place node replicas on a hash ring and map each key to the “closest” node, minimizing movement when nodes change.

## “Minimize key movement” explained
- When adding/removing nodes, only a small fraction of keys should remap to different nodes.
- Why it matters: less data migration, fewer cache misses, fewer client reconnects, faster/safer scaling.
- Modulo hashing moves almost all keys when N changes; consistent/rendezvous hashing moves ≈1/(new node count) of keys.

## Concrete examples
- Database (by user_id): Key `user_id=3` → pick shard → all user 3 rows (profile, orders, addresses) live in that shard’s DB.
- Cache: Key `cart:user:3` → hash to a Redis node → store the cart JSON there.
- Logs/metrics routing: Key `tenant_id` → choose Kafka partition/ClickHouse shard.

## Choosing the key
- Pick a stable, high-cardinality key that groups related data (e.g., `user_id`, `tenant_id`) so most queries hit a single shard.
- Avoid skew/hotspots (hashing helps when ranges get hot).

## Phase 3 context
- We did not shard the DB/cache in Phase 3 (all app nodes share one PostgreSQL + Redis).
- Sharding becomes relevant in Phase 4+ when the DB/cache become bottlenecks or too large for a single instance.


