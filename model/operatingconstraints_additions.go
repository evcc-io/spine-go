package model

// OperatingConstraintsInterruptListDataType

var _ Updater = (*OperatingConstraintsInterruptListDataType)(nil)

func (r *OperatingConstraintsInterruptListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.OperatingConstraintsInterruptData, newList, func(l *OperatingConstraintsInterruptListDataType) []OperatingConstraintsInterruptDataType {
		return l.OperatingConstraintsInterruptData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// OperatingConstraintsDurationListDataType

var _ Updater = (*OperatingConstraintsDurationListDataType)(nil)

func (r *OperatingConstraintsDurationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.OperatingConstraintsDurationData, newList, func(l *OperatingConstraintsDurationListDataType) []OperatingConstraintsDurationDataType {
		return l.OperatingConstraintsDurationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// OperatingConstraintsPowerDescriptionListDataType

var _ Updater = (*OperatingConstraintsPowerDescriptionListDataType)(nil)

func (r *OperatingConstraintsPowerDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.OperatingConstraintsPowerDescriptionData, newList, func(l *OperatingConstraintsPowerDescriptionListDataType) []OperatingConstraintsPowerDescriptionDataType {
		return l.OperatingConstraintsPowerDescriptionData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// OperatingConstraintsPowerRangeListDataType

var _ Updater = (*OperatingConstraintsPowerRangeListDataType)(nil)

func (r *OperatingConstraintsPowerRangeListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.OperatingConstraintsPowerRangeData, newList, func(l *OperatingConstraintsPowerRangeListDataType) []OperatingConstraintsPowerRangeDataType {
		return l.OperatingConstraintsPowerRangeData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// OperatingConstraintsPowerLevelListDataType

var _ Updater = (*OperatingConstraintsPowerLevelListDataType)(nil)

func (r *OperatingConstraintsPowerLevelListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.OperatingConstraintsPowerLevelData, newList, func(l *OperatingConstraintsPowerLevelListDataType) []OperatingConstraintsPowerLevelDataType {
		return l.OperatingConstraintsPowerLevelData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}

// OperatingConstraintsResumeImplicationListDataType

var _ Updater = (*OperatingConstraintsResumeImplicationListDataType)(nil)

func (r *OperatingConstraintsResumeImplicationListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	return updateListField(&r.OperatingConstraintsResumeImplicationData, newList, func(l *OperatingConstraintsResumeImplicationListDataType) []OperatingConstraintsResumeImplicationDataType {
		return l.OperatingConstraintsResumeImplicationData
	}, remoteWrite, persist, filterPartial, filterDelete, cmdFunction)
}
