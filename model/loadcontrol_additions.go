package model

// LoadControlEventListDataType

var _ Updater = (*LoadControlEventListDataType)(nil)

func (r *LoadControlEventListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.LoadControlEventData, newList, func(l *LoadControlEventListDataType) []LoadControlEventDataType { return l.LoadControlEventData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// LoadControlStateListDataType

var _ Updater = (*LoadControlStateListDataType)(nil)

func (r *LoadControlStateListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.LoadControlStateData, newList, func(l *LoadControlStateListDataType) []LoadControlStateDataType { return l.LoadControlStateData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// LoadControlLimitListDataType

var _ Updater = (*LoadControlLimitListDataType)(nil)

func (r *LoadControlLimitListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.LoadControlLimitData, newList, func(l *LoadControlLimitListDataType) []LoadControlLimitDataType { return l.LoadControlLimitData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// LoadControlLimitConstraintsListDataType

var _ Updater = (*LoadControlLimitConstraintsListDataType)(nil)

func (r *LoadControlLimitConstraintsListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.LoadControlLimitConstraintsData, newList, func(l *LoadControlLimitConstraintsListDataType) []LoadControlLimitConstraintsDataType {
		return l.LoadControlLimitConstraintsData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// LoadControlLimitDescriptionListDataType

var _ Updater = (*LoadControlLimitDescriptionListDataType)(nil)

func (r *LoadControlLimitDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.LoadControlLimitDescriptionData, newList, func(l *LoadControlLimitDescriptionListDataType) []LoadControlLimitDescriptionDataType {
		return l.LoadControlLimitDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
