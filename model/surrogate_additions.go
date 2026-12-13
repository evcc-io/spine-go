package model

// SurrogateDescriptionListDataType

var _ Updater = (*SurrogateDescriptionListDataType)(nil)

func (r *SurrogateDescriptionListDataType) UpdateList(remoteWrite, persist bool, newList any, filterPartial, filterDelete *FilterType, cmdFunction *FunctionType) (any, bool) {
	var newData []SurrogateDescriptionDataType
	if newList != nil {
		newData = newList.(*SurrogateDescriptionListDataType).SurrogateDescriptionData
	}

	data, success := UpdateList(remoteWrite, r.SurrogateDescriptionData, newData, filterPartial, filterDelete, cmdFunction)

	if success && persist {
		r.SurrogateDescriptionData = data
	}

	return data, success
}
