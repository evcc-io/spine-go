package integrationtests

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/evcc-io/spine-go/spine"
	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/require"
)

const (
	stressRounds  = 200
	stressDevices = 4
)

// measurementReader reads event payloads like an application handler, in its own goroutine
type measurementReader struct {
	handled atomic.Int64
	sum     atomic.Int64
}

func (r *measurementReader) HandleEvent(payload api.EventPayload) {
	data, ok := payload.Data.(*model.MeasurementListDataType)
	if !ok || data == nil {
		return
	}

	for range 10 {
		for _, item := range data.MeasurementData {
			if item.Value != nil {
				r.sum.Add(int64(item.Value.GetValue()))
			}
		}
		time.Sleep(time.Microsecond)
	}
	r.handled.Add(1)
}

// measurementNotify builds a full or partial measurement notify from the recorded one
func measurementNotify(t *testing.T, device string, counter int, partial bool) []byte {
	var datagram model.Datagram
	require.NoError(t, json.Unmarshal(loadFileData(t, m_measurementListData_recv_notify_file_path), &datagram))

	datagram.Datagram.Header.MsgCounter = util.Ptr(model.MsgCounterType(counter))
	datagram.Datagram.Header.AddressSource.Device = util.Ptr(model.AddressDeviceType(device))

	cmd := &datagram.Datagram.Payload.Cmd[0]
	if partial {
		cmd.Function = util.Ptr(model.FunctionTypeMeasurementListData)
		cmd.Filter = []model.FilterType{*model.NewFilterTypePartial()}
		cmd.MeasurementListData.MeasurementData = cmd.MeasurementListData.MeasurementData[:1]
	}
	for i := range cmd.MeasurementListData.MeasurementData {
		cmd.MeasurementListData.MeasurementData[i].Value = model.NewScaledNumberType(float64(counter))
	}

	message, err := json.Marshal(datagram)
	require.NoError(t, err)

	return message
}

// discovery returns the recorded discovery reply and notify for another device address
func discovery(t *testing.T, device string) [][]byte {
	var res [][]byte
	for _, file := range []string{wallbox_detaileddiscoverydata_recv_reply_file_path, wallbox_detaileddiscoverydata_recv_notify_file_path} {
		res = append(res, []byte(strings.ReplaceAll(string(loadFileData(t, file)), `"Wallbox"`, `"`+device+`"`)))
	}
	return res
}

func remoteMeasurement(device api.DeviceRemoteInterface) api.FeatureRemoteInterface {
	if device == nil {
		return nil
	}
	entity := device.Entity(spine.NewAddressEntityType([]uint{1, 1}))
	if entity == nil {
		return nil
	}
	return device.FeatureByEntityTypeAndRole(entity, model.FeatureTypeTypeMeasurement, model.RoleTypeServer)
}

// A partial notify right after a full one must not race with the handler of the full one.
func TestStressNotifyWhileHandlingEvent(t *testing.T) {
	sut, ski, remoteDevice, writeHandler := beforeTest(2, model.FeatureTypeTypeMeasurement, model.RoleTypeClient)
	initialCommunication(t, remoteDevice, writeHandler)

	reader := new(measurementReader)
	require.NoError(t, sut.Events().Subscribe(reader))

	for round := range stressRounds {
		for i, partial := range []bool{false, true} {
			_, err := remoteDevice.HandleSpineMesssage(measurementNotify(t, "Wallbox", 100+2*round+i, partial))
			require.NoError(t, err)
		}
	}

	require.Eventually(t, func() bool {
		return reader.handled.Load() >= 2*stressRounds
	}, 10*time.Second, 10*time.Millisecond, "handled %d events", reader.handled.Load())

	data := remoteMeasurement(sut.RemoteDeviceForSki(ski)).DataCopy(model.FunctionTypeMeasurementListData).(*model.MeasurementListDataType)
	require.Len(t, data.MeasurementData, 3)
	require.Equal(t, float64(100+2*stressRounds-1), data.MeasurementData[0].Value.GetValue())
	require.Equal(t, float64(100+2*stressRounds-2), data.MeasurementData[1].Value.GetValue())
}

// Several devices connect, send data and disconnect while the application reads and writes.
func TestStressDevices(t *testing.T) {
	sut, ski, _, _ := beforeTest(2, model.FeatureTypeTypeMeasurement, model.RoleTypeClient)
	sut.RemoveRemoteDevice(ski)

	localEntity := sut.Entity([]model.AddressEntityType{1})
	loadControl := spine.NewFeatureLocal(3, localEntity, model.FeatureTypeTypeLoadControl, model.RoleTypeServer)
	loadControl.AddFunctionType(model.FunctionTypeLoadControlLimitListData, true, true)
	localEntity.AddFeature(loadControl)

	reader := new(measurementReader)
	require.NoError(t, sut.Events().Subscribe(reader))

	limits := func(value int) *model.LoadControlLimitListDataType {
		return &model.LoadControlLimitListDataType{
			LoadControlLimitData: []model.LoadControlLimitDataType{{
				LimitId: util.Ptr(model.LoadControlLimitIdType(0)),
				Value:   model.NewScaledNumberType(float64(value)),
			}},
		}
	}

	done := make(chan struct{})
	var connections, app sync.WaitGroup

	for d := range stressDevices {
		ski := fmt.Sprintf("ski-%d", d)
		device := fmt.Sprintf("Wallbox-%d", d)
		discovery := discovery(t, device)

		// connection: one reader per device, as SHIP delivers messages
		connections.Go(func() {
			for round := range stressRounds / 10 {
				conn := sut.SetupRemoteDevice(ski, &WriteMessageHandler{})
				for _, message := range discovery {
					conn.HandleShipPayloadMessage(message)
				}
				for i := range 10 {
					conn.HandleShipPayloadMessage(measurementNotify(t, device, 100+10*round+i, i%2 == 1))
				}
				sut.RemoveRemoteDeviceConnection(ski)
			}
		})

		// application: reads remote data and updates local data at any time
		app.Go(func() {
			for i := 0; ; i++ {
				select {
				case <-done:
					return
				default:
				}

				if feature := remoteMeasurement(sut.RemoteDeviceForSki(ski)); feature != nil {
					_ = feature.DataCopy(model.FunctionTypeMeasurementListData)
				}
				_ = sut.RemoteDevices()

				if i%2 == 0 {
					loadControl.SetData(model.FunctionTypeLoadControlLimitListData, limits(i))
				} else {
					_ = loadControl.UpdateData(model.FunctionTypeLoadControlLimitListData, limits(i), model.NewFilterTypePartial(), nil)
				}
				_ = loadControl.DataCopy(model.FunctionTypeLoadControlLimitListData)
			}
		})
	}

	connections.Wait()
	close(done)
	app.Wait()

	require.Empty(t, sut.RemoteDevices())
	require.Eventually(t, func() bool {
		return reader.handled.Load() >= stressDevices*stressRounds
	}, 10*time.Second, 10*time.Millisecond, "handled %d events", reader.handled.Load())
}

// measurementChange builds a partial notify that adds or updates one measurement, or deletes it
func measurementChange(t *testing.T, device string, counter int, id uint, remove bool) []byte {
	var datagram model.Datagram
	require.NoError(t, json.Unmarshal(measurementNotify(t, device, counter, true), &datagram))

	cmd := &datagram.Datagram.Payload.Cmd[0]
	measurementId := util.Ptr(model.MeasurementIdType(id))
	if remove {
		cmd.Filter = []model.FilterType{{
			CmdControl:                   &model.CmdControlType{Delete: &model.ElementTagType{}},
			MeasurementListDataSelectors: &model.MeasurementListDataSelectorsType{MeasurementId: measurementId},
		}}
		cmd.MeasurementListData.MeasurementData = nil
	} else {
		cmd.MeasurementListData.MeasurementData[0].MeasurementId = measurementId
	}

	message, err := json.Marshal(datagram)
	require.NoError(t, err)

	return message
}

func measurementValues(t *testing.T, device api.DeviceRemoteInterface) map[uint]float64 {
	feature := remoteMeasurement(device)
	require.NotNil(t, feature)

	res := make(map[uint]float64)
	if data, ok := feature.DataCopy(model.FunctionTypeMeasurementListData).(*model.MeasurementListDataType); ok && data != nil {
		for _, item := range data.MeasurementData {
			res[uint(*item.MeasurementId)] = item.Value.GetValue()
		}
	}

	return res
}

// Data sent before or during discovery must not break the connection or the data that follows.
func TestStressEarlyNotify(t *testing.T) {
	sut, ski, _, _ := beforeTest(2, model.FeatureTypeTypeMeasurement, model.RoleTypeClient)
	sut.RemoveRemoteDevice(ski)

	reader := new(measurementReader)
	require.NoError(t, sut.Events().Subscribe(reader))

	discovery := discovery(t, "Wallbox")

	for round := range stressRounds / 4 {
		conn := sut.SetupRemoteDevice(ski, &WriteMessageHandler{})
		counter := 100 + 10*round

		// before discovery: the device and its entities are unknown
		conn.HandleShipPayloadMessage(measurementNotify(t, "Wallbox", counter, false))
		conn.HandleShipPayloadMessage(measurementNotify(t, "Wallbox", counter+1, true))

		// between discovery reply and notify: the measurement entity is still unknown
		conn.HandleShipPayloadMessage(discovery[0])
		conn.HandleShipPayloadMessage(measurementNotify(t, "Wallbox", counter+2, true))
		conn.HandleShipPayloadMessage(discovery[1])

		// a partial update is the first data of the connection
		conn.HandleShipPayloadMessage(measurementNotify(t, "Wallbox", counter+3, true))
		require.Equal(t, map[uint]float64{1: float64(counter + 3)}, measurementValues(t, sut.RemoteDeviceForSki(ski)), "round %d: partial first", round)

		conn.HandleShipPayloadMessage(measurementNotify(t, "Wallbox", counter+4, false))
		conn.HandleShipPayloadMessage(measurementNotify(t, "Wallbox", counter+5, true))
		require.Equal(t, map[uint]float64{1: float64(counter + 5), 4: float64(counter + 4), 7: float64(counter + 4)},
			measurementValues(t, sut.RemoteDeviceForSki(ski)), "round %d: full then partial", round)

		sut.RemoveRemoteDeviceConnection(ski)
	}

	require.Empty(t, sut.RemoteDevices())
}

// Partial updates add, change and delete entries while handlers and the application read.
func TestStressPartialUpdates(t *testing.T) {
	sut, ski, remoteDevice, writeHandler := beforeTest(2, model.FeatureTypeTypeMeasurement, model.RoleTypeClient)
	initialCommunication(t, remoteDevice, writeHandler)

	reader := new(measurementReader)
	require.NoError(t, sut.Events().Subscribe(reader))

	done := make(chan struct{})
	var app sync.WaitGroup
	for range 4 {
		app.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
				}
				for id, value := range measurementValues(t, sut.RemoteDeviceForSki(ski)) {
					_, _ = id, value
				}
			}
		})
	}

	send := func(message []byte) {
		_, err := remoteDevice.HandleSpineMesssage(message)
		require.NoError(t, err)
	}

	send(measurementNotify(t, "Wallbox", 99, false))
	for round := range stressRounds {
		counter := 100 + 10*round
		extra := uint(100 + round%5)

		send(measurementChange(t, "Wallbox", counter, 4, false))
		send(measurementChange(t, "Wallbox", counter+1, extra, false))
		send(measurementChange(t, "Wallbox", counter+2, extra, false))
		require.Equal(t, float64(counter+2), measurementValues(t, remoteDevice)[extra], "round %d: added entry", round)

		send(measurementChange(t, "Wallbox", counter+3, extra, true))
		require.Equal(t, map[uint]float64{1: 99, 4: float64(counter), 7: 99}, measurementValues(t, remoteDevice), "round %d: after delete", round)
	}

	close(done)
	app.Wait()

	require.Eventually(t, func() bool {
		return reader.handled.Load() >= 4*stressRounds
	}, 10*time.Second, 10*time.Millisecond, "handled %d events", reader.handled.Load())
}

// A connection is closed or replaced by another goroutine while its reader still delivers messages.
func TestStressDisconnectWhileReceiving(t *testing.T) {
	sut, ski, _, _ := beforeTest(2, model.FeatureTypeTypeMeasurement, model.RoleTypeClient)
	sut.RemoveRemoteDevice(ski)

	reader := new(measurementReader)
	require.NoError(t, sut.Events().Subscribe(reader))

	discovery := discovery(t, "Wallbox")

	var readers sync.WaitGroup
	for round := range stressRounds / 2 {
		// every second round replaces the connection without closing the old one first
		if round%2 == 0 {
			sut.RemoveRemoteDeviceConnection(ski)
		}
		conn := sut.SetupRemoteDevice(ski, &WriteMessageHandler{})

		started := make(chan struct{})
		readers.Go(func() {
			for i, message := range discovery {
				conn.HandleShipPayloadMessage(message)
				if i == round%2 {
					close(started)
				}
			}
			for i := range 20 {
				conn.HandleShipPayloadMessage(measurementNotify(t, "Wallbox", 100+i, i%2 == 1))
			}
		})
		<-started

		if feature := remoteMeasurement(sut.RemoteDeviceForSki(ski)); feature != nil {
			_ = feature.DataCopy(model.FunctionTypeMeasurementListData)
		}
	}

	sut.RemoveRemoteDeviceConnection(ski)
	readers.Wait()

	require.Empty(t, sut.RemoteDevices())
}
