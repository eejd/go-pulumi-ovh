// Copyright 2016-2018, Pulumi Corporation.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package ovh

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"

	"github.com/ovh/pulumi-ovh/provider/v2/pkg/version"
)

const vpsToken = "ovh:Vps/vps:Vps"

// Provider() derives the module major version from version.Version, which release builds
// set through -ldflags.
func testProviderInfo() tfbridge.ProviderInfo {
	version.Version = "2.0.0-alpha.0+dev"
	return Provider()
}

// ComputeID receives the Pulumi state, whose keys are the camelCase Pulumi property names,
// not the Terraform attribute names. A snake_case key is never found, the bridge then
// reports an empty ID on Read, and `pulumi refresh` removes the VPS from state.
func TestVpsComputeIDIsTheServiceName(t *testing.T) {
	info := testProviderInfo().Resources["ovh_vps"]
	if info == nil || info.ComputeID == nil {
		t.Fatal("ovh_vps must define ComputeID")
	}

	state := resource.PropertyMap{
		"serviceName": resource.NewStringProperty("vps-0123abcd.vps.ovh.net"),
		"displayName": resource.NewStringProperty("a mutable label"),
	}
	id, err := info.ComputeID(context.Background(), state)
	if err != nil {
		t.Fatalf("ComputeID failed on a state that has serviceName: %v", err)
	}
	if id != "vps-0123abcd.vps.ovh.net" {
		t.Fatalf("ComputeID = %q, want the service name", id)
	}
}

// The ID key must be a property the generated schema actually exposes.
func TestVpsComputeIDKeyIsASchemaProperty(t *testing.T) {
	raw, err := os.ReadFile("cmd/pulumi-resource-ovh/schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Resources map[string]struct {
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"resources"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	props := schema.Resources[vpsToken].Properties
	if _, ok := props["serviceName"]; !ok {
		t.Fatalf("%s has no serviceName property", vpsToken)
	}
	if _, ok := props["service_name"]; ok {
		t.Fatalf("%s unexpectedly exposes a snake_case property", vpsToken)
	}
}
