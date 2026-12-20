package testutil

import types "github.com/aasanchez/ocpp21types"

// TxProfile returns a valid ChargingProfileType whose ChargingProfilePurpose
// is TxProfile, as RequestStartTransactionRequest needs (section 1.66.1).
func TxProfile() types.ChargingProfileType {
	const purpose = types.ChargingProfilePurposeEnumTypeTxProfile

	return must(types.NewChargingProfileType(types.ChargingProfileTypeFields{
		Id:                          Integer(validInteger),
		StackLevel:                  Integer(validInteger),
		ChargingProfilePurpose:      purpose,
		ChargingProfileKind:         types.ChargingProfileKindEnumTypeAbsolute,
		RecurrencyKind:              nil,
		ValidFrom:                   nil,
		ValidTo:                     nil,
		TransactionId:               nil,
		MaxOfflineDuration:          nil,
		InvalidAfterOfflineDuration: nil,
		DynUpdateInterval:           nil,
		DynUpdateTime:               nil,
		PriceScheduleSignature:      nil,
		ChargingSchedule: []types.ChargingScheduleType{
			ChargingScheduleType(),
		},
		CustomData: nil,
	}))
}
