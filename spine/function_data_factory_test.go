package spine

import (
	"reflect"
	"slices"
	"testing"

	"github.com/evcc-io/spine-go/api"
	"github.com/evcc-io/spine-go/model"
	"github.com/stretchr/testify/assert"
)

func TestFunctionDataFactory_FunctionData(t *testing.T) {
	result := CreateFunctionData[api.FunctionDataInterface](model.FeatureTypeTypeBill)
	assert.Equal(t, 3, len(result))
	assert.IsType(t, &FunctionData[model.BillDescriptionListDataType]{}, result[0])
	assert.IsType(t, &FunctionData[model.BillConstraintsListDataType]{}, result[1])
	assert.IsType(t, &FunctionData[model.BillListDataType]{}, result[2])

	result = CreateFunctionData[api.FunctionDataInterface](model.FeatureTypeTypeDeviceClassification)
	assert.Equal(t, 2, len(result))
	assert.IsType(t, &FunctionData[model.DeviceClassificationManufacturerDataType]{}, result[0])
	assert.IsType(t, &FunctionData[model.DeviceClassificationUserDataType]{}, result[1])

	result = CreateFunctionData[api.FunctionDataInterface](model.FeatureTypeTypeDeviceConfiguration)
	assert.Equal(t, 3, len(result))
	assert.IsType(t, &FunctionData[model.DeviceConfigurationKeyValueConstraintsListDataType]{}, result[0])
	assert.IsType(t, &FunctionData[model.DeviceConfigurationKeyValueDescriptionListDataType]{}, result[1])
	assert.IsType(t, &FunctionData[model.DeviceConfigurationKeyValueListDataType]{}, result[2])

	result = CreateFunctionData[api.FunctionDataInterface](model.FeatureTypeTypeDeviceDiagnosis)
	assert.Equal(t, 3, len(result))
	assert.IsType(t, &FunctionData[model.DeviceDiagnosisStateDataType]{}, result[0])
	assert.IsType(t, &FunctionData[model.DeviceDiagnosisHeartbeatDataType]{}, result[1])

	result = CreateFunctionData[api.FunctionDataInterface](model.FeatureTypeTypeElectricalConnection)
	assert.Equal(t, 6, len(result))
	assert.IsType(t, &FunctionData[model.ElectricalConnectionDescriptionListDataType]{}, result[0])
	assert.IsType(t, &FunctionData[model.ElectricalConnectionParameterDescriptionListDataType]{}, result[1])
	assert.IsType(t, &FunctionData[model.ElectricalConnectionPermittedValueSetListDataType]{}, result[2])

	result = CreateFunctionData[api.FunctionDataInterface](model.FeatureTypeTypeHvac)
	assert.Equal(t, 8, len(result))
	assert.IsType(t, &FunctionData[model.HvacOperationModeDescriptionListDataType]{}, result[0])
	assert.IsType(t, &FunctionData[model.HvacOverrunDescriptionListDataType]{}, result[1])
	assert.IsType(t, &FunctionData[model.HvacOverrunListDataType]{}, result[2])
	assert.IsType(t, &FunctionData[model.HvacSystemFunctionDescriptionListDataType]{}, result[3])
	assert.IsType(t, &FunctionData[model.HvacSystemFunctionListDataType]{}, result[4])

	result = CreateFunctionData[api.FunctionDataInterface](model.FeatureTypeTypeIdentification)
	assert.Equal(t, 3, len(result))
	assert.IsType(t, &FunctionData[model.IdentificationListDataType]{}, result[0])

	result = CreateFunctionData[api.FunctionDataInterface](model.FeatureTypeTypeIncentiveTable)
	assert.Equal(t, 3, len(result))
	assert.IsType(t, &FunctionData[model.IncentiveTableDescriptionDataType]{}, result[0])
	assert.IsType(t, &FunctionData[model.IncentiveTableConstraintsDataType]{}, result[1])
	assert.IsType(t, &FunctionData[model.IncentiveTableDataType]{}, result[2])

	result = CreateFunctionData[api.FunctionDataInterface](model.FeatureTypeTypeLoadControl)
	assert.Equal(t, 6, len(result))
	assert.IsType(t, &FunctionData[model.LoadControlEventListDataType]{}, result[0])
	assert.IsType(t, &FunctionData[model.LoadControlLimitConstraintsListDataType]{}, result[1])
	assert.IsType(t, &FunctionData[model.LoadControlLimitDescriptionListDataType]{}, result[2])
	assert.IsType(t, &FunctionData[model.LoadControlLimitListDataType]{}, result[3])

	result = CreateFunctionData[api.FunctionDataInterface](model.FeatureTypeTypeMeasurement)
	assert.Equal(t, 5, len(result))
	assert.IsType(t, &FunctionData[model.MeasurementListDataType]{}, result[0])
	assert.IsType(t, &FunctionData[model.MeasurementDescriptionListDataType]{}, result[1])
	assert.IsType(t, &FunctionData[model.MeasurementConstraintsListDataType]{}, result[2])
	assert.IsType(t, &FunctionData[model.MeasurementThresholdRelationListDataType]{}, result[3])

	result = CreateFunctionData[api.FunctionDataInterface](model.FeatureTypeTypeTimeSeries)
	assert.Equal(t, 3, len(result))
	assert.IsType(t, &FunctionData[model.TimeSeriesDescriptionListDataType]{}, result[0])
	assert.IsType(t, &FunctionData[model.TimeSeriesConstraintsListDataType]{}, result[1])
	assert.IsType(t, &FunctionData[model.TimeSeriesListDataType]{}, result[2])

	result = CreateFunctionData[api.FunctionDataInterface](model.FeatureTypeTypeGeneric)
	assert.Equal(t, 124, len(result))
}

func TestFunctionDataFactory_FunctionDataCmd(t *testing.T) {
	result := CreateFunctionData[api.FunctionDataCmdInterface](model.FeatureTypeTypeDeviceClassification)
	assert.Equal(t, 2, len(result))
	assert.IsType(t, &FunctionDataCmd[model.DeviceClassificationManufacturerDataType]{}, result[0])
	assert.IsType(t, &FunctionDataCmd[model.DeviceClassificationUserDataType]{}, result[1])
}

func TestFunctionDataFactory_NodeMgmtFeatureType(t *testing.T) {
	result := CreateFunctionData[api.FunctionDataCmdInterface](model.FeatureTypeTypeNodeManagement)
	assert.Equal(t, 5, len(result))
}

func TestFunctionDataFactory_unknownFunctionDataType(t *testing.T) {
	assert.PanicsWithError(t, "only FunctionData and FunctionDataCmd are supported",
		func() { CreateFunctionData[int](model.FeatureTypeTypeDeviceClassification) })
}

// Every function of model.CmdType has to be created by the factory with the
// data type of its CmdType field, so that a new function cannot be forgotten.
func TestFunctionDataFactory_CoversCmdType(t *testing.T) {
	// functions that no feature creates a function data for
	notInFactory := []model.FunctionType{
		// handled by NodeManagement or the message handling itself
		model.FunctionTypeBindingManagementDeleteCall,
		model.FunctionTypeBindingManagementRequestCall,
		model.FunctionTypeNodeManagementBindingDeleteCall,
		model.FunctionTypeNodeManagementBindingRequestCall,
		model.FunctionTypeNodeManagementSubscriptionDeleteCall,
		model.FunctionTypeNodeManagementSubscriptionRequestCall,
		model.FunctionTypeResultData,
		model.FunctionTypeSubscriptionManagementDeleteCall,
		model.FunctionTypeSubscriptionManagementRequestCall,
		// data functions without a feature type in the model
		model.FunctionTypeBindingManagementEntryListData,
		model.FunctionTypeCommodityListData,
		model.FunctionTypeSpecificationVersionListData,
		model.FunctionTypeSubscriptionManagementEntryListData,
		model.FunctionTypeUseCaseInformationListData,
	}

	created := make(map[model.FunctionType]reflect.Type)
	for _, featureType := range []model.FeatureTypeType{model.FeatureTypeTypeGeneric, model.FeatureTypeTypeNodeManagement} {
		for _, fd := range CreateFunctionData[api.FunctionDataInterface](featureType) {
			_, exists := created[fd.FunctionType()]
			assert.False(t, exists, "%s is created more than once", fd.FunctionType())
			created[fd.FunctionType()] = reflect.TypeOf(fd.DataCopyAny())
		}
	}

	cmdType := reflect.TypeOf(model.CmdType{})
	for i := range cmdType.NumField() {
		field := cmdType.Field(i)
		fct, ok := model.EEBusTags(field)[model.EEBusTagFunction]
		if !ok {
			continue
		}
		function := model.FunctionType(fct)

		dataType, exists := created[function]
		delete(created, function)
		if slices.Contains(notInFactory, function) {
			assert.False(t, exists, "%s is created, remove it from notInFactory", function)
			continue
		}
		if assert.True(t, exists, "%s is not created for any feature", function) {
			assert.Equal(t, field.Type, dataType, "%s is created with the wrong data type", function)
		}
	}

	assert.Empty(t, created, "created functions that are not in model.CmdType")
}
