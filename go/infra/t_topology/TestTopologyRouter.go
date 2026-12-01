/*
 * © 2025 Sharon Aicler (saichler@gmail.com)
 *
 * Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
 * You may obtain a copy of the License at:
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package t_topology

import (
	"strconv"
	"testing"

	"github.com/saichler/l8bus/go/overlay/health"
	. "github.com/saichler/l8test/go/infra/t_resources"
	. "github.com/saichler/l8test/go/infra/t_service"
	. "github.com/saichler/l8types/go/ifs"
)

// RouterHandlerByVnetNum returns the service router handler of a node, or nil
// if the node does not run the test services.
func (this *TestTopology) RouterHandlerByVnetNum(vnetNum, vnicNum int) *TestServiceRouterHandler {
	this.mtx.RLock()
	defer this.mtx.RUnlock()
	vnetPort := int(this.vnetsOrder[vnetNum-1].Resources().SysConfig().VnetPort)
	return this.routerHandlers[AliasOf(vnetPort, vnicNum)]
}

func (this *TestTopology) AllRouterHandlers() []*TestServiceRouterHandler {
	this.mtx.RLock()
	defer this.mtx.RUnlock()
	result := make([]*TestServiceRouterHandler, 0)
	for _, h := range this.routerHandlers {
		result = append(result, h)
	}
	return result
}

// SetReplica changes the replica number of a running node. It sends the same
// health update as keep alive, and returns true when every node has the number.
// A number cannot be cleared, because PATCH skips empty values.
func (this *TestTopology) SetReplica(nic IVNic, replica string) bool {
	config := nic.Resources().SysConfig()
	config.Replica = replica
	err := nic.Unicast(config.RemoteUuid, health.ServiceName, health.ServiceArea(nic.Resources()),
		PATCH, health.BaseHealthStats(nic.Resources()))
	if err != nil {
		Log.Error("Failed to send replica ", replica, " of ", config.LocalAlias, ": ", err.Error())
		return false
	}
	return WaitForCondition(func() bool {
		for _, r := range this.allResources() {
			if !hasReplica(r, config.LocalUuid, replica) {
				return false
			}
		}
		return true
	}, 10, nil, "Not all nodes have replica "+replica+" of "+config.LocalAlias)
}

// WaitForRouter waits until every service node knows the same leader, all the
// participants and all the replica numbers of the service router test service.
func (this *TestTopology) WaitForRouter(t *testing.T) bool {
	return WaitForCondition(this.isRouterReady, 60, t, "The service router test service is not ready")
}

func (this *TestTopology) isRouterReady() bool {
	replicas := make(map[string]string)
	nics := make([]IVNic, 0)
	for vnetNum := 1; vnetNum <= 3; vnetNum++ {
		for vnicNum := 1; vnicNum <= 3; vnicNum++ {
			nic := this.VnicByVnetNum(vnetNum, vnicNum)
			replicas[nic.Resources().SysConfig().LocalUuid] = strconv.Itoa(len(nics))
			nics = append(nics, nic)
		}
	}

	leader := nics[0].Resources().Services().GetLeader(ServiceName, ServiceRouterArea)
	if _, ok := replicas[leader]; !ok {
		return false
	}
	for _, nic := range nics {
		services := nic.Resources().Services()
		if services.GetLeader(ServiceName, ServiceRouterArea) != leader {
			return false
		}
		participants := services.GetParticipants(ServiceName, ServiceRouterArea)
		if len(participants) != len(nics) {
			return false
		}
		for uuid, replica := range replicas {
			if _, ok := participants[uuid]; !ok {
				return false
			}
			if !hasReplica(nic.Resources(), uuid, replica) {
				return false
			}
		}
	}
	return true
}

// allResources returns the resources of all the nodes, including the vnets.
func (this *TestTopology) allResources() []IResources {
	result := make([]IResources, 0)
	for _, nic := range this.AllVnics() {
		result = append(result, nic.Resources())
	}
	for _, vnet := range this.vnetsOrder {
		result = append(result, vnet.Resources())
	}
	return result
}

func hasReplica(r IResources, uuid, replica string) bool {
	hp := health.HealthOf(uuid, r)
	return hp != nil && hp.Replica == replica
}
