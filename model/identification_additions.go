package model

// IdentificationListDataType

var _ Updater = (*IdentificationListDataType)(nil)

func (r *IdentificationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.IdentificationData, newList, func(l *IdentificationListDataType) []IdentificationDataType { return l.IdentificationData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// SessionIdentificationListDataType

var _ Updater = (*SessionIdentificationListDataType)(nil)

func (r *SessionIdentificationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.SessionIdentificationData, newList, func(l *SessionIdentificationListDataType) []SessionIdentificationDataType {
		return l.SessionIdentificationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// SessionMeasurementRelationListDataType

var _ Updater = (*SessionMeasurementRelationListDataType)(nil)

func (r *SessionMeasurementRelationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.SessionMeasurementRelationData, newList, func(l *SessionMeasurementRelationListDataType) []SessionMeasurementRelationDataType {
		return l.SessionMeasurementRelationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
