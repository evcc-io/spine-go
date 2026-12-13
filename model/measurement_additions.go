package model

// MeasurementListDataType

var _ Updater = (*MeasurementListDataType)(nil)

func (r *MeasurementListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.MeasurementData, newList, func(l *MeasurementListDataType) []MeasurementDataType { return l.MeasurementData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// MeasurementSeriesListDataType

var _ Updater = (*MeasurementSeriesListDataType)(nil)

func (r *MeasurementSeriesListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.MeasurementSeriesData, newList, func(l *MeasurementSeriesListDataType) []MeasurementSeriesDataType { return l.MeasurementSeriesData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// MeasurementConstraintsListDataType

var _ Updater = (*MeasurementConstraintsListDataType)(nil)

func (r *MeasurementConstraintsListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.MeasurementConstraintsData, newList, func(l *MeasurementConstraintsListDataType) []MeasurementConstraintsDataType {
		return l.MeasurementConstraintsData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// MeasurementDescriptionListDataType

var _ Updater = (*MeasurementDescriptionListDataType)(nil)

func (r *MeasurementDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.MeasurementDescriptionData, newList, func(l *MeasurementDescriptionListDataType) []MeasurementDescriptionDataType {
		return l.MeasurementDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// MeasurementThresholdRelationListDataType

var _ Updater = (*MeasurementThresholdRelationListDataType)(nil)

func (r *MeasurementThresholdRelationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.MeasurementThresholdRelationData, newList, func(l *MeasurementThresholdRelationListDataType) []MeasurementThresholdRelationDataType {
		return l.MeasurementThresholdRelationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
