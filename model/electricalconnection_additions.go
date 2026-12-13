package model

// ElectricalConnectionStateListDataType

var _ Updater = (*ElectricalConnectionStateListDataType)(nil)

func (r *ElectricalConnectionStateListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.ElectricalConnectionStateData, newList, func(l *ElectricalConnectionStateListDataType) []ElectricalConnectionStateDataType {
		return l.ElectricalConnectionStateData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// ElectricalConnectionPermittedValueSetListDataType

var _ Updater = (*ElectricalConnectionPermittedValueSetListDataType)(nil)

func (r *ElectricalConnectionPermittedValueSetListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.ElectricalConnectionPermittedValueSetData, newList, func(l *ElectricalConnectionPermittedValueSetListDataType) []ElectricalConnectionPermittedValueSetDataType {
		return l.ElectricalConnectionPermittedValueSetData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// ElectricalConnectionDescriptionListDataType

var _ Updater = (*ElectricalConnectionDescriptionListDataType)(nil)

func (r *ElectricalConnectionDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.ElectricalConnectionDescriptionData, newList, func(l *ElectricalConnectionDescriptionListDataType) []ElectricalConnectionDescriptionDataType {
		return l.ElectricalConnectionDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// ElectricalConnectionCharacteristicListDataType

var _ Updater = (*ElectricalConnectionCharacteristicListDataType)(nil)

func (r *ElectricalConnectionCharacteristicListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.ElectricalConnectionCharacteristicData, newList, func(l *ElectricalConnectionCharacteristicListDataType) []ElectricalConnectionCharacteristicDataType {
		return l.ElectricalConnectionCharacteristicData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// ElectricalConnectionParameterDescriptionListDataType

var _ Updater = (*ElectricalConnectionParameterDescriptionListDataType)(nil)

func (r *ElectricalConnectionParameterDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.ElectricalConnectionParameterDescriptionData, newList, func(l *ElectricalConnectionParameterDescriptionListDataType) []ElectricalConnectionParameterDescriptionDataType {
		return l.ElectricalConnectionParameterDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
