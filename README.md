# L8Test

Integration testing framework for the [Layer 8](https://github.com/saichler) distributed networking ecosystem. Validates service orchestration, health propagation, transaction coordination, and replication across a multi-VNet topology.

## What It Tests

L8Test spins up a full distributed topology — 3 VNets connected in a mesh, each with 4 VNics (12 total) — and validates:

- **Health propagation**: Every VNic must see exactly 15 health points (all peers across all VNets)
- **Service discovery**: All 9 service-bearing VNics are discovered by every node
- **Transaction coordination**: Leader election and participant registration across VNets
- **MapReduce**: Participant readiness for distributed map-reduce operations
- **Replication**: Distributed cache replication with configurable replica count

## Project Structure

```
go/
├── infra/
│   ├── t_topology/        # Topology orchestration (VNet mesh, VNic creation, health checks)
│   ├── t_service/         # Three service handler types (stateless, transactional, replicated)
│   ├── t_resources/       # Test data and resource setup
│   └── t_plugin/          # Plugin-based service and registry registration
│       ├── registry/      # Type registration and introspection setup
│       └── service/       # Service handler installation and activation
├── tests/
│   ├── TestInit.go              # Topology setup/teardown
│   └── TestServicePointValid_test.go  # Main health validation test
└── test.sh                # Test runner with coverage reporting
```

## Dependencies

| Module | Purpose |
|--------|---------|
| [l8bus](https://github.com/saichler/l8bus) | Virtual networking (VNet/VNic), health propagation, protocol stack |
| [l8services](https://github.com/saichler/l8services) | Service activation, transactions, replication cache |
| [l8types](https://github.com/saichler/l8types) | Core interfaces (IVNic, IVNet, IResources), test protobuf types |
| [l8reflect](https://github.com/saichler/l8reflect) | Reflection utilities, object cloning |
| [l8srlz](https://github.com/saichler/l8srlz) | Serialization framework |
| [l8utils](https://github.com/saichler/l8utils) | Logging, resource creation, utilities |
| [l8ql](https://github.com/saichler/l8ql) | Query language (transitive) |

## Service Handler Types

The framework exercises three service handler types, each registered at a different service area:

| Handler | Area | Transactions | Replication | Purpose |
|---------|------|:---:|:---:|---------|
| `TestServiceHandler` | 0 | No | No | Basic stateless CRUD |
| `TestServiceTransactionHandler` | 1 | Yes (voter) | No | Distributed transaction coordination |
| `TestServiceReplicationHandler` | 2 | Yes (voter) | Yes (2 replicas) | Full replication with distributed cache |

All handlers support POST, PUT, PATCH, DELETE, and GET operations with atomic counters for tracking invocations.

## Topology

```
VNet-1 (port 20000) ──── VNet-2 (port 30000)
       \                       /
        \                     /
         VNet-3 (port 40000)

Each VNet has 4 VNics:
  - VNics 1-3: Service-bearing (all 3 handler types registered)
  - VNic 4:    No services (observer node)

Total: 3 VNets × 4 VNics = 12 network interfaces
Service-bearing nodes: 9 (3 per VNet × 3 VNets)
Expected health points per VNic: 15
```

### Initialization Sequence

1. Create 3 VNets on designated ports
2. Connect VNets in full mesh (each sees 2 external peers)
3. Wait for VNet connectivity
4. Create 4 VNics per VNet (3 with services, 1 without)
5. Wait for health propagation (15 health points per VNic)
6. Wait for service discovery (9 "Tests" service instances visible to all)
7. Wait for transaction leader election and participant registration
8. Wait for MapReduce participant readiness

## Running Tests

```bash
cd go && ./test.sh
```

The script fetches dependencies, runs tests with coverage, and opens the coverage report.

To run a specific test:

```bash
cd go && go test -run TestServiceValid ./tests/
```

## License

Apache License, Version 2.0 — see [LICENSE](LICENSE) for details.
