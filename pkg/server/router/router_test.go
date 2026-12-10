package router

import (
	"context"
	"testing"

	"github.com/gin-gonic/gin"
	kubeeyeinformers "github.com/kubesphere/kubeeye/clients/informers/externalversions/kubeeye"
	v1alpha2informers "github.com/kubesphere/kubeeye/clients/informers/externalversions/kubeeye/v1alpha2"
	"github.com/kubesphere/kubeeye/pkg/kube"
)

type fakeV1alpha2 struct{}

func (fakeV1alpha2) InspectPlans() v1alpha2informers.InspectPlanInformer     { return nil }
func (fakeV1alpha2) InspectResults() v1alpha2informers.InspectResultInformer { return nil }
func (fakeV1alpha2) InspectRules() v1alpha2informers.InspectRuleInformer     { return nil }
func (fakeV1alpha2) InspectTasks() v1alpha2informers.InspectTaskInformer     { return nil }

type fakeFactory struct{}

func (fakeFactory) V1alpha2() v1alpha2informers.Interface { return fakeV1alpha2{} }

func TestDeleteInspectRuleRouteHasNameParam(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	RegisterRouter(context.Background(), engine, &kube.KubernetesClient{}, fakeFactory{})

	want := groupPath + "/inspectrules/:name"
	for _, route := range engine.Routes() {
		if route.Method == "DELETE" && route.Path == want {
			return
		}
	}
	t.Fatalf("DELETE %s route not registered", want)
}

var _ kubeeyeinformers.Interface = fakeFactory{}
