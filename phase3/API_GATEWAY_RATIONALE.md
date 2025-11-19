# API Gateway Rationale (Phase 3)

## Why we are NOT using an API Gateway in Phase 3

- **Focus of Phase 3**: Horizontal scaling of a single monolithic service. We add multiple instances behind Nginx, plus middleware for rate limiting, logging, and health/readiness.
- **Sufficient edge**: Nginx already provides the necessary edge capabilities for this phase (reverse proxying, load balancing, TLS termination, health-aware routing).
- **Avoid premature complexity**: Introducing a full API gateway (Kong/Envoy/NGINX Gateway/API Gateway) adds another hop, configuration surface, operational overhead, and cost without delivering proportional value for a single service.
- **Latency and cost**: A gateway adds extra latency and infra components to manage. For one backend service, Nginx + app middleware is leaner and simpler.

## What we achieve without a gateway

- **Load distribution**: Nginx `least_conn` over multiple Go instances.
- **Health-aware traffic**: `/health` and `/ready` keep only healthy instances in rotation.
- **Protection**: In-app per-IP rate limiting to prevent abuse.
- **Observability**: Structured request logging at the app layer.
- **TLS termination**: Can be done at Nginx.

## When to add an API Gateway (Phase 4+)

Add a gateway once needs go beyond a single service or when central policies are required:

- Multiple services/microservices and service-specific routing.
- Centralized auth (OIDC/JWT), API keys, quotas and consumer-based rate limits.
- WAF rules, bot protection, IP allow/deny lists centrally managed.
- API versioning, developer portal, analytics/usage metering, monetization.
- Canary/blue-green traffic shaping, fault injection, advanced retries/timeouts.
- Global rate limiting and request shaping across services and consumers.

## How to evolve to a gateway later

- Keep Nginx at the edge (optional) or let the gateway terminate TLS.
- Insert a gateway (e.g., Kong, Envoy, Gloo, NGINX Gateway) in front of services.
- Move cross-cutting concerns to the gateway (auth, rate-limits, quotas, WAF).
- Keep application instances stateless and focused on business logic.

In short: For Phase 3, Nginx + in-app middleware is the right balance of simplicity and capability. An API Gateway becomes valuable in Phase 4+ when we introduce multiple services and need centralized policies and control.


