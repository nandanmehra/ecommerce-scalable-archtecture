# Phase 3 - Horizontal Scaling Checklist

## 1) Preconditions
- App is stateless OR session externalized (JWT/Redis/DB).
- Load balancer configured (Nginx) with `/health` and `/ready`.
- DB/Redis pools sized appropriately; timeouts sane.
- Logs/metrics in place (request IDs, p95/p99 latency, error rates).

## 2) When to scale out
- CPU sustained > 70–80% on app nodes for minutes.
- p95 latency rising with QPS; timeouts/retries appear.
- Request backlog/queue length grows; 429 or 5xx increase under load.
- Connection pools (DB/Redis) frequently exhausted.
- Planned traffic spikes (launch, campaign, sale).

## 3) Measure before and after (commands)

App/node basics:
```bash
top -o cpu                 # CPU hotspots
vm_stat; free -m           # Memory pressure (macOS: vm_stat)
sar -n TCP 1 10            # TCP stats (Linux: sysstat)
netstat -an | wc -l        # Socket counts
```

Load testing (pick one):
```bash
# Simple (built-in script)
./scripts/start_instances.sh 3
../loadtest_simple.sh http://localhost/api/products 60 128   # duration, concurrency

# hey (install: brew install hey)
hey -z 60s -c 128 http://localhost/api/products

# ApacheBench
ab -n 20000 -c 200 http://localhost/api/products
```

Latency and errors:
```bash
curl -s http://localhost/health
curl -s http://localhost/ready | jq .

# Grep app logs for slow requests / errors
grep -E \"dur=| 5.. | 429\" app.log | tail -n 100
```

DB health:
```sql
-- Postgres: slow queries
SELECT now(), pid, state, wait_event_type, wait_event, query
FROM pg_stat_activity WHERE state <> 'idle';

-- Index usage / scans
SELECT relname, idx_scan, seq_scan FROM pg_stat_user_tables ORDER BY seq_scan DESC LIMIT 10;
```

## 4) Scale steps
1. Confirm bottleneck is app tier (not DB/Redis/network).
2. Start more instances:
```bash
./scripts/start_instances.sh 3          # or increase count
./scripts/check_instances.sh
```
3. Verify LB health and readiness:
```bash
curl -s http://localhost/health
curl -s http://localhost/ready
```
4. Re-run load test; compare p95/p99 latency, errors, CPU.
5. If DB/Redis saturates, consider:
   - Query/index tuning, read replicas.
   - Caching hot reads.
   - Planning sharding (Phase 4+).

## 5) Target outcomes
- p95 latency within SLO (e.g., < 100 ms for reads).
- Error rate < 1% under expected peak.
- CPU per node < 60% at steady-state peak.
- No persistent pool exhaustion or long queues.

## 6) Rollback/cleanup
```bash
./scripts/stop_instances.sh
sudo systemctl reload nginx    # if LB config changed
```

Tip: Track a baseline dashboard with QPS, p95/p99, 5xx/429, CPU, memory, DB connections. Scaling decisions should be metrics-driven.


