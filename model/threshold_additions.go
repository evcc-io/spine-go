package model

// ThresholdListDataType

var _ Updater = (*ThresholdListDataType)(nil)

func (r *ThresholdListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.ThresholdData, newList, func(l *ThresholdListDataType) []ThresholdDataType { return l.ThresholdData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// ThresholdConstraintsListDataType

var _ Updater = (*ThresholdConstraintsListDataType)(nil)

func (r *ThresholdConstraintsListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.ThresholdConstraintsData, newList, func(l *ThresholdConstraintsListDataType) []ThresholdConstraintsDataType {
		return l.ThresholdConstraintsData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// ThresholdDescriptionListDataType

var _ Updater = (*ThresholdDescriptionListDataType)(nil)

func (r *ThresholdDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.ThresholdDescriptionData, newList, func(l *ThresholdDescriptionListDataType) []ThresholdDescriptionDataType {
		return l.ThresholdDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
