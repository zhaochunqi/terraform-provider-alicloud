package cloudmonitorservice_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/cloudmonitorservice"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Test Cms AggTaskGroup. >>> Resource test cases, automatically generated.
// Case aggTaskGroup 8019
func TestAccAliCloudCmsAggTaskGroup_basic8019(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_agg_task_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsAggTaskGroupMap8019)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAggTaskGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	toTime := time.Now().AddDate(0, 0, 2).Unix()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsAggTaskGroupBasicDependence8019)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_prometheus_id":  "${alicloud_cms_prometheus_instance.default.0.id}",
					"target_prometheus_id":  "${alicloud_cms_prometheus_instance.default.1.id}",
					"agg_task_group_name":   name,
					"agg_task_group_config": `groups:\n- name: \"node.rules\"\n  interval: \"60s\"\n  rules:\n  - record: \"node_namespace_pod:kube_pod_info:\"\n    expr: \"max(label_replace(kube_pod_info{job=\\\"kubernetes-pods-kube-state-metrics\\\" }, \\\"pod\\\", \\\"$1\\\", \\\"pod\\\", \\\"(.*)\\\")) by (node, namespace, pod, cluster)\"`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_prometheus_id":  acctest.CHECKSET,
						"target_prometheus_id":  acctest.CHECKSET,
						"agg_task_group_name":   name,
						"agg_task_group_config": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"agg_task_group_config": `groups:\n- name: \"node.rules\"\n  interval: \"80s\"\n  rules:\n  - record: \"node_namespace_pod:kube_pod_info:\"\n    expr: \"max(label_replace(kube_pod_info{job=\\\"kubernetes-pods-kube-state-metrics\\\" }, \\\"pod\\\", \\\"$1\\\", \\\"pod\\\", \\\"(.*)\\\")) by (node, namespace, pod, cluster)\"`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"agg_task_group_config": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"agg_task_group_config_type": "RecordingRuleYaml",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"agg_task_group_name": name + "_update",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"agg_task_group_name": name + "_update",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"delay": "60",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"delay": "60",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"description": name,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"description": name,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_retries": "18",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_retries": "18",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"max_run_time_in_seconds": "200",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"max_run_time_in_seconds": "200",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"precheck_string": `{\"policy\":\"skip\",\"prometheusId\":\"` + "${alicloud_cms_prometheus_instance.default.0.id}" + `\",\"query\":\"noPrecheck\",\"threshold\":0.5,\"timeout\":20,\"type\":\"none\"}`,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"precheck_string": acctest.CHECKSET,
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_mode": "Cron",
					"cron_expr":     "0/1 * * * *",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"schedule_mode": "Cron",
						"cron_expr":     "0/1 * * * *",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"cron_expr": "0/2 * * * *",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"cron_expr": "0/2 * * * *",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"schedule_time_expr": "@s",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"schedule_time_expr": "@s",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Stopped",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Stopped",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"status": "Running",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"status": "Running",
					}),
				),
			},
			{
				Config: testAccConfig(map[string]interface{}{
					"to_time": toTime,
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"to_time": acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"agg_task_group_config_type", "override_if_exists"},
			},
		},
	})
}

func TestAccAliCloudCmsAggTaskGroup_basic8019_twin(t *testing.T) {
	var v map[string]interface{}
	resourceId := "alicloud_cms_agg_task_group.default"
	ra := acctest.ResourceAttrInit(resourceId, AliCloudCmsAggTaskGroupMap8019)
	rc := acctest.ResourceCheckInitWithDescribeMethod(resourceId, &v, func() interface{} {
		return cloudmonitorservice.NewCmsServiceV2(acctest.Provider.Meta().(*client.AliyunClient))
	}, "DescribeCmsAggTaskGroup")
	rac := acctest.ResourceAttrCheckInit(rc, ra)
	testAccCheck := rac.ResourceAttrMapUpdateSet()
	rand := tfacctest.RandIntRange(10000, 99999)
	name := fmt.Sprintf("tfacccms%d", rand)
	toTime := time.Now().AddDate(0, 0, 2).Unix()
	testAccConfig := acctest.ResourceTestAccConfig(resourceId, name, AliCloudCmsAggTaskGroupBasicDependence8019)
	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
		},
		Providers:    acctest.SDKProviders,
		CheckDestroy: rac.CheckResourceDestroy(),
		Steps: []resource.TestStep{
			{
				Config: testAccConfig(map[string]interface{}{
					"source_prometheus_id":       "${alicloud_cms_prometheus_instance.default.0.id}",
					"target_prometheus_id":       "${alicloud_cms_prometheus_instance.default.1.id}",
					"agg_task_group_name":        name,
					"agg_task_group_config":      `groups:\n- name: \"node.rules\"\n  interval: \"60s\"\n  rules:\n  - record: \"node_namespace_pod:kube_pod_info:\"\n    expr: \"max(label_replace(kube_pod_info{job=\\\"kubernetes-pods-kube-state-metrics\\\" }, \\\"pod\\\", \\\"$1\\\", \\\"pod\\\", \\\"(.*)\\\")) by (node, namespace, pod, cluster)\"`,
					"agg_task_group_config_type": "RecordingRuleYaml",
					"cron_expr":                  "0/1 * * * *",
					"delay":                      "60",
					"description":                name,
					"max_retries":                "18",
					"max_run_time_in_seconds":    "200",
					"precheck_string":            `{\"policy\":\"skip\",\"prometheusId\":\"` + "${alicloud_cms_prometheus_instance.default.0.id}" + `\",\"query\":\"noPrecheck\",\"threshold\":0.5,\"timeout\":20,\"type\":\"none\"}`,
					"schedule_mode":              "Cron",
					"schedule_time_expr":         "@s",
					"status":                     "Running",
					"to_time":                    toTime,
					"override_if_exists":         "true",
				}),
				Check: resource.ComposeTestCheckFunc(
					testAccCheck(map[string]string{
						"source_prometheus_id":    acctest.CHECKSET,
						"target_prometheus_id":    acctest.CHECKSET,
						"agg_task_group_name":     name,
						"agg_task_group_config":   acctest.CHECKSET,
						"cron_expr":               "0/1 * * * *",
						"delay":                   "60",
						"description":             name,
						"max_retries":             "18",
						"max_run_time_in_seconds": "200",
						"precheck_string":         acctest.CHECKSET,
						"schedule_mode":           "Cron",
						"schedule_time_expr":      "@s",
						"status":                  "Running",
						"to_time":                 acctest.CHECKSET,
					}),
				),
			},
			{
				ResourceName:            resourceId,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"agg_task_group_config_type", "override_if_exists"},
			},
		},
	})
}

var AliCloudCmsAggTaskGroupMap8019 = map[string]string{
	"agg_task_group_id":       acctest.CHECKSET,
	"delay":                   acctest.CHECKSET,
	"max_retries":             acctest.CHECKSET,
	"max_run_time_in_seconds": acctest.CHECKSET,
	"precheck_string":         acctest.CHECKSET,
	"region_id":               acctest.CHECKSET,
	"schedule_mode":           acctest.CHECKSET,
	"schedule_time_expr":      acctest.CHECKSET,
	"status":                  acctest.CHECKSET,
}

func AliCloudCmsAggTaskGroupBasicDependence8019(name string) string {
	return fmt.Sprintf(`
variable "name" {
    default = "%s"
}

resource "alicloud_log_project" "default" {
  project_name = var.name
}

resource "alicloud_cms_workspace" "default" {
  workspace_name = var.name
  sls_project    = alicloud_log_project.default.project_name
}

resource "alicloud_cms_prometheus_instance" "default" {
  count                    = 2
  prometheus_instance_name = "${var.name}_${count.index}"
  workspace                = alicloud_cms_workspace.default.id
}
`, name)
}

// TestUnitCmsAggTaskGroupConfigDiffSuppress covers agg_task_group_config diff
// suppression: only semantically equivalent YAML may be suppressed. A configured
// cron_expr must not swallow real YAML changes on an existing resource.
func TestUnitCmsAggTaskGroupConfigDiffSuppress(t *testing.T) {
	registered := unitTestProviderResources()["alicloud_cms_agg_task_group"]
	if registered == nil {
		t.Fatal("alicloud_cms_agg_task_group is not declared in cloudmonitorservice.ServicePackage")
	}
	suppress := registered.Schema["agg_task_group_config"].DiffSuppressFunc
	if suppress == nil {
		t.Fatal("agg_task_group_config has no DiffSuppressFunc")
	}

	yaml60 := "groups:\n- name: \"node.rules\"\n  interval: \"60s\"\n  rules:\n  - record: \"node_namespace_pod:kube_pod_info:\"\n    expr: \"max(kube_pod_info) by (node)\"\n"
	yaml80 := "groups:\n- name: \"node.rules\"\n  interval: \"80s\"\n  rules:\n  - record: \"node_namespace_pod:kube_pod_info:\"\n    expr: \"max(kube_pod_info) by (node)\"\n"
	yaml60Reordered := "groups:\n- rules:\n  - expr: \"max(kube_pod_info) by (node)\"\n    record: \"node_namespace_pod:kube_pod_info:\"\n  interval: \"60s\"\n  name: \"node.rules\"\n"

	cases := []struct {
		name     string
		cronExpr string
		old      string
		new      string
		want     bool
	}{
		{
			name: "equivalent YAML is suppressed",
			old:  yaml60,
			new:  yaml60Reordered,
			want: true,
		},
		{
			name: "changed YAML is not suppressed",
			old:  yaml60,
			new:  yaml80,
			want: false,
		},
		{
			name:     "equivalent YAML with cron_expr is still suppressed",
			cronExpr: "0/1 * * * *",
			old:      yaml60,
			new:      yaml60Reordered,
			want:     true,
		},
		{
			name:     "changed YAML with cron_expr is not suppressed",
			cronExpr: "0/1 * * * *",
			old:      yaml60,
			new:      yaml80,
			want:     false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := schema.TestResourceDataRaw(t, registered.Schema, map[string]interface{}{
				"agg_task_group_config": yaml60,
				"agg_task_group_name":   "test-group",
				"cron_expr":             tc.cronExpr,
			})
			d.SetId("cms-prom-1:agg-group-1")

			if got := suppress("agg_task_group_config", tc.old, tc.new, d); got != tc.want {
				t.Errorf("DiffSuppressFunc(agg_task_group_config, %q, %q) = %v, want %v", tc.old, tc.new, got, tc.want)
			}
		})
	}
}

// Test Cms AggTaskGroup. <<< Resource test cases, automatically generated.
