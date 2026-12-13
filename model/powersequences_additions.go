package model

// PowerTimeSlotScheduleListDataType

var _ Updater = (*PowerTimeSlotScheduleListDataType)(nil)

func (r *PowerTimeSlotScheduleListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.PowerTimeSlotScheduleData, newList, func(l *PowerTimeSlotScheduleListDataType) []PowerTimeSlotScheduleDataType {
		return l.PowerTimeSlotScheduleData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// PowerTimeSlotValueListDataType

var _ Updater = (*PowerTimeSlotValueListDataType)(nil)

func (r *PowerTimeSlotValueListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.PowerTimeSlotValueData, newList, func(l *PowerTimeSlotValueListDataType) []PowerTimeSlotValueDataType { return l.PowerTimeSlotValueData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// PowerTimeSlotScheduleConstraintsListDataType

var _ Updater = (*PowerTimeSlotScheduleConstraintsListDataType)(nil)

func (r *PowerTimeSlotScheduleConstraintsListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.PowerTimeSlotScheduleConstraintsData, newList, func(l *PowerTimeSlotScheduleConstraintsListDataType) []PowerTimeSlotScheduleConstraintsDataType {
		return l.PowerTimeSlotScheduleConstraintsData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// PowerSequenceAlternativesRelationListDataType

var _ Updater = (*PowerSequenceAlternativesRelationListDataType)(nil)

func (r *PowerSequenceAlternativesRelationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.PowerSequenceAlternativesRelationData, newList, func(l *PowerSequenceAlternativesRelationListDataType) []PowerSequenceAlternativesRelationDataType {
		return l.PowerSequenceAlternativesRelationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// PowerSequenceDescriptionListDataType

var _ Updater = (*PowerSequenceDescriptionListDataType)(nil)

func (r *PowerSequenceDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.PowerSequenceDescriptionData, newList, func(l *PowerSequenceDescriptionListDataType) []PowerSequenceDescriptionDataType {
		return l.PowerSequenceDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// PowerSequenceStateListDataType

var _ Updater = (*PowerSequenceStateListDataType)(nil)

func (r *PowerSequenceStateListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.PowerSequenceStateData, newList, func(l *PowerSequenceStateListDataType) []PowerSequenceStateDataType { return l.PowerSequenceStateData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// PowerSequenceScheduleListDataType

var _ Updater = (*PowerSequenceScheduleListDataType)(nil)

func (r *PowerSequenceScheduleListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.PowerSequenceScheduleData, newList, func(l *PowerSequenceScheduleListDataType) []PowerSequenceScheduleDataType {
		return l.PowerSequenceScheduleData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// PowerSequenceScheduleConstraintsListDataType

var _ Updater = (*PowerSequenceScheduleConstraintsListDataType)(nil)

func (r *PowerSequenceScheduleConstraintsListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.PowerSequenceScheduleConstraintsData, newList, func(l *PowerSequenceScheduleConstraintsListDataType) []PowerSequenceScheduleConstraintsDataType {
		return l.PowerSequenceScheduleConstraintsData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// PowerSequencePriceListDataType

var _ Updater = (*PowerSequencePriceListDataType)(nil)

func (r *PowerSequencePriceListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.PowerSequencePriceData, newList, func(l *PowerSequencePriceListDataType) []PowerSequencePriceDataType { return l.PowerSequencePriceData }, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// PowerSequenceSchedulePreferenceListDataType

var _ Updater = (*PowerSequenceSchedulePreferenceListDataType)(nil)

func (r *PowerSequenceSchedulePreferenceListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.PowerSequenceSchedulePreferenceData, newList, func(l *PowerSequenceSchedulePreferenceListDataType) []PowerSequenceSchedulePreferenceDataType {
		return l.PowerSequenceSchedulePreferenceData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
