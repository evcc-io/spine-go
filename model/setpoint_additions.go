package model

// SetpointListDataType

var _ Updater = (*SetpointListDataType)(nil)

func (r *SetpointListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.SetpointData, newList, func(l *SetpointListDataType) []SetpointDataType { return l.SetpointData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// SetpointDescriptionListDataType

var _ Updater = (*SetpointDescriptionListDataType)(nil)

func (r *SetpointDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.SetpointDescriptionData, newList, func(l *SetpointDescriptionListDataType) []SetpointDescriptionDataType {
		return l.SetpointDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// SetpointConstraintsListDataType

var _ Updater = (*SetpointConstraintsListDataType)(nil)

func (r *SetpointConstraintsListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.SetpointConstraintsData, newList, func(l *SetpointConstraintsListDataType) []SetpointConstraintsDataType {
		return l.SetpointConstraintsData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
