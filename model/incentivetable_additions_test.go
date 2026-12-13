package model

import (
	"testing"

	"github.com/evcc-io/spine-go/util"
	"github.com/stretchr/testify/assert"
)

func incentiveSlot(id uint, value float64) IncentiveTableIncentiveSlotType {
	return IncentiveTableIncentiveSlotType{
		TimeInterval: &TimeTableDataType{
			TimeSlotId: util.Ptr(TimeSlotIdType(id)),
			StartTime:  &AbsoluteOrRecurringTimeType{DateTime: NewDateTimeType("2024-01-01T00:00:00Z")},
		},
		Tier: []IncentiveTableTierType{{
			Tier:      &TierDataType{TierId: util.Ptr(TierIdType(1))},
			Boundary:  []TierBoundaryDataType{{BoundaryId: util.Ptr(TierBoundaryIdType(1)), LowerBoundaryValue: NewScaledNumberType(0)}},
			Incentive: []IncentiveDataType{{IncentiveId: util.Ptr(IncentiveIdType(1)), Value: NewScaledNumberType(value)}},
		}},
	}
}

func incentiveTable(id uint, slots ...IncentiveTableIncentiveSlotType) IncentiveTableType {
	return IncentiveTableType{
		Tariff:        &TariffDataType{TariffId: util.Ptr(TariffIdType(id))},
		IncentiveSlot: slots,
	}
}

func TestIncentiveTableDataType_Update(t *testing.T) {
	partial := NewFilterTypePartial()
	existing := []IncentiveTableType{incentiveTable(1, incentiveSlot(1, 1)), incentiveTable(2, incentiveSlot(1, 2))}
	sut := IncentiveTableDataType{IncentiveTable: existing}

	// not persisted: append a slot, change a single value of an existing slot
	change := incentiveSlot(1, 5)
	change.TimeInterval = &TimeTableDataType{TimeSlotId: util.Ptr(TimeSlotIdType(1))}
	change.Tier[0].Boundary = nil
	data, success := sut.UpdateList(true, false, &IncentiveTableDataType{
		IncentiveTable: []IncentiveTableType{incentiveTable(2, change, incentiveSlot(2, 3))},
	}, partial, nil, nil)
	assert.True(t, success)
	want := incentiveTable(2, incentiveSlot(1, 5), incentiveSlot(2, 3))
	assert.Equal(t, []IncentiveTableType{existing[0], want}, data)
	assert.Equal(t, []IncentiveTableType{incentiveTable(1, incentiveSlot(1, 1)), incentiveTable(2, incentiveSlot(1, 2))}, sut.IncentiveTable)

	// delete-add replaces the table of the selected tariff
	filterDelete := &FilterType{
		CmdControl: &CmdControlType{Delete: &ElementTagType{}},
		IncentiveTableDataSelectors: &IncentiveTableDataSelectorsType{
			Tariff: &TariffListDataSelectorsType{TariffId: util.Ptr(TariffIdType(1))},
		},
	}
	_, success = sut.UpdateList(true, true, &IncentiveTableDataType{
		IncentiveTable: []IncentiveTableType{incentiveTable(1, incentiveSlot(7, 7))},
	}, partial, filterDelete, nil)
	assert.True(t, success)
	assert.Equal(t, []IncentiveTableType{existing[1], incentiveTable(1, incentiveSlot(7, 7))}, sut.IncentiveTable)

	// deleting elements is not supported
	filterDelete.IncentiveTableDataElements = &IncentiveTableDataElementsType{}
	_, success = sut.UpdateList(true, true, nil, nil, filterDelete, nil)
	assert.False(t, success)

	// delete without selector removes everything
	_, success = sut.UpdateList(true, true, nil, nil, &FilterType{CmdControl: &CmdControlType{Delete: &ElementTagType{}}}, nil)
	assert.True(t, success)
	assert.Empty(t, sut.IncentiveTable)
}

func incentiveTableDescription(id uint, label string, tierIds ...uint) IncentiveTableDescriptionType {
	description := IncentiveTableDescriptionType{
		TariffDescription: &TariffDescriptionDataType{
			TariffId:  util.Ptr(TariffIdType(id)),
			ScopeType: util.Ptr(ScopeTypeTypeIncentiveTableEnConsWithPoETF),
		},
	}
	for _, tierId := range tierIds {
		description.Tier = append(description.Tier, IncentiveTableDescriptionTierType{
			TierDescription:      &TierDescriptionDataType{TierId: util.Ptr(TierIdType(tierId)), Label: util.Ptr(LabelType(label))},
			IncentiveDescription: []IncentiveDescriptionDataType{{IncentiveId: util.Ptr(IncentiveIdType(1)), Currency: util.Ptr(CurrencyTypeEur)}},
		})
	}
	return description
}

func TestIncentiveTableDescriptionDataType_Update(t *testing.T) {
	partial := NewFilterTypePartial()
	sut := IncentiveTableDescriptionDataType{
		IncentiveTableDescription: []IncentiveTableDescriptionType{incentiveTableDescription(1, "a", 1), incentiveTableDescription(2, "a", 1)},
	}

	// add a tier, change the label of an existing one, keep the other tariff data
	_, success := sut.UpdateList(true, true, &IncentiveTableDescriptionDataType{
		IncentiveTableDescription: []IncentiveTableDescriptionType{{
			TariffDescription: &TariffDescriptionDataType{TariffId: util.Ptr(TariffIdType(1))},
			Tier: []IncentiveTableDescriptionTierType{
				{TierDescription: &TierDescriptionDataType{TierId: util.Ptr(TierIdType(1)), Label: util.Ptr(LabelType("b"))}},
				incentiveTableDescription(1, "a", 2).Tier[0],
			},
		}},
	}, partial, nil, nil)
	assert.True(t, success)
	want := incentiveTableDescription(1, "a", 1, 2)
	want.Tier[0].TierDescription.Label = util.Ptr(LabelType("b"))
	assert.Equal(t, []IncentiveTableDescriptionType{want, incentiveTableDescription(2, "a", 1)}, sut.IncentiveTableDescription)

	// delete-add replaces the description of the selected tariff
	filterDelete := &FilterType{
		CmdControl: &CmdControlType{Delete: &ElementTagType{}},
		IncentiveTableDescriptionDataSelectors: &IncentiveTableDescriptionDataSelectorsType{
			TariffDescription: &TariffDescriptionListDataSelectorsType{TariffId: util.Ptr(TariffIdType(1))},
		},
	}
	_, success = sut.UpdateList(true, true, &IncentiveTableDescriptionDataType{
		IncentiveTableDescription: []IncentiveTableDescriptionType{incentiveTableDescription(1, "c", 3)},
	}, partial, filterDelete, nil)
	assert.True(t, success)
	assert.Equal(t, []IncentiveTableDescriptionType{incentiveTableDescription(2, "a", 1), incentiveTableDescription(1, "c", 3)}, sut.IncentiveTableDescription)

	// a selector that matches nothing deletes nothing
	filterDelete.IncentiveTableDescriptionDataSelectors.TariffDescription = &TariffDescriptionListDataSelectorsType{
		ScopeType: util.Ptr(ScopeTypeTypeIncentiveTableEnProdWithTF),
	}
	_, success = sut.UpdateList(true, true, nil, nil, filterDelete, nil)
	assert.True(t, success)
	assert.Len(t, sut.IncentiveTableDescription, 2)
}
