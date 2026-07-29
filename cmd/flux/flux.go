package flux

import (
	"context"
	"encoding/json"
	"fmt"

	helmv2 "github.com/fluxcd/helm-controller/api/v2"
	v1 "github.com/fluxcd/kustomize-controller/api/v1"
	"github.com/fluxcd/source-controller/api/v1beta2"
	"gopkg.in/yaml.v2"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type KustomizationStatus struct {
	Name                string `json:"name" yaml:"name"`
	Namespace           string `json:"namespace" yaml:"namespace"`
	HelmRelease         string `json:"helmRelease,omitempty" yaml:"helmRelease,omitempty"`
	ReadyStatus         string `json:"readyStatus" yaml:"readyStatus"`
	LastAppliedRevision string `json:"lastAppliedRevision" yaml:"lastAppliedRevision"`
	Message             string `json:"message,omitempty" yaml:"message,omitempty"`
	Suspended           bool   `json:"suspended" yaml:"suspended"`
}

type HelmReleaseStatus struct {
	Name                  string `json:"name" yaml:"name"`
	Namespace             string `json:"namespace" yaml:"namespace"`
	Chart                 string `json:"chart,omitempty" yaml:"chart,omitempty"`
	ChartVersion          string `json:"chartVersion,omitempty" yaml:"chartVersion,omitempty"`
	ReadyStatus           string `json:"readyStatus" yaml:"readyStatus"`
	LastAttemptedRevision string `json:"lastAttemptedRevision" yaml:"lastAttemptedRevision"`
	Message               string `json:"message,omitempty" yaml:"message,omitempty"`
	Suspended             bool   `json:"suspended" yaml:"suspended"`
}

type FluxStatus struct {
	Kustomizations []KustomizationStatus `json:"kustomizations" yaml:"kustomizations"`
	HelmReleases   []HelmReleaseStatus   `json:"helmReleases" yaml:"helmReleases"`
}

func newFluxClient(config *rest.Config) client.Client {
	_ = v1.AddToScheme(scheme.Scheme)
	_ = v1beta2.AddToScheme(scheme.Scheme)
	_ = helmv2.AddToScheme(scheme.Scheme)

	k8sClient, err := client.New(config, client.Options{Scheme: scheme.Scheme})
	if err != nil {
		panic(err)
	}
	return k8sClient
}

func listOptions(namespace string) []client.ListOption {
	opts := []client.ListOption{}
	if namespace != "" {
		opts = append(opts, client.InNamespace(namespace))
	}
	return opts
}

func getKustomizations(ctx context.Context, k8sClient client.Client, namespace string) []KustomizationStatus {
	var kustomizations v1.KustomizationList

	if err := k8sClient.List(ctx, &kustomizations, listOptions(namespace)...); err != nil {
		panic(err)
	}

	var results []KustomizationStatus

	for _, k := range kustomizations.Items {
		readyStatus := "Unknown"
		message := ""

		for _, cond := range k.Status.Conditions {
			if cond.Type == "Ready" {
				readyStatus = string(cond.Status)
				message = cond.Message
				break
			}
		}

		helmRelease := k.Annotations["meta.helm.sh/release-name"]

		results = append(results, KustomizationStatus{
			Name:                k.Name,
			Namespace:           k.Namespace,
			HelmRelease:         helmRelease,
			ReadyStatus:         readyStatus,
			LastAppliedRevision: k.Status.LastAppliedRevision,
			Message:             message,
			Suspended:           k.Spec.Suspend,
		})
	}

	return results
}

func getHelmReleases(ctx context.Context, k8sClient client.Client, namespace string) []HelmReleaseStatus {
	var helmReleases helmv2.HelmReleaseList

	if err := k8sClient.List(ctx, &helmReleases, listOptions(namespace)...); err != nil {
		panic(err)
	}

	var results []HelmReleaseStatus

	for _, hr := range helmReleases.Items {
		readyStatus := "Unknown"
		message := ""

		for _, cond := range hr.Status.Conditions {
			if cond.Type == "Ready" {
				readyStatus = string(cond.Status)
				message = cond.Message
				break
			}
		}

		chart := ""
		chartVersion := ""
		if hr.Spec.Chart != nil {
			chart = hr.Spec.Chart.Spec.Chart
			chartVersion = hr.Spec.Chart.Spec.Version
		} else if hr.Spec.ChartRef != nil {
			chart = hr.Spec.ChartRef.Name
		}

		results = append(results, HelmReleaseStatus{
			Name:                  hr.Name,
			Namespace:             hr.Namespace,
			Chart:                 chart,
			ChartVersion:          chartVersion,
			ReadyStatus:           readyStatus,
			LastAttemptedRevision: hr.Status.LastAttemptedRevision,
			Message:               message,
			Suspended:             hr.Spec.Suspend,
		})
	}

	return results
}

func printResults(results interface{}, outputFormat string) {
	switch outputFormat {
	case "json":
		out, _ := json.MarshalIndent(results, "", "  ")
		fmt.Println(string(out))
	case "yaml":
		out, _ := yaml.Marshal(results)
		fmt.Println(string(out))
	default:
		fmt.Println("Unsupported format. Use 'json' or 'yaml'.")
	}
}

func ListKustomizationsSTRUCT(config *rest.Config, namespace, outputFormat string) {
	k8sClient := newFluxClient(config)
	printResults(getKustomizations(context.Background(), k8sClient, namespace), outputFormat)
}

func ListHelmReleasesSTRUCT(config *rest.Config, namespace, outputFormat string) {
	k8sClient := newFluxClient(config)
	printResults(getHelmReleases(context.Background(), k8sClient, namespace), outputFormat)
}

func ListFluxSTRUCT(config *rest.Config, namespace, outputFormat string) {
	k8sClient := newFluxClient(config)
	ctx := context.Background()

	report := FluxStatus{
		Kustomizations: getKustomizations(ctx, k8sClient, namespace),
		HelmReleases:   getHelmReleases(ctx, k8sClient, namespace),
	}

	printResults(report, outputFormat)
}
