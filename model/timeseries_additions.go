package model

// TimeSeriesListDataType

var _ Updater = (*TimeSeriesListDataType)(nil)

func (r *TimeSeriesListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TimeSeriesData, newList, func(l *TimeSeriesListDataType) []TimeSeriesDataType { return l.TimeSeriesData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TimeSeriesDescriptionListDataType

var _ Updater = (*TimeSeriesDescriptionListDataType)(nil)

func (r *TimeSeriesDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TimeSeriesDescriptionData, newList, func(l *TimeSeriesDescriptionListDataType) []TimeSeriesDescriptionDataType {
		return l.TimeSeriesDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// TimeSeriesConstraintsListDataType

var _ Updater = (*TimeSeriesConstraintsListDataType)(nil)

func (r *TimeSeriesConstraintsListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.TimeSeriesConstraintsData, newList, func(l *TimeSeriesConstraintsListDataType) []TimeSeriesConstraintsDataType {
		return l.TimeSeriesConstraintsData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
