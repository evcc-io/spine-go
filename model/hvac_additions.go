package model

// HvacSystemFunctionListDataType

var _ Updater = (*HvacSystemFunctionListDataType)(nil)

func (r *HvacSystemFunctionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.HvacSystemFunctionData, newList, func(l *HvacSystemFunctionListDataType) []HvacSystemFunctionDataType { return l.HvacSystemFunctionData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// HvacSystemFunctionOperationModeRelationListDataType

var _ Updater = (*HvacSystemFunctionOperationModeRelationListDataType)(nil)

func (r *HvacSystemFunctionOperationModeRelationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.HvacSystemFunctionOperationModeRelationData, newList, func(l *HvacSystemFunctionOperationModeRelationListDataType) []HvacSystemFunctionOperationModeRelationDataType {
		return l.HvacSystemFunctionOperationModeRelationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// HvacSystemFunctionSetpointRelationListDataType

var _ Updater = (*HvacSystemFunctionSetpointRelationListDataType)(nil)

func (r *HvacSystemFunctionSetpointRelationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.HvacSystemFunctionSetpointRelationData, newList, func(l *HvacSystemFunctionSetpointRelationListDataType) []HvacSystemFunctionSetpointRelationDataType {
		return l.HvacSystemFunctionSetpointRelationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// HvacSystemFunctionPowerSequenceRelationListDataType

var _ Updater = (*HvacSystemFunctionPowerSequenceRelationListDataType)(nil)

func (r *HvacSystemFunctionPowerSequenceRelationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.HvacSystemFunctionPowerSequenceRelationData, newList, func(l *HvacSystemFunctionPowerSequenceRelationListDataType) []HvacSystemFunctionPowerSequenceRelationDataType {
		return l.HvacSystemFunctionPowerSequenceRelationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// HvacSystemFunctionDescriptionListDataType

var _ Updater = (*HvacSystemFunctionDescriptionListDataType)(nil)

func (r *HvacSystemFunctionDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.HvacSystemFunctionDescriptionData, newList, func(l *HvacSystemFunctionDescriptionListDataType) []HvacSystemFunctionDescriptionDataType {
		return l.HvacSystemFunctionDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// HvacOperationModeDescriptionListDataType

var _ Updater = (*HvacOperationModeDescriptionListDataType)(nil)

func (r *HvacOperationModeDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.HvacOperationModeDescriptionData, newList, func(l *HvacOperationModeDescriptionListDataType) []HvacOperationModeDescriptionDataType {
		return l.HvacOperationModeDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// HvacOverrunListDataType

var _ Updater = (*HvacOverrunListDataType)(nil)

func (r *HvacOverrunListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.HvacOverrunData, newList, func(l *HvacOverrunListDataType) []HvacOverrunDataType { return l.HvacOverrunData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// HvacOverrunDescriptionListDataType

var _ Updater = (*HvacOverrunDescriptionListDataType)(nil)

func (r *HvacOverrunDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.HvacOverrunDescriptionData, newList, func(l *HvacOverrunDescriptionListDataType) []HvacOverrunDescriptionDataType {
		return l.HvacOverrunDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
