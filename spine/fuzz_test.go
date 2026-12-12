package spine

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/evcc-io/spine-go/model"
)

type fuzzWriter struct{}

func (fuzzWriter) WriteShipMessageWithPayload([]byte) {}

// fuzzSeeds adds the recorded datagrams of the test suites as corpus.
func fuzzSeeds(f *testing.F) {
	for _, pattern := range []string{"testdata/*.json", "../integration_tests/testdata/*.json"} {
		files, err := filepath.Glob(pattern)
		if err != nil || len(files) == 0 {
			f.Fatalf("no seeds for %s: %v", pattern, err)
		}
		for _, file := range files {
			data, err := os.ReadFile(file) // #nosec G304
			if err != nil {
				f.Fatal(err)
			}
			f.Add(data)
		}
	}
}

// Whatever datagram a discovered remote device sends, the local device must not panic.
func FuzzHandleSpineMessage(f *testing.F) {
	fuzzSeeds(f)

	discovery, err := os.ReadFile(wallbox_detaileddiscoverydata_recv_reply_file_path)
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(t *testing.T, message []byte) {
		local := NewDeviceLocal("Brand", "Model", "Serial", "Code",
			"HEMS", model.DeviceTypeTypeEnergyManagementSystem, model.NetworkManagementFeatureSetTypeSmart)
		entity := NewEntityLocal(local, model.EntityTypeTypeCEM, NewAddressEntityType([]uint{1}), 4*time.Second)
		local.AddEntity(entity)

		// client features receive replies and notifies, server features reads and writes
		for id, feature := range []model.FeatureTypeType{
			model.FeatureTypeTypeMeasurement,
			model.FeatureTypeTypeElectricalConnection,
			model.FeatureTypeTypeDeviceDiagnosis,
		} {
			entity.AddFeature(NewFeatureLocal(uint(id+1), entity, feature, model.RoleTypeClient))
		}

		loadControl := NewFeatureLocal(10, entity, model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
		loadControl.AddFunctionType(model.FunctionTypeLoadControlLimitDescriptionListData, true, false)
		loadControl.AddFunctionType(model.FunctionTypeLoadControlLimitListData, true, true)
		entity.AddFeature(loadControl)

		deviceConfiguration := NewFeatureLocal(11, entity, model.FeatureTypeTypeDeviceConfiguration, model.RoleTypeServer)
		deviceConfiguration.AddFunctionType(model.FunctionTypeDeviceConfigurationKeyValueDescriptionListData, true, false)
		deviceConfiguration.AddFunctionType(model.FunctionTypeDeviceConfigurationKeyValueListData, true, true)
		entity.AddFeature(deviceConfiguration)

		const ski = "RemoteSki"
		_ = local.SetupRemoteDevice(ski, fuzzWriter{})
		remote := local.RemoteDeviceForSki(ski)
		t.Cleanup(func() { local.RemoveRemoteDevice(ski) })

		_, _ = remote.HandleSpineMesssage(discovery)
		_, _ = remote.HandleSpineMesssage(message)
	})
}

// A datagram the model accepts must marshal to the same bytes after a round trip.
func FuzzDatagramMarshalStable(f *testing.F) {
	fuzzSeeds(f)

	f.Fuzz(func(t *testing.T, message []byte) {
		var first model.Datagram
		if json.Unmarshal(message, &first) != nil {
			return
		}

		once, err := json.Marshal(first)
		if err != nil {
			t.Fatalf("accepted datagram does not marshal: %v", err)
		}

		var second model.Datagram
		if err := json.Unmarshal(once, &second); err != nil {
			t.Fatalf("own output %s does not unmarshal: %v", once, err)
		}

		twice, err := json.Marshal(second)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(once, twice) {
			t.Fatalf("marshalling is not stable:\n%s\n%s", once, twice)
		}
	})
}
