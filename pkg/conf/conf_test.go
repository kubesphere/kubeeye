package conf

import (
	"testing"

	"github.com/ghodss/yaml"
)

func TestInheritLabels(t *testing.T) {
	config := KubeEyeConfig{InheritLabelKeys: []string{"kubesphere.io/workspace"}}
	got := config.InheritLabels(map[string]string{"kubesphere.io/workspace": "system-workspace", "other": "x"})
	if len(got) != 1 || got["kubesphere.io/workspace"] != "system-workspace" {
		t.Fatalf("got %v", got)
	}
	if len((&KubeEyeConfig{}).InheritLabels(map[string]string{"a": "b"})) != 0 {
		t.Fatal("empty key list must inherit nothing")
	}
}

func TestInheritLabelKeysYAML(t *testing.T) {
	for _, data := range []string{
		"inheritLabelKeys: []\njob:\n  image: x",
		"inheritLabelKeys:\n  []\njob:\n  image: x",
		"inheritLabelKeys:\n  - kubesphere.io/workspace\njob:\n  image: x",
	} {
		var kc KubeEyeConfig
		if err := yaml.Unmarshal([]byte(data), &kc); err != nil {
			t.Fatalf("unmarshal %q: %v", data, err)
		}
		if kc.Job == nil {
			t.Fatalf("job lost for %q", data)
		}
	}
}
