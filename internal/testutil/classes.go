package testutil

import types "github.com/aasanchez/ocpp21types"

// ACChargingParametersType returns a valid ACChargingParametersType with its
// required fields.
func ACChargingParametersType() types.ACChargingParametersType {
	return types.NewACChargingParametersType(
		types.ACChargingParametersTypeFields{
			EnergyAmount: Decimal(),
			EvMinCurrent: Decimal(),
			EvMaxCurrent: Decimal(),
			EvMaxVoltage: Decimal(),
			CustomData:   nil,
		},
	)
}

// APNType returns a valid APNType with its required fields.
func APNType() types.APNType {
	return must(types.NewAPNType(types.APNTypeFields{
		Apn:                     String2000(),
		ApnUserName:             nil,
		ApnPassword:             nil,
		SimPin:                  nil,
		PreferredNetwork:        nil,
		UseOnlyPreferredNetwork: nil,
		ApnAuthentication:       types.APNAuthenticationEnumTypePAP,
		CustomData:              nil,
	}))
}

// AbsolutePriceScheduleType returns a valid AbsolutePriceScheduleType with its
// required fields.
func AbsolutePriceScheduleType() types.AbsolutePriceScheduleType {
	return must(
		types.NewAbsolutePriceScheduleType(
			types.AbsolutePriceScheduleTypeFields{
				TimeAnchor:               DateTime(),
				PriceScheduleID:          Integer(validInteger),
				PriceScheduleDescription: nil,
				Currency:                 String3(),
				Language:                 String8(),
				PriceAlgorithm:           String2000(),
				PriceRuleStacks: []types.PriceRuleStackType{
					PriceRuleStackType(),
				},
				TaxRules:                   nil,
				AdditionalSelectedServices: nil,
				OverstayRuleList:           nil,
				MinimumCost:                nil,
				MaximumCost:                nil,
				CustomData:                 nil,
			},
		),
	)
}

// AdditionalInfoType returns a valid AdditionalInfoType with its required
// fields.
func AdditionalInfoType() types.AdditionalInfoType {
	return types.NewAdditionalInfoType(types.AdditionalInfoTypeFields{
		AdditionalIdToken: Identifier255(),
		Type:              String50(),
		CustomData:        nil,
	})
}

// AdditionalSelectedServicesType returns a valid AdditionalSelectedServicesType
// with its required fields.
func AdditionalSelectedServicesType() types.AdditionalSelectedServicesType {
	return types.NewAdditionalSelectedServicesType(
		types.AdditionalSelectedServicesTypeFields{
			ServiceName: String80(),
			ServiceFee:  RationalNumberType(),
			CustomData:  nil,
		},
	)
}

// AddressType returns a valid AddressType with its required fields.
func AddressType() types.AddressType {
	return types.NewAddressType(types.AddressTypeFields{
		Name:       String50(),
		Address1:   String100(),
		Address2:   nil,
		City:       String100(),
		PostalCode: nil,
		Country:    String50(),
		CustomData: nil,
	})
}

// AuthorizationData returns a valid AuthorizationData with its required fields.
func AuthorizationData() types.AuthorizationData {
	return must(types.NewAuthorizationData(types.AuthorizationDataFields{
		IdTokenInfo: nil,
		IdToken:     IdTokenType(),
		CustomData:  nil,
	}))
}

// BatteryDataType returns a valid BatteryDataType with its required fields.
func BatteryDataType() types.BatteryDataType {
	return must(types.NewBatteryDataType(types.BatteryDataTypeFields{
		EvseId:         Integer(validInteger),
		SerialNumber:   String50(),
		SoC:            Decimal(),
		SoH:            Decimal(),
		ProductionDate: nil,
		VendorInfo:     nil,
		CustomData:     nil,
	}))
}

// CertificateHashDataChainType returns a valid CertificateHashDataChainType
// with its required fields.
func CertificateHashDataChainType() types.CertificateHashDataChainType {
	return must(
		types.NewCertificateHashDataChainType(
			types.CertificateHashDataChainTypeFields{
				CertificateType:          types.GetCertificateIdUseEnumTypeV2GRootCertificate,
				CertificateHashData:      CertificateHashDataType(),
				ChildCertificateHashData: nil,
				CustomData:               nil,
			},
		),
	)
}

// CertificateHashDataType returns a valid CertificateHashDataType with its
// required fields.
func CertificateHashDataType() types.CertificateHashDataType {
	return must(
		types.NewCertificateHashDataType(types.CertificateHashDataTypeFields{
			HashAlgorithm:  types.HashAlgorithmEnumTypeSHA256,
			IssuerNameHash: Identifier128(),
			IssuerKeyHash:  String128(),
			SerialNumber:   Identifier40(),
			CustomData:     nil,
		}),
	)
}

// CertificateStatusRequestInfoType returns a valid
// CertificateStatusRequestInfoType with its required fields.
func CertificateStatusRequestInfoType() types.CertificateStatusRequestInfoType {
	return must(
		types.NewCertificateStatusRequestInfoType(
			types.CertificateStatusRequestInfoTypeFields{
				Source:              types.CertificateStatusSourceEnumTypeCRL,
				Urls:                []types.String2000{String2000()},
				CertificateHashData: CertificateHashDataType(),
				CustomData:          nil,
			},
		),
	)
}

// CertificateStatusType returns a valid CertificateStatusType with its required
// fields.
func CertificateStatusType() types.CertificateStatusType {
	return must(
		types.NewCertificateStatusType(types.CertificateStatusTypeFields{
			Source:              types.CertificateStatusSourceEnumTypeCRL,
			Status:              types.CertificateStatusEnumTypeGood,
			NextUpdate:          DateTime(),
			CertificateHashData: CertificateHashDataType(),
			CustomData:          nil,
		}),
	)
}

// ChargingLimitType returns a valid ChargingLimitType with its required fields.
func ChargingLimitType() types.ChargingLimitType {
	return types.NewChargingLimitType(types.ChargingLimitTypeFields{
		ChargingLimitSource: String20(),
		IsLocalGeneration:   nil,
		IsGridCritical:      nil,
		CustomData:          nil,
	})
}

// ChargingNeedsType returns a valid ChargingNeedsType with its required fields.
func ChargingNeedsType() types.ChargingNeedsType {
	return must(types.NewChargingNeedsType(types.ChargingNeedsTypeFields{
		RequestedEnergyTransfer: types.EnergyTransferModeEnumTypeACsinglephase,
		AvailableEnergyTransfer: nil,
		ControlMode:             nil,
		MobilityNeedsMode:       nil,
		DepartureTime:           nil,
		V2xChargingParameters:   nil,
		DcChargingParameters:    nil,
		AcChargingParameters:    nil,
		EvEnergyOffer:           nil,
		DerChargingParameters:   nil,
		CustomData:              nil,
	}))
}

// ChargingPeriodType returns a valid ChargingPeriodType with its required
// fields.
func ChargingPeriodType() types.ChargingPeriodType {
	return must(types.NewChargingPeriodType(types.ChargingPeriodTypeFields{
		TariffId:    nil,
		StartPeriod: DateTime(),
		Dimensions:  nil,
		CustomData:  nil,
	}))
}

// ChargingProfileCriterionType returns a valid ChargingProfileCriterionType
// with its required fields.
func ChargingProfileCriterionType() types.ChargingProfileCriterionType {
	return must(
		types.NewChargingProfileCriterionType(
			types.ChargingProfileCriterionTypeFields{
				ChargingProfilePurpose: nil,
				StackLevel:             nil,
				ChargingProfileId:      nil,
				ChargingLimitSource:    nil,
				CustomData:             nil,
			},
		),
	)
}

// ChargingProfileType returns a valid ChargingProfileType with its required
// fields.
func ChargingProfileType() types.ChargingProfileType {
	return must(types.NewChargingProfileType(types.ChargingProfileTypeFields{
		Id:                          Integer(validInteger),
		StackLevel:                  Integer(validInteger),
		ChargingProfilePurpose:      types.ChargingProfilePurposeEnumTypeTxDefaultProfile,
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

// ChargingSchedulePeriodType returns a valid ChargingSchedulePeriodType with
// its required fields.
func ChargingSchedulePeriodType() types.ChargingSchedulePeriodType {
	return must(
		types.NewChargingSchedulePeriodType(
			types.ChargingSchedulePeriodTypeFields{
				StartPeriod:            Integer(validInteger),
				Limit:                  nil,
				LimitL2:                nil,
				LimitL3:                nil,
				NumberPhases:           nil,
				PhaseToUse:             nil,
				DischargeLimit:         nil,
				DischargeLimitL2:       nil,
				DischargeLimitL3:       nil,
				Setpoint:               nil,
				SetpointL2:             nil,
				SetpointL3:             nil,
				SetpointReactive:       nil,
				SetpointReactiveL2:     nil,
				SetpointReactiveL3:     nil,
				PreconditioningRequest: nil,
				EvseSleep:              nil,
				V2xBaseline:            nil,
				OperationMode:          nil,
				V2xFreqWattCurve:       nil,
				V2xSignalWattCurve:     nil,
				CustomData:             nil,
			},
		),
	)
}

// ChargingScheduleType returns a valid ChargingScheduleType with its required
// fields.
func ChargingScheduleType() types.ChargingScheduleType {
	return must(types.NewChargingScheduleType(types.ChargingScheduleTypeFields{
		Id:               Integer(validInteger),
		StartSchedule:    nil,
		Duration:         nil,
		ChargingRateUnit: types.ChargingRateUnitEnumTypeW,
		MinChargingRate:  nil,
		PowerTolerance:   nil,
		SignatureId:      nil,
		DigestValue:      nil,
		UseLocalTime:     nil,
		RandomizedDelay:  nil,
		SalesTariff:      nil,
		ChargingSchedulePeriod: []types.ChargingSchedulePeriodType{
			ChargingSchedulePeriodType(),
		},
		AbsolutePriceSchedule: nil,
		PriceLevelSchedule:    nil,
		LimitAtSoC:            nil,
		CustomData:            nil,
	}))
}

// ChargingScheduleUpdateType returns a valid ChargingScheduleUpdateType with
// its required fields.
func ChargingScheduleUpdateType() types.ChargingScheduleUpdateType {
	return must(
		types.NewChargingScheduleUpdateType(
			types.ChargingScheduleUpdateTypeFields{
				Limit:              nil,
				LimitL2:            nil,
				LimitL3:            nil,
				DischargeLimit:     nil,
				DischargeLimitL2:   nil,
				DischargeLimitL3:   nil,
				Setpoint:           nil,
				SetpointL2:         nil,
				SetpointL3:         nil,
				SetpointReactive:   nil,
				SetpointReactiveL2: nil,
				SetpointReactiveL3: nil,
				CustomData:         nil,
			},
		),
	)
}

// ChargingStationType returns a valid ChargingStationType with its required
// fields.
func ChargingStationType() types.ChargingStationType {
	return types.NewChargingStationType(types.ChargingStationTypeFields{
		SerialNumber:    nil,
		Model:           String20(),
		VendorName:      String50(),
		FirmwareVersion: nil,
		Modem:           nil,
		CustomData:      nil,
	})
}

// ClearChargingProfileType returns a valid ClearChargingProfileType with its
// required fields.
func ClearChargingProfileType() types.ClearChargingProfileType {
	return must(
		types.NewClearChargingProfileType(types.ClearChargingProfileTypeFields{
			EvseId:                 nil,
			ChargingProfilePurpose: nil,
			StackLevel:             nil,
			CustomData:             nil,
		}),
	)
}

// ClearMonitoringResultType returns a valid ClearMonitoringResultType with its
// required fields.
func ClearMonitoringResultType() types.ClearMonitoringResultType {
	return must(
		types.NewClearMonitoringResultType(
			types.ClearMonitoringResultTypeFields{
				Status:     types.ClearMonitoringStatusEnumTypeAccepted,
				Id:         Integer(validInteger),
				StatusInfo: nil,
				CustomData: nil,
			},
		),
	)
}

// ClearTariffsResultType returns a valid ClearTariffsResultType with its
// required fields.
func ClearTariffsResultType() types.ClearTariffsResultType {
	return must(
		types.NewClearTariffsResultType(types.ClearTariffsResultTypeFields{
			TariffId:   nil,
			Status:     types.TariffClearStatusEnumTypeAccepted,
			StatusInfo: nil,
			CustomData: nil,
		}),
	)
}

// ComponentType returns a valid ComponentType with its required fields.
func ComponentType() types.ComponentType {
	return must(types.NewComponentType(types.ComponentTypeFields{
		Name:       Identifier50(),
		Instance:   nil,
		Evse:       nil,
		CustomData: nil,
	}))
}

// ComponentVariableType returns a valid ComponentVariableType with its required
// fields.
func ComponentVariableType() types.ComponentVariableType {
	return types.NewComponentVariableType(types.ComponentVariableTypeFields{
		Component:  ComponentType(),
		Variable:   nil,
		CustomData: nil,
	})
}

// CompositeScheduleType returns a valid CompositeScheduleType with its required
// fields.
func CompositeScheduleType() types.CompositeScheduleType {
	return must(
		types.NewCompositeScheduleType(types.CompositeScheduleTypeFields{
			EvseId:           Integer(validInteger),
			Duration:         Integer(validInteger),
			ScheduleStart:    DateTime(),
			ChargingRateUnit: types.ChargingRateUnitEnumTypeW,
			ChargingSchedulePeriod: []types.ChargingSchedulePeriodType{
				ChargingSchedulePeriodType(),
			},
			CustomData: nil,
		}),
	)
}

// ConstantStreamDataType returns a valid ConstantStreamDataType with its
// required fields.
func ConstantStreamDataType() types.ConstantStreamDataType {
	return must(
		types.NewConstantStreamDataType(types.ConstantStreamDataTypeFields{
			Id:                   Integer(validInteger),
			VariableMonitoringId: Integer(validInteger),
			Params:               PeriodicEventStreamParamsType(),
			CustomData:           nil,
		}),
	)
}

// ConsumptionCostType returns a valid ConsumptionCostType with its required
// fields.
func ConsumptionCostType() types.ConsumptionCostType {
	return must(types.NewConsumptionCostType(types.ConsumptionCostTypeFields{
		StartValue: Decimal(),
		Cost:       []types.CostType{CostType()},
		CustomData: nil,
	}))
}

// CostDetailsType returns a valid CostDetailsType with its required fields.
func CostDetailsType() types.CostDetailsType {
	return must(types.NewCostDetailsType(types.CostDetailsTypeFields{
		FailureToCalculate: nil,
		FailureReason:      nil,
		ChargingPeriods:    nil,
		TotalCost:          TotalCostType(),
		TotalUsage:         TotalUsageType(),
		CustomData:         nil,
	}))
}

// CostDimensionType returns a valid CostDimensionType with its required fields.
func CostDimensionType() types.CostDimensionType {
	return must(types.NewCostDimensionType(types.CostDimensionTypeFields{
		Type:       types.CostDimensionEnumTypeEnergy,
		Volume:     Decimal(),
		CustomData: nil,
	}))
}

// CostType returns a valid CostType with its required fields.
func CostType() types.CostType {
	return must(types.NewCostType(types.CostTypeFields{
		CostKind:         types.CostKindEnumTypeCarbonDioxideEmission,
		Amount:           Integer(validInteger),
		AmountMultiplier: nil,
		CustomData:       nil,
	}))
}

// CustomDataType returns a valid CustomDataType with its required fields.
func CustomDataType() types.CustomDataType {
	return types.NewCustomDataType(types.CustomDataTypeFields{
		VendorId:   String255(),
		Properties: nil,
	})
}

// DCChargingParametersType returns a valid DCChargingParametersType with its
// required fields.
func DCChargingParametersType() types.DCChargingParametersType {
	return must(
		types.NewDCChargingParametersType(types.DCChargingParametersTypeFields{
			EvMaxCurrent:     Decimal(),
			EvMaxVoltage:     Decimal(),
			EvMaxPower:       nil,
			EvEnergyCapacity: nil,
			EnergyAmount:     nil,
			StateOfCharge:    nil,
			FullSoC:          nil,
			BulkSoC:          nil,
			CustomData:       nil,
		}),
	)
}

// DERChargingParametersType returns a valid DERChargingParametersType with its
// required fields.
func DERChargingParametersType() types.DERChargingParametersType {
	return must(
		types.NewDERChargingParametersType(
			types.DERChargingParametersTypeFields{
				EvSupportedDERControl:                  nil,
				EvOverExcitedMaxDischargePower:         nil,
				EvOverExcitedPowerFactor:               nil,
				EvUnderExcitedMaxDischargePower:        nil,
				EvUnderExcitedPowerFactor:              nil,
				MaxApparentPower:                       nil,
				MaxChargeApparentPower:                 nil,
				MaxChargeApparentPowerL2:               nil,
				MaxChargeApparentPowerL3:               nil,
				MaxDischargeApparentPower:              nil,
				MaxDischargeApparentPowerL2:            nil,
				MaxDischargeApparentPowerL3:            nil,
				MaxChargeReactivePower:                 nil,
				MaxChargeReactivePowerL2:               nil,
				MaxChargeReactivePowerL3:               nil,
				MinChargeReactivePower:                 nil,
				MinChargeReactivePowerL2:               nil,
				MinChargeReactivePowerL3:               nil,
				MaxDischargeReactivePower:              nil,
				MaxDischargeReactivePowerL2:            nil,
				MaxDischargeReactivePowerL3:            nil,
				MinDischargeReactivePower:              nil,
				MinDischargeReactivePowerL2:            nil,
				MinDischargeReactivePowerL3:            nil,
				NominalVoltage:                         nil,
				NominalVoltageOffset:                   nil,
				MaxNominalVoltage:                      nil,
				MinNominalVoltage:                      nil,
				EvInverterManufacturer:                 nil,
				EvInverterModel:                        nil,
				EvInverterSerialNumber:                 nil,
				EvInverterSwVersion:                    nil,
				EvInverterHwVersion:                    nil,
				EvIslandingDetectionMethod:             nil,
				EvIslandingTripTime:                    nil,
				EvMaximumLevel1DCInjection:             nil,
				EvDurationLevel1DCInjection:            nil,
				EvMaximumLevel2DCInjection:             nil,
				EvDurationLevel2DCInjection:            nil,
				EvReactiveSusceptance:                  nil,
				EvSessionTotalDischargeEnergyAvailable: nil,
				CustomData:                             nil,
			},
		),
	)
}

// DERCurveGetType returns a valid DERCurveGetType with its required fields.
func DERCurveGetType() types.DERCurveGetType {
	return must(types.NewDERCurveGetType(types.DERCurveGetTypeFields{
		Id:           Identifier36(),
		CurveType:    types.DERControlEnumTypeEnterService,
		IsDefault:    true,
		IsSuperseded: true,
		Curve:        DERCurveType(),
		CustomData:   nil,
	}))
}

// DERCurvePointsType returns a valid DERCurvePointsType with its required
// fields.
func DERCurvePointsType() types.DERCurvePointsType {
	return types.NewDERCurvePointsType(types.DERCurvePointsTypeFields{
		X:          Decimal(),
		Y:          Decimal(),
		CustomData: nil,
	})
}

// DERCurveType returns a valid DERCurveType with its required fields.
func DERCurveType() types.DERCurveType {
	return must(types.NewDERCurveType(types.DERCurveTypeFields{
		Priority:            Integer(validInteger),
		YUnit:               types.DERUnitEnumTypeNotApplicable,
		ResponseTime:        nil,
		StartTime:           nil,
		Duration:            nil,
		Hysteresis:          nil,
		VoltageParams:       nil,
		ReactivePowerParams: nil,
		CurveData:           []types.DERCurvePointsType{DERCurvePointsType()},
		CustomData:          nil,
	}))
}

// EVAbsolutePriceScheduleEntryType returns a valid
// EVAbsolutePriceScheduleEntryType with its required fields.
func EVAbsolutePriceScheduleEntryType() types.EVAbsolutePriceScheduleEntryType {
	return must(
		types.NewEVAbsolutePriceScheduleEntryType(
			types.EVAbsolutePriceScheduleEntryTypeFields{
				Duration:    Integer(validInteger),
				EvPriceRule: []types.EVPriceRuleType{EVPriceRuleType()},
				CustomData:  nil,
			},
		),
	)
}

// EVAbsolutePriceScheduleType returns a valid EVAbsolutePriceScheduleType with
// its required fields.
func EVAbsolutePriceScheduleType() types.EVAbsolutePriceScheduleType {
	return must(
		types.NewEVAbsolutePriceScheduleType(
			types.EVAbsolutePriceScheduleTypeFields{
				TimeAnchor:     DateTime(),
				Currency:       String3(),
				PriceAlgorithm: String2000(),
				EvAbsolutePriceScheduleEntries: []types.EVAbsolutePriceScheduleEntryType{
					EVAbsolutePriceScheduleEntryType(),
				},
				CustomData: nil,
			},
		),
	)
}

// EVEnergyOfferType returns a valid EVEnergyOfferType with its required fields.
func EVEnergyOfferType() types.EVEnergyOfferType {
	return must(types.NewEVEnergyOfferType(types.EVEnergyOfferTypeFields{
		EvPowerSchedule:         EVPowerScheduleType(),
		EvAbsolutePriceSchedule: nil,
		CustomData:              nil,
	}))
}

// EVPowerScheduleEntryType returns a valid EVPowerScheduleEntryType with its
// required fields.
func EVPowerScheduleEntryType() types.EVPowerScheduleEntryType {
	return types.NewEVPowerScheduleEntryType(
		types.EVPowerScheduleEntryTypeFields{
			Duration:   Integer(validInteger),
			Power:      Decimal(),
			CustomData: nil,
		},
	)
}

// EVPowerScheduleType returns a valid EVPowerScheduleType with its required
// fields.
func EVPowerScheduleType() types.EVPowerScheduleType {
	return must(types.NewEVPowerScheduleType(types.EVPowerScheduleTypeFields{
		TimeAnchor: DateTime(),
		EvPowerScheduleEntries: []types.EVPowerScheduleEntryType{
			EVPowerScheduleEntryType(),
		},
		CustomData: nil,
	}))
}

// EVPriceRuleType returns a valid EVPriceRuleType with its required fields.
func EVPriceRuleType() types.EVPriceRuleType {
	return types.NewEVPriceRuleType(types.EVPriceRuleTypeFields{
		EnergyFee:       Decimal(),
		PowerRangeStart: Decimal(),
		CustomData:      nil,
	})
}

// EVSEType returns a valid EVSEType with its required fields.
func EVSEType() types.EVSEType {
	return must(types.NewEVSEType(types.EVSETypeFields{
		Id:          Integer(validInteger),
		ConnectorId: nil,
		CustomData:  nil,
	}))
}

// EnterServiceGetType returns a valid EnterServiceGetType with its required
// fields.
func EnterServiceGetType() types.EnterServiceGetType {
	return must(types.NewEnterServiceGetType(types.EnterServiceGetTypeFields{
		Id:           Identifier36(),
		EnterService: EnterServiceType(),
		CustomData:   nil,
	}))
}

// EnterServiceType returns a valid EnterServiceType with its required fields.
func EnterServiceType() types.EnterServiceType {
	return must(types.NewEnterServiceType(types.EnterServiceTypeFields{
		Priority:    Integer(validInteger),
		HighVoltage: Decimal(),
		LowVoltage:  Decimal(),
		HighFreq:    Decimal(),
		LowFreq:     Decimal(),
		Delay:       nil,
		RandomDelay: nil,
		RampRate:    nil,
		CustomData:  nil,
	}))
}

// EventDataType returns a valid EventDataType with its required fields.
func EventDataType() types.EventDataType {
	return must(types.NewEventDataType(types.EventDataTypeFields{
		EventId:               Integer(validInteger),
		Timestamp:             DateTime(),
		Trigger:               types.EventTriggerEnumTypeAlerting,
		Cause:                 nil,
		ActualValue:           String2500(),
		TechCode:              nil,
		TechInfo:              nil,
		Cleared:               nil,
		TransactionId:         nil,
		VariableMonitoringId:  nil,
		EventNotificationType: types.EventNotificationEnumTypeHardWiredNotification,
		Severity:              nil,
		Component:             ComponentType(),
		Variable:              VariableType(),
		CustomData:            nil,
	}))
}

// FirmwareType returns a valid FirmwareType with its required fields.
func FirmwareType() types.FirmwareType {
	return types.NewFirmwareType(types.FirmwareTypeFields{
		Location:           String2000(),
		RetrieveDateTime:   DateTime(),
		InstallDateTime:    nil,
		SigningCertificate: nil,
		Signature:          nil,
		CustomData:         nil,
	})
}

// FixedPFGetType returns a valid FixedPFGetType with its required fields.
func FixedPFGetType() types.FixedPFGetType {
	return must(types.NewFixedPFGetType(types.FixedPFGetTypeFields{
		Id:           Identifier36(),
		IsDefault:    true,
		IsSuperseded: true,
		FixedPF:      FixedPFType(),
		CustomData:   nil,
	}))
}

// FixedPFType returns a valid FixedPFType with its required fields.
func FixedPFType() types.FixedPFType {
	return must(types.NewFixedPFType(types.FixedPFTypeFields{
		Priority:     Integer(validInteger),
		Displacement: Decimal(),
		Excitation:   true,
		StartTime:    nil,
		Duration:     nil,
		CustomData:   nil,
	}))
}

// FixedVarGetType returns a valid FixedVarGetType with its required fields.
func FixedVarGetType() types.FixedVarGetType {
	return must(types.NewFixedVarGetType(types.FixedVarGetTypeFields{
		Id:           Identifier36(),
		IsDefault:    true,
		IsSuperseded: true,
		FixedVar:     FixedVarType(),
		CustomData:   nil,
	}))
}

// FixedVarType returns a valid FixedVarType with its required fields.
func FixedVarType() types.FixedVarType {
	return must(types.NewFixedVarType(types.FixedVarTypeFields{
		Priority:   Integer(validInteger),
		Setpoint:   Decimal(),
		Unit:       types.DERUnitEnumTypeNotApplicable,
		StartTime:  nil,
		Duration:   nil,
		CustomData: nil,
	}))
}

// FreqDroopGetType returns a valid FreqDroopGetType with its required fields.
func FreqDroopGetType() types.FreqDroopGetType {
	return must(types.NewFreqDroopGetType(types.FreqDroopGetTypeFields{
		Id:           Identifier36(),
		IsDefault:    true,
		IsSuperseded: true,
		FreqDroop:    FreqDroopType(),
		CustomData:   nil,
	}))
}

// FreqDroopType returns a valid FreqDroopType with its required fields.
func FreqDroopType() types.FreqDroopType {
	return must(types.NewFreqDroopType(types.FreqDroopTypeFields{
		Priority:     Integer(validInteger),
		OverFreq:     Decimal(),
		UnderFreq:    Decimal(),
		OverDroop:    Decimal(),
		UnderDroop:   Decimal(),
		ResponseTime: Decimal(),
		StartTime:    nil,
		Duration:     nil,
		CustomData:   nil,
	}))
}

// GetVariableDataType returns a valid GetVariableDataType with its required
// fields.
func GetVariableDataType() types.GetVariableDataType {
	return must(types.NewGetVariableDataType(types.GetVariableDataTypeFields{
		AttributeType: nil,
		Component:     ComponentType(),
		Variable:      VariableType(),
		CustomData:    nil,
	}))
}

// GetVariableResultType returns a valid GetVariableResultType with its required
// fields.
func GetVariableResultType() types.GetVariableResultType {
	return must(
		types.NewGetVariableResultType(types.GetVariableResultTypeFields{
			AttributeStatus:     types.GetVariableStatusEnumTypeAccepted,
			AttributeType:       nil,
			AttributeValue:      new(String2500()),
			Component:           ComponentType(),
			Variable:            VariableType(),
			AttributeStatusInfo: nil,
			CustomData:          nil,
		}),
	)
}

// GradientGetType returns a valid GradientGetType with its required fields.
func GradientGetType() types.GradientGetType {
	return must(types.NewGradientGetType(types.GradientGetTypeFields{
		Id:         Identifier36(),
		Gradient:   GradientType(),
		CustomData: nil,
	}))
}

// GradientType returns a valid GradientType with its required fields.
func GradientType() types.GradientType {
	return must(types.NewGradientType(types.GradientTypeFields{
		Priority:     Integer(validInteger),
		Gradient:     Decimal(),
		SoftGradient: Decimal(),
		CustomData:   nil,
	}))
}

// HysteresisType returns a valid HysteresisType with its required fields.
func HysteresisType() types.HysteresisType {
	return types.NewHysteresisType(types.HysteresisTypeFields{
		HysteresisHigh:     nil,
		HysteresisLow:      nil,
		HysteresisDelay:    nil,
		HysteresisGradient: nil,
		CustomData:         nil,
	})
}

// IdTokenInfoType returns a valid IdTokenInfoType with its required fields.
func IdTokenInfoType() types.IdTokenInfoType {
	return must(types.NewIdTokenInfoType(types.IdTokenInfoTypeFields{
		Status:              types.AuthorizationStatusEnumTypeAccepted,
		CacheExpiryDateTime: nil,
		ChargingPriority:    nil,
		Language1:           nil,
		EvseId:              nil,
		Language2:           nil,
		GroupIdToken:        nil,
		PersonalMessage:     nil,
		CustomData:          nil,
	}))
}

// IdTokenType returns a valid IdTokenType with its required fields.
func IdTokenType() types.IdTokenType {
	return must(types.NewIdTokenType(types.IdTokenTypeFields{
		IdToken:        Identifier255(),
		Type:           String20(),
		AdditionalInfo: nil,
		CustomData:     nil,
	}))
}

// LimitAtSoCType returns a valid LimitAtSoCType with its required fields.
func LimitAtSoCType() types.LimitAtSoCType {
	return must(types.NewLimitAtSoCType(types.LimitAtSoCTypeFields{
		Soc:        Integer(validInteger),
		Limit:      Decimal(),
		CustomData: nil,
	}))
}

// LimitMaxDischargeGetType returns a valid LimitMaxDischargeGetType with its
// required fields.
func LimitMaxDischargeGetType() types.LimitMaxDischargeGetType {
	return must(
		types.NewLimitMaxDischargeGetType(types.LimitMaxDischargeGetTypeFields{
			Id:                Identifier36(),
			IsDefault:         true,
			IsSuperseded:      true,
			LimitMaxDischarge: LimitMaxDischargeType(),
			CustomData:        nil,
		}),
	)
}

// LimitMaxDischargeType returns a valid LimitMaxDischargeType with its required
// fields.
func LimitMaxDischargeType() types.LimitMaxDischargeType {
	return must(
		types.NewLimitMaxDischargeType(types.LimitMaxDischargeTypeFields{
			Priority:                Integer(validInteger),
			PctMaxDischargePower:    nil,
			StartTime:               nil,
			Duration:                nil,
			PowerMonitoringMustTrip: nil,
			CustomData:              nil,
		}),
	)
}

// LogParametersType returns a valid LogParametersType with its required fields.
func LogParametersType() types.LogParametersType {
	return types.NewLogParametersType(types.LogParametersTypeFields{
		RemoteLocation:  String2000(),
		OldestTimestamp: nil,
		LatestTimestamp: nil,
		CustomData:      nil,
	})
}

// MessageContentType returns a valid MessageContentType with its required
// fields.
func MessageContentType() types.MessageContentType {
	return must(types.NewMessageContentType(types.MessageContentTypeFields{
		Format:     types.MessageFormatEnumTypeASCII,
		Language:   nil,
		Content:    String1024(),
		CustomData: nil,
	}))
}

// MessageInfoType returns a valid MessageInfoType with its required fields.
func MessageInfoType() types.MessageInfoType {
	return must(types.NewMessageInfoType(types.MessageInfoTypeFields{
		Id:            Integer(validInteger),
		Priority:      types.MessagePriorityEnumTypeAlwaysFront,
		State:         nil,
		StartDateTime: nil,
		EndDateTime:   nil,
		TransactionId: nil,
		Message:       MessageContentType(),
		Display:       nil,
		MessageExtra:  nil,
		CustomData:    nil,
	}))
}

// MeterValueType returns a valid MeterValueType with its required fields.
func MeterValueType() types.MeterValueType {
	return must(types.NewMeterValueType(types.MeterValueTypeFields{
		Timestamp:    DateTime(),
		SampledValue: []types.SampledValueType{SampledValueType()},
		CustomData:   nil,
	}))
}

// ModemType returns a valid ModemType with its required fields.
func ModemType() types.ModemType {
	return types.NewModemType(types.ModemTypeFields{
		Iccid:      nil,
		Imsi:       nil,
		CustomData: nil,
	})
}

// MonitoringDataType returns a valid MonitoringDataType with its required
// fields.
func MonitoringDataType() types.MonitoringDataType {
	return must(types.NewMonitoringDataType(types.MonitoringDataTypeFields{
		Component: ComponentType(),
		Variable:  VariableType(),
		VariableMonitoring: []types.VariableMonitoringType{
			VariableMonitoringType(),
		},
		CustomData: nil,
	}))
}

// NetworkConnectionProfileType returns a valid NetworkConnectionProfileType
// with its required fields.
func NetworkConnectionProfileType() types.NetworkConnectionProfileType {
	return must(
		types.NewNetworkConnectionProfileType(
			types.NetworkConnectionProfileTypeFields{
				OcppVersion:       nil,
				OcppInterface:     types.OCPPInterfaceEnumTypeWired0,
				OcppTransport:     types.OCPPTransportEnumTypeJSON,
				MessageTimeout:    Integer(validInteger),
				OcppCsmsUrl:       String2000(),
				SecurityProfile:   Integer(validInteger),
				Identity:          nil,
				BasicAuthPassword: nil,
				Vpn:               nil,
				Apn:               nil,
				CustomData:        nil,
			},
		),
	)
}

// OCSPRequestDataType returns a valid OCSPRequestDataType with its required
// fields.
func OCSPRequestDataType() types.OCSPRequestDataType {
	return must(types.NewOCSPRequestDataType(types.OCSPRequestDataTypeFields{
		HashAlgorithm:  types.HashAlgorithmEnumTypeSHA256,
		IssuerNameHash: Identifier128(),
		IssuerKeyHash:  String128(),
		SerialNumber:   Identifier40(),
		ResponderURL:   String2000(),
		CustomData:     nil,
	}))
}

// OverstayRuleListType returns a valid OverstayRuleListType with its required
// fields.
func OverstayRuleListType() types.OverstayRuleListType {
	return must(types.NewOverstayRuleListType(types.OverstayRuleListTypeFields{
		OverstayTimeThreshold:  nil,
		OverstayPowerThreshold: nil,
		OverstayRule:           []types.OverstayRuleType{OverstayRuleType()},
		CustomData:             nil,
	}))
}

// OverstayRuleType returns a valid OverstayRuleType with its required fields.
func OverstayRuleType() types.OverstayRuleType {
	return types.NewOverstayRuleType(types.OverstayRuleTypeFields{
		OverstayRuleDescription: nil,
		StartTime:               Integer(validInteger),
		OverstayFeePeriod:       Integer(validInteger),
		OverstayFee:             RationalNumberType(),
		CustomData:              nil,
	})
}

// PeriodicEventStreamParamsType returns a valid PeriodicEventStreamParamsType
// with its required fields.
func PeriodicEventStreamParamsType() types.PeriodicEventStreamParamsType {
	return must(
		types.NewPeriodicEventStreamParamsType(
			types.PeriodicEventStreamParamsTypeFields{
				Interval:   nil,
				Values:     nil,
				CustomData: nil,
			},
		),
	)
}

// PriceLevelScheduleEntryType returns a valid PriceLevelScheduleEntryType with
// its required fields.
func PriceLevelScheduleEntryType() types.PriceLevelScheduleEntryType {
	return must(
		types.NewPriceLevelScheduleEntryType(
			types.PriceLevelScheduleEntryTypeFields{
				Duration:   Integer(validInteger),
				PriceLevel: Integer(validInteger),
				CustomData: nil,
			},
		),
	)
}

// PriceLevelScheduleType returns a valid PriceLevelScheduleType with its
// required fields.
func PriceLevelScheduleType() types.PriceLevelScheduleType {
	return must(
		types.NewPriceLevelScheduleType(types.PriceLevelScheduleTypeFields{
			TimeAnchor:               DateTime(),
			PriceScheduleId:          Integer(validInteger),
			PriceScheduleDescription: nil,
			NumberOfPriceLevels:      Integer(validInteger),
			PriceLevelScheduleEntries: []types.PriceLevelScheduleEntryType{
				PriceLevelScheduleEntryType(),
			},
			CustomData: nil,
		}),
	)
}

// PriceRuleStackType returns a valid PriceRuleStackType with its required
// fields.
func PriceRuleStackType() types.PriceRuleStackType {
	return must(types.NewPriceRuleStackType(types.PriceRuleStackTypeFields{
		Duration:   Integer(validInteger),
		PriceRule:  []types.PriceRuleType{PriceRuleType()},
		CustomData: nil,
	}))
}

// PriceRuleType returns a valid PriceRuleType with its required fields.
func PriceRuleType() types.PriceRuleType {
	return must(types.NewPriceRuleType(types.PriceRuleTypeFields{
		ParkingFeePeriod:              nil,
		CarbonDioxideEmission:         nil,
		RenewableGenerationPercentage: nil,
		EnergyFee:                     RationalNumberType(),
		ParkingFee:                    nil,
		PowerRangeStart:               RationalNumberType(),
		CustomData:                    nil,
	}))
}

// PriceType returns a valid PriceType with its required fields.
func PriceType() types.PriceType {
	return must(types.NewPriceType(types.PriceTypeFields{
		ExclTax:    new(Decimal()),
		InclTax:    nil,
		TaxRates:   nil,
		CustomData: nil,
	}))
}

// RationalNumberType returns a valid RationalNumberType with its required
// fields.
func RationalNumberType() types.RationalNumberType {
	return types.NewRationalNumberType(types.RationalNumberTypeFields{
		Exponent:   Integer(validInteger),
		Value:      Integer(validInteger),
		CustomData: nil,
	})
}

// ReactivePowerParamsType returns a valid ReactivePowerParamsType with its
// required fields.
func ReactivePowerParamsType() types.ReactivePowerParamsType {
	return types.NewReactivePowerParamsType(types.ReactivePowerParamsTypeFields{
		VRef:                       nil,
		AutonomousVRefEnable:       nil,
		AutonomousVRefTimeConstant: nil,
		CustomData:                 nil,
	})
}

// RelativeTimeIntervalType returns a valid RelativeTimeIntervalType with its
// required fields.
func RelativeTimeIntervalType() types.RelativeTimeIntervalType {
	return types.NewRelativeTimeIntervalType(
		types.RelativeTimeIntervalTypeFields{
			Start:      Integer(validInteger),
			Duration:   nil,
			CustomData: nil,
		},
	)
}

// ReportDataType returns a valid ReportDataType with its required fields.
func ReportDataType() types.ReportDataType {
	return must(types.NewReportDataType(types.ReportDataTypeFields{
		Component: ComponentType(),
		Variable:  VariableType(),
		VariableAttribute: []types.VariableAttributeType{
			VariableAttributeType(),
		},
		VariableCharacteristics: nil,
		CustomData:              nil,
	}))
}

// SalesTariffEntryType returns a valid SalesTariffEntryType with its required
// fields.
func SalesTariffEntryType() types.SalesTariffEntryType {
	return must(types.NewSalesTariffEntryType(types.SalesTariffEntryTypeFields{
		EPriceLevel:          nil,
		RelativeTimeInterval: RelativeTimeIntervalType(),
		ConsumptionCost:      nil,
		CustomData:           nil,
	}))
}

// SalesTariffType returns a valid SalesTariffType with its required fields.
func SalesTariffType() types.SalesTariffType {
	return must(types.NewSalesTariffType(types.SalesTariffTypeFields{
		Id:                     Integer(validInteger),
		SalesTariffDescription: nil,
		NumEPriceLevels:        nil,
		SalesTariffEntry: []types.SalesTariffEntryType{
			SalesTariffEntryType(),
		},
		CustomData: nil,
	}))
}

// SampledValueType returns a valid SampledValueType with its required fields.
func SampledValueType() types.SampledValueType {
	return must(types.NewSampledValueType(types.SampledValueTypeFields{
		Value:            Decimal(),
		Measurand:        nil,
		Context:          nil,
		Phase:            nil,
		Location:         nil,
		SignedMeterValue: nil,
		UnitOfMeasure:    nil,
		CustomData:       nil,
	}))
}

// SetMonitoringDataType returns a valid SetMonitoringDataType with its required
// fields.
func SetMonitoringDataType() types.SetMonitoringDataType {
	return must(
		types.NewSetMonitoringDataType(types.SetMonitoringDataTypeFields{
			Id:                  nil,
			Transaction:         nil,
			Value:               Decimal(),
			Type:                types.MonitorEnumTypeUpperThreshold,
			Severity:            Integer(validInteger),
			Component:           ComponentType(),
			Variable:            VariableType(),
			PeriodicEventStream: nil,
			CustomData:          nil,
		}),
	)
}

// SetMonitoringResultType returns a valid SetMonitoringResultType with its
// required fields.
func SetMonitoringResultType() types.SetMonitoringResultType {
	return must(
		types.NewSetMonitoringResultType(types.SetMonitoringResultTypeFields{
			Id:         nil,
			Status:     types.SetMonitoringStatusEnumTypeAccepted,
			Type:       types.MonitorEnumTypeUpperThreshold,
			Severity:   Integer(validInteger),
			Component:  ComponentType(),
			Variable:   VariableType(),
			StatusInfo: nil,
			CustomData: nil,
		}),
	)
}

// SetVariableDataType returns a valid SetVariableDataType with its required
// fields.
func SetVariableDataType() types.SetVariableDataType {
	return must(types.NewSetVariableDataType(types.SetVariableDataTypeFields{
		AttributeType:  nil,
		AttributeValue: String2500(),
		Component:      ComponentType(),
		Variable:       VariableType(),
		CustomData:     nil,
	}))
}

// SetVariableResultType returns a valid SetVariableResultType with its required
// fields.
func SetVariableResultType() types.SetVariableResultType {
	return must(
		types.NewSetVariableResultType(types.SetVariableResultTypeFields{
			AttributeType:       nil,
			AttributeStatus:     types.SetVariableStatusEnumTypeAccepted,
			Component:           ComponentType(),
			Variable:            VariableType(),
			AttributeStatusInfo: nil,
			CustomData:          nil,
		}),
	)
}

// SignedMeterValueType returns a valid SignedMeterValueType with its required
// fields.
func SignedMeterValueType() types.SignedMeterValueType {
	return types.NewSignedMeterValueType(types.SignedMeterValueTypeFields{
		SignedMeterData: String32768(),
		SigningMethod:   nil,
		EncodingMethod:  String50(),
		PublicKey:       nil,
		CustomData:      nil,
	})
}

// StatusInfoType returns a valid StatusInfoType with its required fields.
func StatusInfoType() types.StatusInfoType {
	return types.NewStatusInfoType(types.StatusInfoTypeFields{
		ReasonCode:     String20(),
		AdditionalInfo: nil,
		CustomData:     nil,
	})
}

// StreamDataElementType returns a valid StreamDataElementType with its required
// fields.
func StreamDataElementType() types.StreamDataElementType {
	return types.NewStreamDataElementType(types.StreamDataElementTypeFields{
		T:          Decimal(),
		V:          String2500(),
		CustomData: nil,
	})
}

// TariffAssignmentType returns a valid TariffAssignmentType with its required
// fields.
func TariffAssignmentType() types.TariffAssignmentType {
	return must(types.NewTariffAssignmentType(types.TariffAssignmentTypeFields{
		TariffId:   String60(),
		TariffKind: types.TariffKindEnumTypeDefaultTariff,
		ValidFrom:  nil,
		EvseIds:    nil,
		IdTokens:   nil,
		CustomData: nil,
	}))
}

// TariffConditionsFixedType returns a valid TariffConditionsFixedType with its
// required fields.
func TariffConditionsFixedType() types.TariffConditionsFixedType {
	return must(
		types.NewTariffConditionsFixedType(
			types.TariffConditionsFixedTypeFields{
				StartTimeOfDay:     nil,
				EndTimeOfDay:       nil,
				DayOfWeek:          nil,
				ValidFromDate:      nil,
				ValidToDate:        nil,
				EvseKind:           nil,
				PaymentBrand:       nil,
				PaymentRecognition: nil,
				CustomData:         nil,
			},
		),
	)
}

// TariffConditionsType returns a valid TariffConditionsType with its required
// fields.
func TariffConditionsType() types.TariffConditionsType {
	return must(types.NewTariffConditionsType(types.TariffConditionsTypeFields{
		StartTimeOfDay:  nil,
		EndTimeOfDay:    nil,
		DayOfWeek:       nil,
		ValidFromDate:   nil,
		ValidToDate:     nil,
		EvseKind:        nil,
		MinEnergy:       nil,
		MaxEnergy:       nil,
		MinCurrent:      nil,
		MaxCurrent:      nil,
		MinPower:        nil,
		MaxPower:        nil,
		MinTime:         nil,
		MaxTime:         nil,
		MinChargingTime: nil,
		MaxChargingTime: nil,
		MinIdleTime:     nil,
		MaxIdleTime:     nil,
		CustomData:      nil,
	}))
}

// TariffEnergyPriceType returns a valid TariffEnergyPriceType with its required
// fields.
func TariffEnergyPriceType() types.TariffEnergyPriceType {
	return must(
		types.NewTariffEnergyPriceType(types.TariffEnergyPriceTypeFields{
			PriceKwh:   Decimal(),
			Conditions: nil,
			CustomData: nil,
		}),
	)
}

// TariffEnergyType returns a valid TariffEnergyType with its required fields.
func TariffEnergyType() types.TariffEnergyType {
	return must(types.NewTariffEnergyType(types.TariffEnergyTypeFields{
		TaxRates:   nil,
		Prices:     []types.TariffEnergyPriceType{TariffEnergyPriceType()},
		CustomData: nil,
	}))
}

// TariffFixedPriceType returns a valid TariffFixedPriceType with its required
// fields.
func TariffFixedPriceType() types.TariffFixedPriceType {
	return must(types.NewTariffFixedPriceType(types.TariffFixedPriceTypeFields{
		PriceFixed: Decimal(),
		Conditions: nil,
		CustomData: nil,
	}))
}

// TariffFixedType returns a valid TariffFixedType with its required fields.
func TariffFixedType() types.TariffFixedType {
	return must(types.NewTariffFixedType(types.TariffFixedTypeFields{
		Prices:     []types.TariffFixedPriceType{TariffFixedPriceType()},
		TaxRates:   nil,
		CustomData: nil,
	}))
}

// TariffTimePriceType returns a valid TariffTimePriceType with its required
// fields.
func TariffTimePriceType() types.TariffTimePriceType {
	return must(types.NewTariffTimePriceType(types.TariffTimePriceTypeFields{
		PriceMinute: Decimal(),
		Conditions:  nil,
		CustomData:  nil,
	}))
}

// TariffTimeType returns a valid TariffTimeType with its required fields.
func TariffTimeType() types.TariffTimeType {
	return must(types.NewTariffTimeType(types.TariffTimeTypeFields{
		Prices:     []types.TariffTimePriceType{TariffTimePriceType()},
		TaxRates:   nil,
		CustomData: nil,
	}))
}

// TariffType returns a valid TariffType with its required fields.
func TariffType() types.TariffType {
	return must(types.NewTariffType(types.TariffTypeFields{
		TariffId:         String60(),
		Currency:         String3(),
		ValidFrom:        nil,
		Description:      nil,
		Energy:           nil,
		ChargingTime:     nil,
		IdleTime:         nil,
		FixedFee:         nil,
		MinCost:          nil,
		MaxCost:          nil,
		ReservationTime:  nil,
		ReservationFixed: nil,
		CustomData:       nil,
	}))
}

// TaxRateType returns a valid TaxRateType with its required fields.
func TaxRateType() types.TaxRateType {
	return must(types.NewTaxRateType(types.TaxRateTypeFields{
		Type:       String20(),
		Tax:        Decimal(),
		Stack:      nil,
		CustomData: nil,
	}))
}

// TaxRuleType returns a valid TaxRuleType with its required fields.
func TaxRuleType() types.TaxRuleType {
	return must(types.NewTaxRuleType(types.TaxRuleTypeFields{
		TaxRuleID:                   Integer(validInteger),
		TaxRuleName:                 nil,
		TaxIncludedInPrice:          nil,
		AppliesToEnergyFee:          true,
		AppliesToParkingFee:         true,
		AppliesToOverstayFee:        true,
		AppliesToMinimumMaximumCost: true,
		TaxRate:                     RationalNumberType(),
		CustomData:                  nil,
	}))
}

// TotalCostType returns a valid TotalCostType with its required fields.
func TotalCostType() types.TotalCostType {
	return must(types.NewTotalCostType(types.TotalCostTypeFields{
		Currency:         String3(),
		TypeOfCost:       types.TariffCostEnumTypeNormalCost,
		Fixed:            nil,
		Energy:           nil,
		ChargingTime:     nil,
		IdleTime:         nil,
		ReservationTime:  nil,
		Total:            TotalPriceType(),
		ReservationFixed: nil,
		CustomData:       nil,
	}))
}

// TotalPriceType returns a valid TotalPriceType with its required fields.
func TotalPriceType() types.TotalPriceType {
	return must(types.NewTotalPriceType(types.TotalPriceTypeFields{
		ExclTax:    new(Decimal()),
		InclTax:    nil,
		CustomData: nil,
	}))
}

// TotalUsageType returns a valid TotalUsageType with its required fields.
func TotalUsageType() types.TotalUsageType {
	return types.NewTotalUsageType(types.TotalUsageTypeFields{
		Energy:          Decimal(),
		ChargingTime:    Integer(validInteger),
		IdleTime:        Integer(validInteger),
		ReservationTime: nil,
		CustomData:      nil,
	})
}

// TransactionLimitType returns a valid TransactionLimitType with its required
// fields.
func TransactionLimitType() types.TransactionLimitType {
	return must(types.NewTransactionLimitType(types.TransactionLimitTypeFields{
		MaxCost:    nil,
		MaxEnergy:  nil,
		MaxTime:    nil,
		MaxSoC:     nil,
		CustomData: nil,
	}))
}

// TransactionType returns a valid TransactionType with its required fields.
func TransactionType() types.TransactionType {
	return must(types.NewTransactionType(types.TransactionTypeFields{
		TransactionId:     Identifier36(),
		ChargingState:     nil,
		TimeSpentCharging: nil,
		StoppedReason:     nil,
		RemoteStartId:     nil,
		OperationMode:     nil,
		TariffId:          nil,
		TransactionLimit:  nil,
		CustomData:        nil,
	}))
}

// UnitOfMeasureType returns a valid UnitOfMeasureType with its required fields.
func UnitOfMeasureType() types.UnitOfMeasureType {
	return types.NewUnitOfMeasureType(types.UnitOfMeasureTypeFields{
		Unit:       nil,
		Multiplier: nil,
		CustomData: nil,
	})
}

// V2XChargingParametersType returns a valid V2XChargingParametersType with its
// required fields.
func V2XChargingParametersType() types.V2XChargingParametersType {
	return must(
		types.NewV2XChargingParametersType(
			types.V2XChargingParametersTypeFields{
				MinChargePower:        nil,
				MinChargePowerL2:      nil,
				MinChargePowerL3:      nil,
				MaxChargePower:        nil,
				MaxChargePowerL2:      nil,
				MaxChargePowerL3:      nil,
				MinDischargePower:     nil,
				MinDischargePowerL2:   nil,
				MinDischargePowerL3:   nil,
				MaxDischargePower:     nil,
				MaxDischargePowerL2:   nil,
				MaxDischargePowerL3:   nil,
				MinChargeCurrent:      nil,
				MaxChargeCurrent:      nil,
				MinDischargeCurrent:   nil,
				MaxDischargeCurrent:   nil,
				MinVoltage:            nil,
				MaxVoltage:            nil,
				EvTargetEnergyRequest: nil,
				EvMinEnergyRequest:    nil,
				EvMaxEnergyRequest:    nil,
				EvMinV2XEnergyRequest: nil,
				EvMaxV2XEnergyRequest: nil,
				TargetSoC:             nil,
				CustomData:            nil,
			},
		),
	)
}

// V2XFreqWattPointType returns a valid V2XFreqWattPointType with its required
// fields.
func V2XFreqWattPointType() types.V2XFreqWattPointType {
	return types.NewV2XFreqWattPointType(types.V2XFreqWattPointTypeFields{
		Frequency:  Decimal(),
		Power:      Decimal(),
		CustomData: nil,
	})
}

// V2XSignalWattPointType returns a valid V2XSignalWattPointType with its
// required fields.
func V2XSignalWattPointType() types.V2XSignalWattPointType {
	return types.NewV2XSignalWattPointType(types.V2XSignalWattPointTypeFields{
		Signal:     Integer(validInteger),
		Power:      Decimal(),
		CustomData: nil,
	})
}

// VPNType returns a valid VPNType with its required fields.
func VPNType() types.VPNType {
	return must(types.NewVPNType(types.VPNTypeFields{
		Server:     String2000(),
		User:       String50(),
		Group:      nil,
		Password:   String64(),
		Key:        String255(),
		Type:       types.VPNEnumTypeIKEv2,
		CustomData: nil,
	}))
}

// VariableAttributeType returns a valid VariableAttributeType with its required
// fields.
func VariableAttributeType() types.VariableAttributeType {
	return must(
		types.NewVariableAttributeType(types.VariableAttributeTypeFields{
			Type:       nil,
			Value:      new(String2500()),
			Mutability: nil,
			Persistent: nil,
			Constant:   nil,
			CustomData: nil,
		}),
	)
}

// VariableCharacteristicsType returns a valid VariableCharacteristicsType with
// its required fields.
func VariableCharacteristicsType() types.VariableCharacteristicsType {
	return must(
		types.NewVariableCharacteristicsType(
			types.VariableCharacteristicsTypeFields{
				Unit:               nil,
				DataType:           types.DataEnumTypeString,
				MinLimit:           nil,
				MaxLimit:           nil,
				MaxElements:        nil,
				ValuesList:         nil,
				SupportsMonitoring: true,
				CustomData:         nil,
			},
		),
	)
}

// VariableMonitoringType returns a valid VariableMonitoringType with its
// required fields.
func VariableMonitoringType() types.VariableMonitoringType {
	return must(
		types.NewVariableMonitoringType(types.VariableMonitoringTypeFields{
			Id:                    Integer(validInteger),
			Transaction:           true,
			Value:                 Decimal(),
			Type:                  types.MonitorEnumTypeUpperThreshold,
			Severity:              Integer(validInteger),
			EventNotificationType: types.EventNotificationEnumTypeHardWiredNotification,
			CustomData:            nil,
		}),
	)
}

// VariableType returns a valid VariableType with its required fields.
func VariableType() types.VariableType {
	return types.NewVariableType(types.VariableTypeFields{
		Name:       Identifier50(),
		Instance:   nil,
		CustomData: nil,
	})
}

// VoltageParamsType returns a valid VoltageParamsType with its required fields.
func VoltageParamsType() types.VoltageParamsType {
	return must(types.NewVoltageParamsType(types.VoltageParamsTypeFields{
		Hv10MinMeanValue:     nil,
		Hv10MinMeanTripDelay: nil,
		PowerDuringCessation: nil,
		CustomData:           nil,
	}))
}
