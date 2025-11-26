# **HostListNode**

## **HostData**

`HostData` stores all metadata related to a backend host in the load-balancing system and is **thread-safe** for concurrent updates.

### **Purpose**
Represents:
- Host address
- Maximum capacity or assigned weight
- Current load or active connections
- Whether the host is healthy and allowed to receive traffic

### **Fields**
| Field          | Type        | Description |
|----------------|------------|-------------|
| `Host`         | string     | Hostname or IP of the backend server |
| `HostCapacity` | int        | Maximum load or assigned weight for scheduling |
| `HostLoad`     | int        | Current load on this host |
| `HostState`    | bool       | Whether the host is active/healthy |
| `Mu`           | sync.Mutex | Protects `HostLoad` and `HostState` for thread-safe updates |

### **Source**
```go
package adts

import "sync"

// HostData stores metadata about a single host in the load balancing system.
// Thread-safe: uses a mutex for load and state updates.
type HostData struct {
    Host         string    `json:"Host"`         // Hostname or IP of the backend
    HostCapacity int       `json:"HostCapacity"` // Maximum load the host can handle
    HostLoad     int       `json:"HostLoad"`     // Current load on the host
    HostState    bool      `json:"HostState"`    // Whether the host is healthy and active
    Mu           sync.Mutex `json:"-"`           // Protects HostLoad and HostState
}
## **HostListNode**

`HostListNode` represents a single node in the **circular linked list** used by the load balancer for round-robin and weighted round-robin traversal.

Each node stores host metadata (`HostData`) along with a pointer to the next host in rotation.

---

## **📘 Purpose**

`HostListNode` enables:

- Circular iteration over backend hosts  
- Efficient round-robin scheduling  
- Constant-time movement to the next host  
- Serving as the foundational structure for the load-balancer’s host list  

---

## **🧱 Fields**

| Field        | Type            | Description |
|--------------|------------------|-------------|
| `Data`       | `*HostData`      | Metadata of this host |
| `NextHost`   | `*HostListNode`  | Pointer to the next node in the circular linked list |

---

## **Source**

```go
// HostListNode represents a single node in the circular linked list of hosts.
// Each node stores HostData and a pointer to the next node.
//
// This forms the base structure used by HostList to implement round-robin traversal.
type HostListNode struct {
    Data     *HostData     `json:"Data"`     // Metadata for this host
    NextHost *HostListNode `json:"NextHost"` // Pointer to the next node in the circular list
}
```

[Back](../README)
[Next](./HostList.md)