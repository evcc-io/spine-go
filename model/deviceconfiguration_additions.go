package model

// DeviceConfigurationKeyValueListDataType

var _ Updater = (*DeviceConfigurationKeyValueListDataType)(nil)

func (r *DeviceConfigurationKeyValueListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.DeviceConfigurationKeyValueData, newList, func(l *DeviceConfigurationKeyValueListDataType) []DeviceConfigurationKeyValueDataType {
		return l.DeviceConfigurationKeyValueData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// DeviceConfigurationKeyValueDescriptionListDataType

var _ Updater = (*DeviceConfigurationKeyValueDescriptionListDataType)(nil)

func (r *DeviceConfigurationKeyValueDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.DeviceConfigurationKeyValueDescriptionData, newList, func(l *DeviceConfigurationKeyValueDescriptionListDataType) []DeviceConfigurationKeyValueDescriptionDataType {
		return l.DeviceConfigurationKeyValueDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// DeviceConfigurationKeyValueConstraintsListDataType

var _ Updater = (*DeviceConfigurationKeyValueConstraintsListDataType)(nil)

func (r *DeviceConfigurationKeyValueConstraintsListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.DeviceConfigurationKeyValueConstraintsData, newList, func(l *DeviceConfigurationKeyValueConstraintsListDataType) []DeviceConfigurationKeyValueConstraintsDataType {
		return l.DeviceConfigurationKeyValueConstraintsData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
