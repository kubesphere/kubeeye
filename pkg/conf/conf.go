package conf

import (
	"encoding/json"
	corev1 "k8s.io/api/core/v1"
	"os"
	"time"
)

const (
	AppsGroup                = "apps"
	NoGroup                  = ""
	BatchGroup               = "batch"
	RoleGroup                = "rbac.authorization.k8s.io"
	APIVersionV1             = "v1"
	Nodes                    = "nodes"
	Deployments              = "deployments"
	Pods                     = "pods"
	Daemonsets               = "daemonsets"
	Statefulsets             = "statefulsets"
	Jobs                     = "jobs"
	Cronjobs                 = "cronjobs"
	Namespaces               = "namespaces"
	Events                   = "events"
	Roles                    = "roles"
	Clusterroles             = "clusterroles"
	Group                    = "kubeeyeplugins.kubesphere.io"
	Version                  = "v1alpha1"
	Resource                 = "pluginsubscriptions"
	KubeeyeNameSpace         = "kubeeye-system"
	PluginInstalled   string = "installed"
	PluginPause       string = "pause"
	PluginInstalling  string = "installing"
	PluginUninstalled string = "uninstalled"
)

type KubeEyeConfig struct {
	Job     *JobConfig     `json:"job,omitempty"`
	Message *MessageConfig `json:"message,omitempty"`
	// InheritLabelKeys lists label keys (exact match, no values) to copy from
	// InspectPlan onto the K8s resources it produces.
	InheritLabelKeys []string `json:"inheritLabelKeys,omitempty"`
}

// InheritLabels returns the labels among keys from InheritLabelKeys that exist in labels.
func (k *KubeEyeConfig) InheritLabels(labels map[string]string) map[string]string {
	result := map[string]string{}
	for _, key := range k.InheritLabelKeys {
		if v, ok := labels[key]; ok {
			result[key] = v
		}
	}
	return result
}

// InheritLabelsEnv carries inherited labels as JSON into an inspect job pod,
// whose CLI creates result/base-file ConfigMaps.
const InheritLabelsEnv = "INHERIT_LABELS"

func InheritLabelsFromEnv() map[string]string {
	var labels map[string]string
	_ = json.Unmarshal([]byte(os.Getenv(InheritLabelsEnv)), &labels)
	return labels
}

type MessageType string

const (
	AlarmMessage MessageType = "alarm"
	EmailMessage MessageType = "email"
)

type Mode string

const (
	CompleteMode Mode = "complete"
	AbnormalMode Mode = "abnormal"
)

type MessageConfig struct {
	Enable bool        `json:"enable,omitempty"`
	Type   MessageType `json:"type,omitempty"`
	Mode   Mode        `json:"mode,omitempty"`
	Email  EmailConfig `json:"email,omitempty"`
}
type EmailConfig struct {
	Address   string   `json:"address,omitempty"`
	Port      int32    `json:"port,omitempty"`
	Fo        string   `json:"fo,omitempty"`
	To        []string `json:"to,omitempty"`
	SecretKey string   `json:"secretKey,omitempty"`
}

type JobConfig struct {
	ImageConfig  `json:",inline"`
	BackLimit    *int32                      `json:"backLimit,omitempty"`
	Resources    corev1.ResourceRequirements `json:"resources,omitempty"`
	AutoDelTime  *int32                      `json:"autoDelTime,omitempty"`
	MultiCluster map[string]ImageConfig      `json:"multiCluster,omitempty"`
}
type ImageConfig struct {
	Image           string `json:"image,omitempty"`
	ImagePullPolicy string `json:"imagePullPolicy,omitempty"`
}

func (k *KubeEyeConfig) GetClusterJobConfig(clusterName string) *JobConfig {
	if clusterName == "default" || k.Job.MultiCluster == nil {
		return k.Job
	}
	deepConfig := k.Job.DeepCopy()
	multiCluster, ok := k.Job.MultiCluster[clusterName]
	if !ok {
		return k.Job
	}
	deepConfig.Image = multiCluster.Image
	deepConfig.ImagePullPolicy = multiCluster.ImagePullPolicy
	return deepConfig
}

func (j *JobConfig) DeepCopy() *JobConfig {
	j2 := new(JobConfig)
	*j2 = *j
	return j2
}

type MessageEvent struct {
	Title     string
	Content   []byte
	Timestamp time.Time
}

type EventHandler interface {
	HandleMessageEvent(event *MessageEvent)
}
