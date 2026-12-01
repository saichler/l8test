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

package t_service

import (
	"sync"
	"time"

	. "github.com/saichler/l8srlz/go/serialize/object"
	"github.com/saichler/l8types/go/ifs"
	"github.com/saichler/l8types/go/testtypes"
	"github.com/saichler/l8utils/go/utils/web"
)

// ServiceRouterArea is the area of the Tests service that is in service router mode
const ServiceRouterArea = byte(3)

// TestServiceRouterHandler is a service in service router mode: transactions on,
// replication off and a replication count of 1.
type TestServiceRouterHandler struct {
	TestServiceBase
	delay    time.Duration
	delayMtx sync.RWMutex
}

func (this *TestServiceRouterHandler) Activate(sla *ifs.ServiceLevelAgreement, vnic ifs.IVNic) error {
	this.name = sla.Args()[0].(string)
	return nil
}

// SetDelay sets how long each POST takes.
func (this *TestServiceRouterHandler) SetDelay(delay time.Duration) {
	this.delayMtx.Lock()
	defer this.delayMtx.Unlock()
	this.delay = delay
}

func (this *TestServiceRouterHandler) postDelay() time.Duration {
	this.delayMtx.RLock()
	defer this.delayMtx.RUnlock()
	return this.delay
}

// Reset also clears the delay.
func (this *TestServiceRouterHandler) Reset() {
	this.TestServiceBase.Reset()
	this.SetDelay(0)
}

func (this *TestServiceRouterHandler) Post(pb ifs.IElements, vnic ifs.IVNic) ifs.IElements {
	time.Sleep(this.postDelay())
	return this.TestServiceBase.Post(pb, vnic)
}

// Get returns the name of this node, so a test can see which node answered.
func (this *TestServiceRouterHandler) Get(pb ifs.IElements, vnic ifs.IVNic) ifs.IElements {
	resp := this.TestServiceBase.Get(pb, vnic)
	if resp.Error() != nil {
		return resp
	}
	return New(nil, &testtypes.TestProto{MyString: this.name})
}

func (this *TestServiceRouterHandler) TransactionConfig() ifs.ITransactionConfig {
	return this
}

func (this *TestServiceRouterHandler) Replication() bool {
	return false
}

func (this *TestServiceRouterHandler) ReplicationCount() int {
	return 1
}

func (this *TestServiceRouterHandler) KeyOf(elements ifs.IElements, resources ifs.IResources) string {
	return ""
}

func (this *TestServiceRouterHandler) Voter() bool {
	return true
}

func (this *TestServiceRouterHandler) WebService() ifs.IWebService {
	pb := &testtypes.TestProto{}
	webSvr := web.New(ServiceName, ServiceRouterArea, 0)
	webSvr.AddEndpoint(pb, ifs.POST, pb)
	webSvr.AddEndpoint(pb, ifs.PUT, pb)
	webSvr.AddEndpoint(pb, ifs.PATCH, pb)
	webSvr.AddEndpoint(pb, ifs.DELETE, pb)
	webSvr.AddEndpoint(pb, ifs.GET, pb)
	return webSvr
}
