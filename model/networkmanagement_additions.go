package model

// NetworkManagementDeviceDescriptionListDataType

var _ Updater = (*NetworkManagementDeviceDescriptionListDataType)(nil)

func (r *NetworkManagementDeviceDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.NetworkManagementDeviceDescriptionData, newList, func(l *NetworkManagementDeviceDescriptionListDataType) []NetworkManagementDeviceDescriptionDataType {
		return l.NetworkManagementDeviceDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// NetworkManagementEntityDescriptionListDataType

var _ Updater = (*NetworkManagementEntityDescriptionListDataType)(nil)

func (r *NetworkManagementEntityDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.NetworkManagementEntityDescriptionData, newList, func(l *NetworkManagementEntityDescriptionListDataType) []NetworkManagementEntityDescriptionDataType {
		return l.NetworkManagementEntityDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// NetworkManagementFeatureDescriptionListDataType

var _ Updater = (*NetworkManagementFeatureDescriptionListDataType)(nil)

func (r *NetworkManagementFeatureDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.NetworkManagementFeatureDescriptionData, newList, func(l *NetworkManagementFeatureDescriptionListDataType) []NetworkManagementFeatureDescriptionDataType {
		return l.NetworkManagementFeatureDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
