// Package sample builds, for each message of ocpp21messages, the fields of
// a valid Request and Response with every field set. The race, fuzz and
// bench suites start from them.
package sample

import (
	"encoding/json"

	"github.com/aasanchez/ocpp21messages/adjustperiodiceventstream"
	"github.com/aasanchez/ocpp21messages/afrrsignal"
	"github.com/aasanchez/ocpp21messages/authorize"
	"github.com/aasanchez/ocpp21messages/batteryswap"
	"github.com/aasanchez/ocpp21messages/bootnotification"
	"github.com/aasanchez/ocpp21messages/cancelreservation"
	"github.com/aasanchez/ocpp21messages/certificatesigned"
	"github.com/aasanchez/ocpp21messages/changeavailability"
	"github.com/aasanchez/ocpp21messages/changetransactiontariff"
	"github.com/aasanchez/ocpp21messages/clearcache"
	"github.com/aasanchez/ocpp21messages/clearchargingprofile"
	"github.com/aasanchez/ocpp21messages/cleardercontrol"
	"github.com/aasanchez/ocpp21messages/cleardisplaymessage"
	"github.com/aasanchez/ocpp21messages/clearedcharginglimit"
	"github.com/aasanchez/ocpp21messages/cleartariffs"
	"github.com/aasanchez/ocpp21messages/clearvariablemonitoring"
	"github.com/aasanchez/ocpp21messages/closeperiodiceventstream"
	"github.com/aasanchez/ocpp21messages/costupdated"
	"github.com/aasanchez/ocpp21messages/customerinformation"
	"github.com/aasanchez/ocpp21messages/datatransfer"
	"github.com/aasanchez/ocpp21messages/deletecertificate"
	"github.com/aasanchez/ocpp21messages/firmwarestatusnotification"
	"github.com/aasanchez/ocpp21messages/get15118evcertificate"
	"github.com/aasanchez/ocpp21messages/getbasereport"
	"github.com/aasanchez/ocpp21messages/getcertificatechainstatus"
	"github.com/aasanchez/ocpp21messages/getcertificatestatus"
	"github.com/aasanchez/ocpp21messages/getchargingprofiles"
	"github.com/aasanchez/ocpp21messages/getcompositeschedule"
	"github.com/aasanchez/ocpp21messages/getdercontrol"
	"github.com/aasanchez/ocpp21messages/getdisplaymessages"
	"github.com/aasanchez/ocpp21messages/getinstalledcertificateids"
	"github.com/aasanchez/ocpp21messages/getlocallistversion"
	"github.com/aasanchez/ocpp21messages/getlog"
	"github.com/aasanchez/ocpp21messages/getmonitoringreport"
	"github.com/aasanchez/ocpp21messages/getperiodiceventstream"
	"github.com/aasanchez/ocpp21messages/getreport"
	"github.com/aasanchez/ocpp21messages/gettariffs"
	"github.com/aasanchez/ocpp21messages/gettransactionstatus"
	"github.com/aasanchez/ocpp21messages/getvariables"
	"github.com/aasanchez/ocpp21messages/heartbeat"
	"github.com/aasanchez/ocpp21messages/installcertificate"
	"github.com/aasanchez/ocpp21messages/logstatusnotification"
	"github.com/aasanchez/ocpp21messages/metervalues"
	"github.com/aasanchez/ocpp21messages/notifyallowedenergytransfer"
	"github.com/aasanchez/ocpp21messages/notifycharginglimit"
	"github.com/aasanchez/ocpp21messages/notifycustomerinformation"
	"github.com/aasanchez/ocpp21messages/notifyderalarm"
	"github.com/aasanchez/ocpp21messages/notifyderstartstop"
	"github.com/aasanchez/ocpp21messages/notifydisplaymessages"
	"github.com/aasanchez/ocpp21messages/notifyevchargingneeds"
	"github.com/aasanchez/ocpp21messages/notifyevchargingschedule"
	"github.com/aasanchez/ocpp21messages/notifyevent"
	"github.com/aasanchez/ocpp21messages/notifymonitoringreport"
	"github.com/aasanchez/ocpp21messages/notifyperiodiceventstream"
	"github.com/aasanchez/ocpp21messages/notifyprioritycharging"
	"github.com/aasanchez/ocpp21messages/notifyreport"
	"github.com/aasanchez/ocpp21messages/notifysettlement"
	"github.com/aasanchez/ocpp21messages/notifywebpaymentstarted"
	"github.com/aasanchez/ocpp21messages/openperiodiceventstream"
	"github.com/aasanchez/ocpp21messages/publishfirmware"
	"github.com/aasanchez/ocpp21messages/publishfirmwarestatusnotification"
	"github.com/aasanchez/ocpp21messages/pulldynamicscheduleupdate"
	"github.com/aasanchez/ocpp21messages/reportchargingprofiles"
	"github.com/aasanchez/ocpp21messages/reportdercontrol"
	"github.com/aasanchez/ocpp21messages/requestbatteryswap"
	"github.com/aasanchez/ocpp21messages/requeststarttransaction"
	"github.com/aasanchez/ocpp21messages/requeststoptransaction"
	"github.com/aasanchez/ocpp21messages/reservationstatusupdate"
	"github.com/aasanchez/ocpp21messages/reservenow"
	"github.com/aasanchez/ocpp21messages/reset"
	"github.com/aasanchez/ocpp21messages/securityeventnotification"
	"github.com/aasanchez/ocpp21messages/sendlocallist"
	"github.com/aasanchez/ocpp21messages/setchargingprofile"
	"github.com/aasanchez/ocpp21messages/setdefaulttariff"
	"github.com/aasanchez/ocpp21messages/setdercontrol"
	"github.com/aasanchez/ocpp21messages/setdisplaymessage"
	"github.com/aasanchez/ocpp21messages/setmonitoringbase"
	"github.com/aasanchez/ocpp21messages/setmonitoringlevel"
	"github.com/aasanchez/ocpp21messages/setnetworkprofile"
	"github.com/aasanchez/ocpp21messages/setvariablemonitoring"
	"github.com/aasanchez/ocpp21messages/setvariables"
	"github.com/aasanchez/ocpp21messages/signcertificate"
	"github.com/aasanchez/ocpp21messages/statusnotification"
	"github.com/aasanchez/ocpp21messages/transactionevent"
	"github.com/aasanchez/ocpp21messages/triggermessage"
	"github.com/aasanchez/ocpp21messages/unlockconnector"
	"github.com/aasanchez/ocpp21messages/unpublishfirmware"
	"github.com/aasanchez/ocpp21messages/updatedynamicschedule"
	"github.com/aasanchez/ocpp21messages/updatefirmware"
	"github.com/aasanchez/ocpp21messages/useprioritycharging"
	"github.com/aasanchez/ocpp21messages/vatnumbervalidation"
	types "github.com/aasanchez/ocpp21types"
	"github.com/evcorehq/ocpp21j/internal/testutil"
)

// validInteger is the value of each integer field.
const validInteger = 1

// AdjustPeriodicEventStreamRequest returns
// adjustperiodiceventstream.RequestFields with every field set: optional fields
// too, and one item in each list.
func AdjustPeriodicEventStreamRequest() adjustperiodiceventstream.RequestFields {
	return adjustperiodiceventstream.RequestFields{
		Id:         testutil.Integer(validInteger),
		Params:     testutil.PeriodicEventStreamParamsType(),
		CustomData: new(testutil.CustomDataType()),
	}
}

// AdjustPeriodicEventStreamResponse returns
// adjustperiodiceventstream.ResponseFields with every field set: optional
// fields too, and one item in each list.
func AdjustPeriodicEventStreamResponse() adjustperiodiceventstream.ResponseFields {
	return adjustperiodiceventstream.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// AFRRSignalRequest returns afrrsignal.RequestFields with every field set:
// optional fields too, and one item in each list.
func AFRRSignalRequest() afrrsignal.RequestFields {
	return afrrsignal.RequestFields{
		Timestamp:  testutil.DateTime(),
		Signal:     testutil.Integer(validInteger),
		CustomData: new(testutil.CustomDataType()),
	}
}

// AFRRSignalResponse returns afrrsignal.ResponseFields with every field set:
// optional fields too, and one item in each list.
func AFRRSignalResponse() afrrsignal.ResponseFields {
	return afrrsignal.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// AuthorizeRequest returns authorize.RequestFields with every field set:
// optional fields too, and one item in each list.
func AuthorizeRequest() authorize.RequestFields {
	return authorize.RequestFields{
		Certificate: new(testutil.String10000()),
		IdToken:     testutil.IdTokenType(),
		Iso15118CertificateHashData: []types.OCSPRequestDataType{
			testutil.OCSPRequestDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// AuthorizeResponse returns authorize.ResponseFields with every field set:
// optional fields too, and one item in each list.
func AuthorizeResponse() authorize.ResponseFields {
	return authorize.ResponseFields{
		CertificateStatus: new(
			types.AuthorizeCertificateStatusEnumTypeAccepted,
		),
		AllowedEnergyTransfer: []types.EnergyTransferModeEnumType{
			types.EnergyTransferModeEnumTypeACsinglephase,
		},
		IdTokenInfo: testutil.IdTokenInfoType(),
		Tariff:      new(testutil.TariffType()),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// BatterySwapRequest returns batteryswap.RequestFields with every field set:
// optional fields too, and one item in each list.
func BatterySwapRequest() batteryswap.RequestFields {
	return batteryswap.RequestFields{
		EventType:   types.BatterySwapEventEnumTypeBatteryIn,
		RequestId:   testutil.Integer(validInteger),
		IdToken:     testutil.IdTokenType(),
		BatteryData: []types.BatteryDataType{testutil.BatteryDataType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// BatterySwapResponse returns batteryswap.ResponseFields with every field set:
// optional fields too, and one item in each list.
func BatterySwapResponse() batteryswap.ResponseFields {
	return batteryswap.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// BootNotificationRequest returns bootnotification.RequestFields with every
// field set: optional fields too, and one item in each list.
func BootNotificationRequest() bootnotification.RequestFields {
	return bootnotification.RequestFields{
		Reason:          types.BootReasonEnumTypeApplicationReset,
		ChargingStation: testutil.ChargingStationType(),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// BootNotificationResponse returns bootnotification.ResponseFields with every
// field set: optional fields too, and one item in each list.
func BootNotificationResponse() bootnotification.ResponseFields {
	return bootnotification.ResponseFields{
		CurrentTime: testutil.DateTime(),
		Interval:    testutil.Integer(validInteger),
		Status:      types.RegistrationStatusEnumTypeAccepted,
		StatusInfo:  new(testutil.StatusInfoType()),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// CancelReservationRequest returns cancelreservation.RequestFields with every
// field set: optional fields too, and one item in each list.
func CancelReservationRequest() cancelreservation.RequestFields {
	return cancelreservation.RequestFields{
		ReservationId: testutil.Integer(validInteger),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// CancelReservationResponse returns cancelreservation.ResponseFields with every
// field set: optional fields too, and one item in each list.
func CancelReservationResponse() cancelreservation.ResponseFields {
	return cancelreservation.ResponseFields{
		Status:     types.CancelReservationStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// CertificateSignedRequest returns certificatesigned.RequestFields with every
// field set: optional fields too, and one item in each list.
func CertificateSignedRequest() certificatesigned.RequestFields {
	return certificatesigned.RequestFields{
		CertificateChain: testutil.String10000(),
		CertificateType: new(
			types.CertificateSigningUseEnumTypeChargingStationCertificate,
		),
		RequestId:  new(testutil.Integer(validInteger)),
		CustomData: new(testutil.CustomDataType()),
	}
}

// CertificateSignedResponse returns certificatesigned.ResponseFields with every
// field set: optional fields too, and one item in each list.
func CertificateSignedResponse() certificatesigned.ResponseFields {
	return certificatesigned.ResponseFields{
		Status:     types.CertificateSignedStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ChangeAvailabilityRequest returns changeavailability.RequestFields with every
// field set: optional fields too, and one item in each list.
func ChangeAvailabilityRequest() changeavailability.RequestFields {
	return changeavailability.RequestFields{
		OperationalStatus: types.OperationalStatusEnumTypeInoperative,
		Evse:              new(testutil.EVSEType()),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// ChangeAvailabilityResponse returns changeavailability.ResponseFields with
// every field set: optional fields too, and one item in each list.
func ChangeAvailabilityResponse() changeavailability.ResponseFields {
	return changeavailability.ResponseFields{
		Status:     types.ChangeAvailabilityStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ChangeTransactionTariffRequest returns changetransactiontariff.RequestFields
// with every field set: optional fields too, and one item in each list.
func ChangeTransactionTariffRequest() changetransactiontariff.RequestFields {
	return changetransactiontariff.RequestFields{
		TransactionId: testutil.Identifier36(),
		Tariff:        testutil.TariffType(),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// ChangeTransactionTariffResponse returns
// changetransactiontariff.ResponseFields with every field set: optional fields
// too, and one item in each list.
func ChangeTransactionTariffResponse() changetransactiontariff.ResponseFields {
	return changetransactiontariff.ResponseFields{
		Status:     types.TariffChangeStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearCacheRequest returns clearcache.RequestFields with every field set:
// optional fields too, and one item in each list.
func ClearCacheRequest() clearcache.RequestFields {
	return clearcache.RequestFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearCacheResponse returns clearcache.ResponseFields with every field set:
// optional fields too, and one item in each list.
func ClearCacheResponse() clearcache.ResponseFields {
	return clearcache.ResponseFields{
		Status:     types.ClearCacheStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearChargingProfileRequest returns clearchargingprofile.RequestFields with
// every field set: optional fields too, and one item in each list.
func ClearChargingProfileRequest() clearchargingprofile.RequestFields {
	return clearchargingprofile.RequestFields{
		ChargingProfileId:       new(testutil.Integer(validInteger)),
		ChargingProfileCriteria: new(testutil.ClearChargingProfileType()),
		CustomData:              new(testutil.CustomDataType()),
	}
}

// ClearChargingProfileResponse returns clearchargingprofile.ResponseFields with
// every field set: optional fields too, and one item in each list.
func ClearChargingProfileResponse() clearchargingprofile.ResponseFields {
	return clearchargingprofile.ResponseFields{
		Status:     types.ClearChargingProfileStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearDERControlRequest returns cleardercontrol.RequestFields with every field
// set: optional fields too, and one item in each list.
func ClearDERControlRequest() cleardercontrol.RequestFields {
	return cleardercontrol.RequestFields{
		IsDefault:   true,
		ControlType: new(types.DERControlEnumTypeEnterService),
		ControlId:   new(testutil.Identifier36()),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// ClearDERControlResponse returns cleardercontrol.ResponseFields with every
// field set: optional fields too, and one item in each list.
func ClearDERControlResponse() cleardercontrol.ResponseFields {
	return cleardercontrol.ResponseFields{
		Status:     types.DERControlStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearDisplayMessageRequest returns cleardisplaymessage.RequestFields with
// every field set: optional fields too, and one item in each list.
func ClearDisplayMessageRequest() cleardisplaymessage.RequestFields {
	return cleardisplaymessage.RequestFields{
		Id:         testutil.Integer(validInteger),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearDisplayMessageResponse returns cleardisplaymessage.ResponseFields with
// every field set: optional fields too, and one item in each list.
func ClearDisplayMessageResponse() cleardisplaymessage.ResponseFields {
	return cleardisplaymessage.ResponseFields{
		Status:     types.ClearMessageStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearedChargingLimitRequest returns clearedcharginglimit.RequestFields with
// every field set: optional fields too, and one item in each list.
func ClearedChargingLimitRequest() clearedcharginglimit.RequestFields {
	return clearedcharginglimit.RequestFields{
		ChargingLimitSource: testutil.String20(),
		EvseId:              new(testutil.Integer(validInteger)),
		CustomData:          new(testutil.CustomDataType()),
	}
}

// ClearedChargingLimitResponse returns clearedcharginglimit.ResponseFields with
// every field set: optional fields too, and one item in each list.
func ClearedChargingLimitResponse() clearedcharginglimit.ResponseFields {
	return clearedcharginglimit.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearTariffsRequest returns cleartariffs.RequestFields with every field set:
// optional fields too, and one item in each list.
func ClearTariffsRequest() cleartariffs.RequestFields {
	return cleartariffs.RequestFields{
		TariffIds:  []types.String60{testutil.String60()},
		EvseId:     new(testutil.Integer(validInteger)),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearTariffsResponse returns cleartariffs.ResponseFields with every field
// set: optional fields too, and one item in each list.
func ClearTariffsResponse() cleartariffs.ResponseFields {
	return cleartariffs.ResponseFields{
		ClearTariffsResult: []types.ClearTariffsResultType{
			testutil.ClearTariffsResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearVariableMonitoringRequest returns clearvariablemonitoring.RequestFields
// with every field set: optional fields too, and one item in each list.
func ClearVariableMonitoringRequest() clearvariablemonitoring.RequestFields {
	return clearvariablemonitoring.RequestFields{
		Id:         []types.Integer{testutil.Integer(validInteger)},
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClearVariableMonitoringResponse returns
// clearvariablemonitoring.ResponseFields with every field set: optional fields
// too, and one item in each list.
func ClearVariableMonitoringResponse() clearvariablemonitoring.ResponseFields {
	return clearvariablemonitoring.ResponseFields{
		ClearMonitoringResult: []types.ClearMonitoringResultType{
			testutil.ClearMonitoringResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClosePeriodicEventStreamRequest returns
// closeperiodiceventstream.RequestFields with every field set: optional fields
// too, and one item in each list.
func ClosePeriodicEventStreamRequest() closeperiodiceventstream.RequestFields {
	return closeperiodiceventstream.RequestFields{
		Id:         testutil.Integer(validInteger),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ClosePeriodicEventStreamResponse returns
// closeperiodiceventstream.ResponseFields with every field set: optional fields
// too, and one item in each list.
func ClosePeriodicEventStreamResponse() closeperiodiceventstream.ResponseFields {
	return closeperiodiceventstream.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// CostUpdatedRequest returns costupdated.RequestFields with every field set:
// optional fields too, and one item in each list.
func CostUpdatedRequest() costupdated.RequestFields {
	return costupdated.RequestFields{
		TotalCost:     testutil.Decimal(),
		TransactionId: testutil.Identifier36(),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// CostUpdatedResponse returns costupdated.ResponseFields with every field set:
// optional fields too, and one item in each list.
func CostUpdatedResponse() costupdated.ResponseFields {
	return costupdated.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// CustomerInformationRequest returns customerinformation.RequestFields with
// every field set: optional fields too, and one item in each list.
func CustomerInformationRequest() customerinformation.RequestFields {
	return customerinformation.RequestFields{
		RequestId:           testutil.Integer(validInteger),
		Report:              true,
		Clear:               true,
		CustomerIdentifier:  new(testutil.String64()),
		IdToken:             new(testutil.IdTokenType()),
		CustomerCertificate: new(testutil.CertificateHashDataType()),
		CustomData:          new(testutil.CustomDataType()),
	}
}

// CustomerInformationResponse returns customerinformation.ResponseFields with
// every field set: optional fields too, and one item in each list.
func CustomerInformationResponse() customerinformation.ResponseFields {
	return customerinformation.ResponseFields{
		Status:     types.CustomerInformationStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// DataTransferRequest returns datatransfer.RequestFields with every field set:
// optional fields too, and one item in each list.
func DataTransferRequest() datatransfer.RequestFields {
	return datatransfer.RequestFields{
		MessageId:  new(testutil.String50()),
		Data:       json.RawMessage(`{"key":"value"}`),
		VendorId:   testutil.String255(),
		CustomData: new(testutil.CustomDataType()),
	}
}

// DataTransferResponse returns datatransfer.ResponseFields with every field
// set: optional fields too, and one item in each list.
func DataTransferResponse() datatransfer.ResponseFields {
	return datatransfer.ResponseFields{
		Status:     types.DataTransferStatusEnumTypeAccepted,
		Data:       json.RawMessage(`{"key":"value"}`),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// DeleteCertificateRequest returns deletecertificate.RequestFields with every
// field set: optional fields too, and one item in each list.
func DeleteCertificateRequest() deletecertificate.RequestFields {
	return deletecertificate.RequestFields{
		CertificateHashData: testutil.CertificateHashDataType(),
		CustomData:          new(testutil.CustomDataType()),
	}
}

// DeleteCertificateResponse returns deletecertificate.ResponseFields with every
// field set: optional fields too, and one item in each list.
func DeleteCertificateResponse() deletecertificate.ResponseFields {
	return deletecertificate.ResponseFields{
		Status:     types.DeleteCertificateStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// FirmwareStatusNotificationRequest returns
// firmwarestatusnotification.RequestFields with every field set: optional
// fields too, and one item in each list.
func FirmwareStatusNotificationRequest() firmwarestatusnotification.RequestFields {
	return firmwarestatusnotification.RequestFields{
		Status:     types.FirmwareStatusEnumTypeDownloaded,
		RequestId:  new(testutil.Integer(validInteger)),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// FirmwareStatusNotificationResponse returns
// firmwarestatusnotification.ResponseFields with every field set: optional
// fields too, and one item in each list.
func FirmwareStatusNotificationResponse() firmwarestatusnotification.ResponseFields {
	return firmwarestatusnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// Get15118EVCertificateRequest returns get15118evcertificate.RequestFields with
// every field set: optional fields too, and one item in each list.
func Get15118EVCertificateRequest() get15118evcertificate.RequestFields {
	return get15118evcertificate.RequestFields{
		Iso15118SchemaVersion:            testutil.String50(),
		Action:                           types.CertificateActionEnumTypeInstall,
		ExiRequest:                       testutil.String11000(),
		MaximumContractCertificateChains: new(testutil.Integer(validInteger)),
		PrioritizedEMAIDs: []types.IdentifierString255{
			testutil.Identifier255(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// Get15118EVCertificateResponse returns get15118evcertificate.ResponseFields
// with every field set: optional fields too, and one item in each list.
func Get15118EVCertificateResponse() get15118evcertificate.ResponseFields {
	return get15118evcertificate.ResponseFields{
		Status:             types.Iso15118EVCertificateStatusEnumTypeAccepted,
		ExiResponse:        testutil.String17000(),
		RemainingContracts: new(testutil.Integer(validInteger)),
		StatusInfo:         new(testutil.StatusInfoType()),
		CustomData:         new(testutil.CustomDataType()),
	}
}

// GetBaseReportRequest returns getbasereport.RequestFields with every field
// set: optional fields too, and one item in each list.
func GetBaseReportRequest() getbasereport.RequestFields {
	return getbasereport.RequestFields{
		RequestId:  testutil.Integer(validInteger),
		ReportBase: types.ReportBaseEnumTypeConfigurationInventory,
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetBaseReportResponse returns getbasereport.ResponseFields with every field
// set: optional fields too, and one item in each list.
func GetBaseReportResponse() getbasereport.ResponseFields {
	return getbasereport.ResponseFields{
		Status:     types.GenericDeviceModelStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetCertificateChainStatusRequest returns
// getcertificatechainstatus.RequestFields with every field set: optional fields
// too, and one item in each list.
func GetCertificateChainStatusRequest() getcertificatechainstatus.RequestFields {
	return getcertificatechainstatus.RequestFields{
		CertificateStatusRequests: []types.CertificateStatusRequestInfoType{
			testutil.CertificateStatusRequestInfoType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetCertificateChainStatusResponse returns
// getcertificatechainstatus.ResponseFields with every field set: optional
// fields too, and one item in each list.
func GetCertificateChainStatusResponse() getcertificatechainstatus.ResponseFields {
	return getcertificatechainstatus.ResponseFields{
		CertificateStatus: []types.CertificateStatusType{
			testutil.CertificateStatusType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetCertificateStatusRequest returns getcertificatestatus.RequestFields with
// every field set: optional fields too, and one item in each list.
func GetCertificateStatusRequest() getcertificatestatus.RequestFields {
	return getcertificatestatus.RequestFields{
		OcspRequestData: testutil.OCSPRequestDataType(),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// GetCertificateStatusResponse returns getcertificatestatus.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetCertificateStatusResponse() getcertificatestatus.ResponseFields {
	return getcertificatestatus.ResponseFields{
		Status:     types.GetCertificateStatusEnumTypeAccepted,
		OcspResult: new(testutil.String18000()),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetChargingProfilesRequest returns getchargingprofiles.RequestFields with
// every field set: optional fields too, and one item in each list.
func GetChargingProfilesRequest() getchargingprofiles.RequestFields {
	return getchargingprofiles.RequestFields{
		RequestId:       testutil.Integer(validInteger),
		EvseId:          new(testutil.Integer(validInteger)),
		ChargingProfile: testutil.ChargingProfileCriterionType(),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// GetChargingProfilesResponse returns getchargingprofiles.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetChargingProfilesResponse() getchargingprofiles.ResponseFields {
	return getchargingprofiles.ResponseFields{
		Status:     types.GetChargingProfileStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetCompositeScheduleRequest returns getcompositeschedule.RequestFields with
// every field set: optional fields too, and one item in each list.
func GetCompositeScheduleRequest() getcompositeschedule.RequestFields {
	return getcompositeschedule.RequestFields{
		Duration:         testutil.Integer(validInteger),
		ChargingRateUnit: new(types.ChargingRateUnitEnumTypeW),
		EvseId:           testutil.Integer(validInteger),
		CustomData:       new(testutil.CustomDataType()),
	}
}

// GetCompositeScheduleResponse returns getcompositeschedule.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetCompositeScheduleResponse() getcompositeschedule.ResponseFields {
	return getcompositeschedule.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		Schedule:   new(testutil.CompositeScheduleType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetDERControlRequest returns getdercontrol.RequestFields with every field
// set: optional fields too, and one item in each list.
func GetDERControlRequest() getdercontrol.RequestFields {
	return getdercontrol.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		IsDefault:   new(true),
		ControlType: new(types.DERControlEnumTypeEnterService),
		ControlId:   new(testutil.Identifier36()),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// GetDERControlResponse returns getdercontrol.ResponseFields with every field
// set: optional fields too, and one item in each list.
func GetDERControlResponse() getdercontrol.ResponseFields {
	return getdercontrol.ResponseFields{
		Status:     types.DERControlStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetDisplayMessagesRequest returns getdisplaymessages.RequestFields with every
// field set: optional fields too, and one item in each list.
func GetDisplayMessagesRequest() getdisplaymessages.RequestFields {
	return getdisplaymessages.RequestFields{
		Id:         []types.Integer{testutil.Integer(validInteger)},
		RequestId:  testutil.Integer(validInteger),
		Priority:   new(types.MessagePriorityEnumTypeAlwaysFront),
		State:      new(types.MessageStateEnumTypeCharging),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetDisplayMessagesResponse returns getdisplaymessages.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetDisplayMessagesResponse() getdisplaymessages.ResponseFields {
	return getdisplaymessages.ResponseFields{
		Status:     types.GetDisplayMessagesStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetInstalledCertificateIDsRequest returns
// getinstalledcertificateids.RequestFields with every field set: optional
// fields too, and one item in each list.
func GetInstalledCertificateIDsRequest() getinstalledcertificateids.RequestFields {
	return getinstalledcertificateids.RequestFields{
		CertificateType: []types.GetCertificateIdUseEnumType{
			types.GetCertificateIdUseEnumTypeV2GRootCertificate,
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetInstalledCertificateIDsResponse returns
// getinstalledcertificateids.ResponseFields with every field set: optional
// fields too, and one item in each list.
func GetInstalledCertificateIDsResponse() getinstalledcertificateids.ResponseFields {
	return getinstalledcertificateids.ResponseFields{
		Status: types.GetInstalledCertificateStatusEnumTypeAccepted,
		CertificateHashDataChain: []types.CertificateHashDataChainType{
			testutil.CertificateHashDataChainType(),
		},
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetLocalListVersionRequest returns getlocallistversion.RequestFields with
// every field set: optional fields too, and one item in each list.
func GetLocalListVersionRequest() getlocallistversion.RequestFields {
	return getlocallistversion.RequestFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetLocalListVersionResponse returns getlocallistversion.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetLocalListVersionResponse() getlocallistversion.ResponseFields {
	return getlocallistversion.ResponseFields{
		VersionNumber: testutil.Integer(validInteger),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// GetLogRequest returns getlog.RequestFields with every field set: optional
// fields too, and one item in each list.
func GetLogRequest() getlog.RequestFields {
	return getlog.RequestFields{
		LogType:       types.LogEnumTypeDiagnosticsLog,
		RequestId:     testutil.Integer(validInteger),
		Retries:       new(testutil.Integer(validInteger)),
		RetryInterval: new(testutil.Integer(validInteger)),
		Log:           testutil.LogParametersType(),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// GetLogResponse returns getlog.ResponseFields with every field set: optional
// fields too, and one item in each list.
func GetLogResponse() getlog.ResponseFields {
	return getlog.ResponseFields{
		Status:     types.LogStatusEnumTypeAccepted,
		Filename:   new(testutil.String255()),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetMonitoringReportRequest returns getmonitoringreport.RequestFields with
// every field set: optional fields too, and one item in each list.
func GetMonitoringReportRequest() getmonitoringreport.RequestFields {
	return getmonitoringreport.RequestFields{
		RequestId: testutil.Integer(validInteger),
		MonitoringCriteria: []types.MonitoringCriterionEnumType{
			types.MonitoringCriterionEnumTypeThresholdMonitoring,
		},
		ComponentVariable: []types.ComponentVariableType{
			testutil.ComponentVariableType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetMonitoringReportResponse returns getmonitoringreport.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetMonitoringReportResponse() getmonitoringreport.ResponseFields {
	return getmonitoringreport.ResponseFields{
		Status:     types.GenericDeviceModelStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetPeriodicEventStreamRequest returns getperiodiceventstream.RequestFields
// with every field set: optional fields too, and one item in each list.
func GetPeriodicEventStreamRequest() getperiodiceventstream.RequestFields {
	return getperiodiceventstream.RequestFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetPeriodicEventStreamResponse returns getperiodiceventstream.ResponseFields
// with every field set: optional fields too, and one item in each list.
func GetPeriodicEventStreamResponse() getperiodiceventstream.ResponseFields {
	return getperiodiceventstream.ResponseFields{
		ConstantStreamData: []types.ConstantStreamDataType{
			testutil.ConstantStreamDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetReportRequest returns getreport.RequestFields with every field set:
// optional fields too, and one item in each list.
func GetReportRequest() getreport.RequestFields {
	return getreport.RequestFields{
		RequestId: testutil.Integer(validInteger),
		ComponentCriteria: []types.ComponentCriterionEnumType{
			types.ComponentCriterionEnumTypeActive,
		},
		ComponentVariable: []types.ComponentVariableType{
			testutil.ComponentVariableType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetReportResponse returns getreport.ResponseFields with every field set:
// optional fields too, and one item in each list.
func GetReportResponse() getreport.ResponseFields {
	return getreport.ResponseFields{
		Status:     types.GenericDeviceModelStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetTariffsRequest returns gettariffs.RequestFields with every field set:
// optional fields too, and one item in each list.
func GetTariffsRequest() gettariffs.RequestFields {
	return gettariffs.RequestFields{
		EvseId:     testutil.Integer(validInteger),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetTariffsResponse returns gettariffs.ResponseFields with every field set:
// optional fields too, and one item in each list.
func GetTariffsResponse() gettariffs.ResponseFields {
	return gettariffs.ResponseFields{
		Status: types.TariffGetStatusEnumTypeAccepted,
		TariffAssignments: []types.TariffAssignmentType{
			testutil.TariffAssignmentType(),
		},
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetTransactionStatusRequest returns gettransactionstatus.RequestFields with
// every field set: optional fields too, and one item in each list.
func GetTransactionStatusRequest() gettransactionstatus.RequestFields {
	return gettransactionstatus.RequestFields{
		TransactionId: new(testutil.Identifier36()),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// GetTransactionStatusResponse returns gettransactionstatus.ResponseFields with
// every field set: optional fields too, and one item in each list.
func GetTransactionStatusResponse() gettransactionstatus.ResponseFields {
	return gettransactionstatus.ResponseFields{
		OngoingIndicator: new(true),
		MessagesInQueue:  true,
		CustomData:       new(testutil.CustomDataType()),
	}
}

// GetVariablesRequest returns getvariables.RequestFields with every field set:
// optional fields too, and one item in each list.
func GetVariablesRequest() getvariables.RequestFields {
	return getvariables.RequestFields{
		GetVariableData: []types.GetVariableDataType{
			testutil.GetVariableDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// GetVariablesResponse returns getvariables.ResponseFields with every field
// set: optional fields too, and one item in each list.
func GetVariablesResponse() getvariables.ResponseFields {
	return getvariables.ResponseFields{
		GetVariableResult: []types.GetVariableResultType{
			testutil.GetVariableResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// HeartbeatRequest returns heartbeat.RequestFields with every field set:
// optional fields too, and one item in each list.
func HeartbeatRequest() heartbeat.RequestFields {
	return heartbeat.RequestFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// HeartbeatResponse returns heartbeat.ResponseFields with every field set:
// optional fields too, and one item in each list.
func HeartbeatResponse() heartbeat.ResponseFields {
	return heartbeat.ResponseFields{
		CurrentTime: testutil.DateTime(),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// InstallCertificateRequest returns installcertificate.RequestFields with every
// field set: optional fields too, and one item in each list.
func InstallCertificateRequest() installcertificate.RequestFields {
	return installcertificate.RequestFields{
		CertificateType: types.InstallCertificateUseEnumTypeV2GRootCertificate,
		Certificate:     testutil.String10000(),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// InstallCertificateResponse returns installcertificate.ResponseFields with
// every field set: optional fields too, and one item in each list.
func InstallCertificateResponse() installcertificate.ResponseFields {
	return installcertificate.ResponseFields{
		Status:     types.InstallCertificateStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// LogStatusNotificationRequest returns logstatusnotification.RequestFields with
// every field set: optional fields too, and one item in each list.
func LogStatusNotificationRequest() logstatusnotification.RequestFields {
	return logstatusnotification.RequestFields{
		Status:     types.UploadLogStatusEnumTypeBadMessage,
		RequestId:  new(testutil.Integer(validInteger)),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// LogStatusNotificationResponse returns logstatusnotification.ResponseFields
// with every field set: optional fields too, and one item in each list.
func LogStatusNotificationResponse() logstatusnotification.ResponseFields {
	return logstatusnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// MeterValuesRequest returns metervalues.RequestFields with every field set:
// optional fields too, and one item in each list.
func MeterValuesRequest() metervalues.RequestFields {
	return metervalues.RequestFields{
		EvseId:     testutil.Integer(validInteger),
		MeterValue: []types.MeterValueType{testutil.MeterValueType()},
		CustomData: new(testutil.CustomDataType()),
	}
}

// MeterValuesResponse returns metervalues.ResponseFields with every field set:
// optional fields too, and one item in each list.
func MeterValuesResponse() metervalues.ResponseFields {
	return metervalues.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyAllowedEnergyTransferRequest returns
// notifyallowedenergytransfer.RequestFields with every field set: optional
// fields too, and one item in each list.
func NotifyAllowedEnergyTransferRequest() notifyallowedenergytransfer.RequestFields {
	return notifyallowedenergytransfer.RequestFields{
		TransactionId: testutil.Identifier36(),
		AllowedEnergyTransfer: []types.EnergyTransferModeEnumType{
			types.EnergyTransferModeEnumTypeACsinglephase,
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyAllowedEnergyTransferResponse returns
// notifyallowedenergytransfer.ResponseFields with every field set: optional
// fields too, and one item in each list.
func NotifyAllowedEnergyTransferResponse() notifyallowedenergytransfer.ResponseFields {
	return notifyallowedenergytransfer.ResponseFields{
		Status:     types.NotifyAllowedEnergyTransferStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyChargingLimitRequest returns notifycharginglimit.RequestFields with
// every field set: optional fields too, and one item in each list.
func NotifyChargingLimitRequest() notifycharginglimit.RequestFields {
	return notifycharginglimit.RequestFields{
		EvseId:        new(testutil.Integer(validInteger)),
		ChargingLimit: testutil.ChargingLimitType(),
		ChargingSchedule: []types.ChargingScheduleType{
			testutil.ChargingScheduleType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyChargingLimitResponse returns notifycharginglimit.ResponseFields with
// every field set: optional fields too, and one item in each list.
func NotifyChargingLimitResponse() notifycharginglimit.ResponseFields {
	return notifycharginglimit.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyCustomerInformationRequest returns
// notifycustomerinformation.RequestFields with every field set: optional fields
// too, and one item in each list.
func NotifyCustomerInformationRequest() notifycustomerinformation.RequestFields {
	return notifycustomerinformation.RequestFields{
		Data:        testutil.String512(),
		Tbc:         new(true),
		SeqNo:       testutil.Integer(validInteger),
		GeneratedAt: testutil.DateTime(),
		RequestId:   testutil.Integer(validInteger),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// NotifyCustomerInformationResponse returns
// notifycustomerinformation.ResponseFields with every field set: optional
// fields too, and one item in each list.
func NotifyCustomerInformationResponse() notifycustomerinformation.ResponseFields {
	return notifycustomerinformation.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyDERAlarmRequest returns notifyderalarm.RequestFields with every field
// set: optional fields too, and one item in each list.
func NotifyDERAlarmRequest() notifyderalarm.RequestFields {
	return notifyderalarm.RequestFields{
		ControlType:    types.DERControlEnumTypeEnterService,
		GridEventFault: new(types.GridEventFaultEnumTypeCurrentImbalance),
		AlarmEnded:     new(true),
		Timestamp:      testutil.DateTime(),
		ExtraInfo:      new(testutil.String200()),
		CustomData:     new(testutil.CustomDataType()),
	}
}

// NotifyDERAlarmResponse returns notifyderalarm.ResponseFields with every field
// set: optional fields too, and one item in each list.
func NotifyDERAlarmResponse() notifyderalarm.ResponseFields {
	return notifyderalarm.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyDERStartStopRequest returns notifyderstartstop.RequestFields with every
// field set: optional fields too, and one item in each list.
func NotifyDERStartStopRequest() notifyderstartstop.RequestFields {
	return notifyderstartstop.RequestFields{
		ControlId:     testutil.Identifier36(),
		Started:       true,
		Timestamp:     testutil.DateTime(),
		SupersededIds: []types.IdentifierString36{testutil.Identifier36()},
		CustomData:    new(testutil.CustomDataType()),
	}
}

// NotifyDERStartStopResponse returns notifyderstartstop.ResponseFields with
// every field set: optional fields too, and one item in each list.
func NotifyDERStartStopResponse() notifyderstartstop.ResponseFields {
	return notifyderstartstop.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyDisplayMessagesRequest returns notifydisplaymessages.RequestFields with
// every field set: optional fields too, and one item in each list.
func NotifyDisplayMessagesRequest() notifydisplaymessages.RequestFields {
	return notifydisplaymessages.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		Tbc:         new(true),
		MessageInfo: []types.MessageInfoType{testutil.MessageInfoType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// NotifyDisplayMessagesResponse returns notifydisplaymessages.ResponseFields
// with every field set: optional fields too, and one item in each list.
func NotifyDisplayMessagesResponse() notifydisplaymessages.ResponseFields {
	return notifydisplaymessages.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyEVChargingNeedsRequest returns notifyevchargingneeds.RequestFields with
// every field set: optional fields too, and one item in each list.
func NotifyEVChargingNeedsRequest() notifyevchargingneeds.RequestFields {
	return notifyevchargingneeds.RequestFields{
		EvseId:            testutil.Integer(validInteger),
		MaxScheduleTuples: new(testutil.Integer(validInteger)),
		Timestamp:         new(testutil.DateTime()),
		ChargingNeeds:     testutil.ChargingNeedsType(),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// NotifyEVChargingNeedsResponse returns notifyevchargingneeds.ResponseFields
// with every field set: optional fields too, and one item in each list.
func NotifyEVChargingNeedsResponse() notifyevchargingneeds.ResponseFields {
	return notifyevchargingneeds.ResponseFields{
		Status:     types.NotifyEVChargingNeedsStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyEVChargingScheduleRequest returns
// notifyevchargingschedule.RequestFields with every field set: optional fields
// too, and one item in each list.
func NotifyEVChargingScheduleRequest() notifyevchargingschedule.RequestFields {
	return notifyevchargingschedule.RequestFields{
		TimeBase:                   testutil.DateTime(),
		EvseId:                     testutil.Integer(validInteger),
		SelectedChargingScheduleId: new(testutil.Integer(validInteger)),
		PowerToleranceAcceptance:   new(true),
		ChargingSchedule:           testutil.ChargingScheduleType(),
		CustomData:                 new(testutil.CustomDataType()),
	}
}

// NotifyEVChargingScheduleResponse returns
// notifyevchargingschedule.ResponseFields with every field set: optional fields
// too, and one item in each list.
func NotifyEVChargingScheduleResponse() notifyevchargingschedule.ResponseFields {
	return notifyevchargingschedule.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyEventRequest returns notifyevent.RequestFields with every field set:
// optional fields too, and one item in each list.
func NotifyEventRequest() notifyevent.RequestFields {
	return notifyevent.RequestFields{
		GeneratedAt: testutil.DateTime(),
		Tbc:         new(true),
		SeqNo:       testutil.Integer(validInteger),
		EventData:   []types.EventDataType{testutil.EventDataType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// NotifyEventResponse returns notifyevent.ResponseFields with every field set:
// optional fields too, and one item in each list.
func NotifyEventResponse() notifyevent.ResponseFields {
	return notifyevent.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyMonitoringReportRequest returns notifymonitoringreport.RequestFields
// with every field set: optional fields too, and one item in each list.
func NotifyMonitoringReportRequest() notifymonitoringreport.RequestFields {
	return notifymonitoringreport.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		Tbc:         new(true),
		SeqNo:       testutil.Integer(validInteger),
		GeneratedAt: testutil.DateTime(),
		Monitor:     []types.MonitoringDataType{testutil.MonitoringDataType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// NotifyMonitoringReportResponse returns notifymonitoringreport.ResponseFields
// with every field set: optional fields too, and one item in each list.
func NotifyMonitoringReportResponse() notifymonitoringreport.ResponseFields {
	return notifymonitoringreport.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyPeriodicEventStreamRequest returns
// notifyperiodiceventstream.RequestFields with every field set: optional fields
// too, and one item in each list.
func NotifyPeriodicEventStreamRequest() notifyperiodiceventstream.RequestFields {
	return notifyperiodiceventstream.RequestFields{
		Id:       testutil.Integer(validInteger),
		Pending:  testutil.Integer(validInteger),
		Basetime: testutil.DateTime(),
		Data: []types.StreamDataElementType{
			testutil.StreamDataElementType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyPriorityChargingRequest returns notifyprioritycharging.RequestFields
// with every field set: optional fields too, and one item in each list.
func NotifyPriorityChargingRequest() notifyprioritycharging.RequestFields {
	return notifyprioritycharging.RequestFields{
		TransactionId: testutil.Identifier36(),
		Activated:     true,
		CustomData:    new(testutil.CustomDataType()),
	}
}

// NotifyPriorityChargingResponse returns notifyprioritycharging.ResponseFields
// with every field set: optional fields too, and one item in each list.
func NotifyPriorityChargingResponse() notifyprioritycharging.ResponseFields {
	return notifyprioritycharging.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyReportRequest returns notifyreport.RequestFields with every field set:
// optional fields too, and one item in each list.
func NotifyReportRequest() notifyreport.RequestFields {
	return notifyreport.RequestFields{
		RequestId:   testutil.Integer(validInteger),
		GeneratedAt: testutil.DateTime(),
		Tbc:         new(true),
		SeqNo:       testutil.Integer(validInteger),
		ReportData:  []types.ReportDataType{testutil.ReportDataType()},
		CustomData:  new(testutil.CustomDataType()),
	}
}

// NotifyReportResponse returns notifyreport.ResponseFields with every field
// set: optional fields too, and one item in each list.
func NotifyReportResponse() notifyreport.ResponseFields {
	return notifyreport.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifySettlementRequest returns notifysettlement.RequestFields with every
// field set: optional fields too, and one item in each list.
func NotifySettlementRequest() notifysettlement.RequestFields {
	return notifysettlement.RequestFields{
		TransactionId:    new(testutil.Identifier36()),
		PspRef:           testutil.Identifier255(),
		Status:           types.PaymentStatusEnumTypeSettled,
		StatusInfo:       new(testutil.String500()),
		SettlementAmount: testutil.Decimal(),
		SettlementTime:   testutil.DateTime(),
		ReceiptId:        new(testutil.String50()),
		ReceiptUrl:       new(testutil.String2000()),
		VatNumber:        new(testutil.String20()),
		VatCompany:       new(testutil.AddressType()),
		CustomData:       new(testutil.CustomDataType()),
	}
}

// NotifySettlementResponse returns notifysettlement.ResponseFields with every
// field set: optional fields too, and one item in each list.
func NotifySettlementResponse() notifysettlement.ResponseFields {
	return notifysettlement.ResponseFields{
		ReceiptUrl: new(testutil.String2000()),
		ReceiptId:  new(testutil.String50()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyWebPaymentStartedRequest returns notifywebpaymentstarted.RequestFields
// with every field set: optional fields too, and one item in each list.
func NotifyWebPaymentStartedRequest() notifywebpaymentstarted.RequestFields {
	return notifywebpaymentstarted.RequestFields{
		EvseId:     testutil.Integer(validInteger),
		Timeout:    testutil.Integer(validInteger),
		CustomData: new(testutil.CustomDataType()),
	}
}

// NotifyWebPaymentStartedResponse returns
// notifywebpaymentstarted.ResponseFields with every field set: optional fields
// too, and one item in each list.
func NotifyWebPaymentStartedResponse() notifywebpaymentstarted.ResponseFields {
	return notifywebpaymentstarted.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// OpenPeriodicEventStreamRequest returns openperiodiceventstream.RequestFields
// with every field set: optional fields too, and one item in each list.
func OpenPeriodicEventStreamRequest() openperiodiceventstream.RequestFields {
	return openperiodiceventstream.RequestFields{
		ConstantStreamData: testutil.ConstantStreamDataType(),
		CustomData:         new(testutil.CustomDataType()),
	}
}

// OpenPeriodicEventStreamResponse returns
// openperiodiceventstream.ResponseFields with every field set: optional fields
// too, and one item in each list.
func OpenPeriodicEventStreamResponse() openperiodiceventstream.ResponseFields {
	return openperiodiceventstream.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// PublishFirmwareRequest returns publishfirmware.RequestFields with every field
// set: optional fields too, and one item in each list.
func PublishFirmwareRequest() publishfirmware.RequestFields {
	return publishfirmware.RequestFields{
		Location:      testutil.String2000(),
		Retries:       new(testutil.Integer(validInteger)),
		Checksum:      testutil.Identifier32(),
		RequestId:     testutil.Integer(validInteger),
		RetryInterval: new(testutil.Integer(validInteger)),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// PublishFirmwareResponse returns publishfirmware.ResponseFields with every
// field set: optional fields too, and one item in each list.
func PublishFirmwareResponse() publishfirmware.ResponseFields {
	return publishfirmware.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// PublishFirmwareStatusNotificationRequest returns
// publishfirmwarestatusnotification.RequestFields with every field set:
// optional fields too, and one item in each list.
func PublishFirmwareStatusNotificationRequest() publishfirmwarestatusnotification.RequestFields {
	return publishfirmwarestatusnotification.RequestFields{
		Status:     types.PublishFirmwareStatusEnumTypeIdle,
		Location:   []types.String2000{testutil.String2000()},
		RequestId:  new(testutil.Integer(validInteger)),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// PublishFirmwareStatusNotificationResponse returns
// publishfirmwarestatusnotification.ResponseFields with every field set:
// optional fields too, and one item in each list.
func PublishFirmwareStatusNotificationResponse() publishfirmwarestatusnotification.ResponseFields {
	return publishfirmwarestatusnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// PullDynamicScheduleUpdateRequest returns
// pulldynamicscheduleupdate.RequestFields with every field set: optional fields
// too, and one item in each list.
func PullDynamicScheduleUpdateRequest() pulldynamicscheduleupdate.RequestFields {
	return pulldynamicscheduleupdate.RequestFields{
		ChargingProfileId: testutil.Integer(validInteger),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// PullDynamicScheduleUpdateResponse returns
// pulldynamicscheduleupdate.ResponseFields with every field set: optional
// fields too, and one item in each list.
func PullDynamicScheduleUpdateResponse() pulldynamicscheduleupdate.ResponseFields {
	return pulldynamicscheduleupdate.ResponseFields{
		Status:         types.ChargingProfileStatusEnumTypeAccepted,
		ScheduleUpdate: new(testutil.ChargingScheduleUpdateType()),
		StatusInfo:     new(testutil.StatusInfoType()),
		CustomData:     new(testutil.CustomDataType()),
	}
}

// ReportChargingProfilesRequest returns reportchargingprofiles.RequestFields
// with every field set: optional fields too, and one item in each list.
func ReportChargingProfilesRequest() reportchargingprofiles.RequestFields {
	return reportchargingprofiles.RequestFields{
		RequestId:           testutil.Integer(validInteger),
		ChargingLimitSource: testutil.String20(),
		Tbc:                 new(true),
		EvseId:              testutil.Integer(validInteger),
		ChargingProfile: []types.ChargingProfileType{
			testutil.ChargingProfileType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// ReportChargingProfilesResponse returns reportchargingprofiles.ResponseFields
// with every field set: optional fields too, and one item in each list.
func ReportChargingProfilesResponse() reportchargingprofiles.ResponseFields {
	return reportchargingprofiles.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// ReportDERControlRequest returns reportdercontrol.RequestFields with every
// field set: optional fields too, and one item in each list.
func ReportDERControlRequest() reportdercontrol.RequestFields {
	return reportdercontrol.RequestFields{
		RequestId:     testutil.Integer(validInteger),
		Tbc:           new(true),
		FixedPFAbsorb: []types.FixedPFGetType{testutil.FixedPFGetType()},
		FixedPFInject: []types.FixedPFGetType{testutil.FixedPFGetType()},
		FixedVar:      []types.FixedVarGetType{testutil.FixedVarGetType()},
		LimitMaxDischarge: []types.LimitMaxDischargeGetType{
			testutil.LimitMaxDischargeGetType(),
		},
		FreqDroop: []types.FreqDroopGetType{
			testutil.FreqDroopGetType(),
		},
		EnterService: []types.EnterServiceGetType{
			testutil.EnterServiceGetType(),
		},
		Gradient:   []types.GradientGetType{testutil.GradientGetType()},
		Curve:      []types.DERCurveGetType{testutil.DERCurveGetType()},
		CustomData: new(testutil.CustomDataType()),
	}
}

// ReportDERControlResponse returns reportdercontrol.ResponseFields with every
// field set: optional fields too, and one item in each list.
func ReportDERControlResponse() reportdercontrol.ResponseFields {
	return reportdercontrol.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// RequestBatterySwapRequest returns requestbatteryswap.RequestFields with every
// field set: optional fields too, and one item in each list.
func RequestBatterySwapRequest() requestbatteryswap.RequestFields {
	return requestbatteryswap.RequestFields{
		RequestId:  testutil.Integer(validInteger),
		IdToken:    testutil.IdTokenType(),
		CustomData: new(testutil.CustomDataType()),
	}
}

// RequestBatterySwapResponse returns requestbatteryswap.ResponseFields with
// every field set: optional fields too, and one item in each list.
func RequestBatterySwapResponse() requestbatteryswap.ResponseFields {
	return requestbatteryswap.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// RequestStartTransactionRequest returns requeststarttransaction.RequestFields
// with every field set: optional fields too, and one item in each list.
func RequestStartTransactionRequest() requeststarttransaction.RequestFields {
	return requeststarttransaction.RequestFields{
		EvseId:          new(testutil.Integer(validInteger)),
		RemoteStartId:   testutil.Integer(validInteger),
		IdToken:         testutil.IdTokenType(),
		ChargingProfile: new(testutil.TxProfile()),
		GroupIdToken:    new(testutil.IdTokenType()),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// RequestStartTransactionResponse returns
// requeststarttransaction.ResponseFields with every field set: optional fields
// too, and one item in each list.
func RequestStartTransactionResponse() requeststarttransaction.ResponseFields {
	return requeststarttransaction.ResponseFields{
		Status:        types.RequestStartStopStatusEnumTypeAccepted,
		TransactionId: new(testutil.Identifier36()),
		StatusInfo:    new(testutil.StatusInfoType()),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// RequestStopTransactionRequest returns requeststoptransaction.RequestFields
// with every field set: optional fields too, and one item in each list.
func RequestStopTransactionRequest() requeststoptransaction.RequestFields {
	return requeststoptransaction.RequestFields{
		TransactionId: testutil.Identifier36(),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// RequestStopTransactionResponse returns requeststoptransaction.ResponseFields
// with every field set: optional fields too, and one item in each list.
func RequestStopTransactionResponse() requeststoptransaction.ResponseFields {
	return requeststoptransaction.ResponseFields{
		Status:     types.RequestStartStopStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ReservationStatusUpdateRequest returns reservationstatusupdate.RequestFields
// with every field set: optional fields too, and one item in each list.
func ReservationStatusUpdateRequest() reservationstatusupdate.RequestFields {
	return reservationstatusupdate.RequestFields{
		ReservationId:           testutil.Integer(validInteger),
		ReservationUpdateStatus: types.ReservationUpdateStatusEnumTypeExpired,
		CustomData:              new(testutil.CustomDataType()),
	}
}

// ReservationStatusUpdateResponse returns
// reservationstatusupdate.ResponseFields with every field set: optional fields
// too, and one item in each list.
func ReservationStatusUpdateResponse() reservationstatusupdate.ResponseFields {
	return reservationstatusupdate.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// ReserveNowRequest returns reservenow.RequestFields with every field set:
// optional fields too, and one item in each list.
func ReserveNowRequest() reservenow.RequestFields {
	return reservenow.RequestFields{
		Id:             testutil.Integer(validInteger),
		ExpiryDateTime: testutil.DateTime(),
		ConnectorType:  new(testutil.String20()),
		EvseId:         new(testutil.Integer(validInteger)),
		IdToken:        testutil.IdTokenType(),
		GroupIdToken:   new(testutil.IdTokenType()),
		CustomData:     new(testutil.CustomDataType()),
	}
}

// ReserveNowResponse returns reservenow.ResponseFields with every field set:
// optional fields too, and one item in each list.
func ReserveNowResponse() reservenow.ResponseFields {
	return reservenow.ResponseFields{
		Status:     types.ReserveNowStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ResetRequest returns reset.RequestFields with every field set: optional
// fields too, and one item in each list.
func ResetRequest() reset.RequestFields {
	return reset.RequestFields{
		Type:       types.ResetEnumTypeImmediate,
		EvseId:     new(testutil.Integer(validInteger)),
		CustomData: new(testutil.CustomDataType()),
	}
}

// ResetResponse returns reset.ResponseFields with every field set: optional
// fields too, and one item in each list.
func ResetResponse() reset.ResponseFields {
	return reset.ResponseFields{
		Status:     types.ResetStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SecurityEventNotificationRequest returns
// securityeventnotification.RequestFields with every field set: optional fields
// too, and one item in each list.
func SecurityEventNotificationRequest() securityeventnotification.RequestFields {
	return securityeventnotification.RequestFields{
		Type:       testutil.String50(),
		Timestamp:  testutil.DateTime(),
		TechInfo:   new(testutil.String255()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SecurityEventNotificationResponse returns
// securityeventnotification.ResponseFields with every field set: optional
// fields too, and one item in each list.
func SecurityEventNotificationResponse() securityeventnotification.ResponseFields {
	return securityeventnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// SendLocalListRequest returns sendlocallist.RequestFields with every field
// set: optional fields too, and one item in each list.
func SendLocalListRequest() sendlocallist.RequestFields {
	return sendlocallist.RequestFields{
		VersionNumber: testutil.Integer(validInteger),
		UpdateType:    types.UpdateEnumTypeDifferential,
		LocalAuthorizationList: []types.AuthorizationData{
			testutil.AuthorizationData(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// SendLocalListResponse returns sendlocallist.ResponseFields with every field
// set: optional fields too, and one item in each list.
func SendLocalListResponse() sendlocallist.ResponseFields {
	return sendlocallist.ResponseFields{
		Status:     types.SendLocalListStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetChargingProfileRequest returns setchargingprofile.RequestFields with every
// field set: optional fields too, and one item in each list.
func SetChargingProfileRequest() setchargingprofile.RequestFields {
	return setchargingprofile.RequestFields{
		EvseId:          testutil.Integer(validInteger),
		ChargingProfile: testutil.ChargingProfileType(),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// SetChargingProfileResponse returns setchargingprofile.ResponseFields with
// every field set: optional fields too, and one item in each list.
func SetChargingProfileResponse() setchargingprofile.ResponseFields {
	return setchargingprofile.ResponseFields{
		Status:     types.ChargingProfileStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetDefaultTariffRequest returns setdefaulttariff.RequestFields with every
// field set: optional fields too, and one item in each list.
func SetDefaultTariffRequest() setdefaulttariff.RequestFields {
	return setdefaulttariff.RequestFields{
		EvseId:     testutil.Integer(validInteger),
		Tariff:     testutil.TariffType(),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetDefaultTariffResponse returns setdefaulttariff.ResponseFields with every
// field set: optional fields too, and one item in each list.
func SetDefaultTariffResponse() setdefaulttariff.ResponseFields {
	return setdefaulttariff.ResponseFields{
		Status:     types.TariffSetStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetDERControlRequest returns setdercontrol.RequestFields with every field
// set: optional fields too, and one item in each list.
func SetDERControlRequest() setdercontrol.RequestFields {
	return setdercontrol.RequestFields{
		IsDefault:         true,
		ControlId:         testutil.Identifier36(),
		ControlType:       types.DERControlEnumTypeEnterService,
		Curve:             new(testutil.DERCurveType()),
		FixedPFAbsorb:     new(testutil.FixedPFType()),
		FixedPFInject:     new(testutil.FixedPFType()),
		FixedVar:          new(testutil.FixedVarType()),
		LimitMaxDischarge: new(testutil.LimitMaxDischargeType()),
		FreqDroop:         new(testutil.FreqDroopType()),
		EnterService:      new(testutil.EnterServiceType()),
		Gradient:          new(testutil.GradientType()),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// SetDERControlResponse returns setdercontrol.ResponseFields with every field
// set: optional fields too, and one item in each list.
func SetDERControlResponse() setdercontrol.ResponseFields {
	return setdercontrol.ResponseFields{
		Status:        types.DERControlStatusEnumTypeAccepted,
		SupersededIds: []types.IdentifierString36{testutil.Identifier36()},
		StatusInfo:    new(testutil.StatusInfoType()),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// SetDisplayMessageRequest returns setdisplaymessage.RequestFields with every
// field set: optional fields too, and one item in each list.
func SetDisplayMessageRequest() setdisplaymessage.RequestFields {
	return setdisplaymessage.RequestFields{
		Message:    testutil.MessageInfoType(),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetDisplayMessageResponse returns setdisplaymessage.ResponseFields with every
// field set: optional fields too, and one item in each list.
func SetDisplayMessageResponse() setdisplaymessage.ResponseFields {
	return setdisplaymessage.ResponseFields{
		Status:     types.DisplayMessageStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetMonitoringBaseRequest returns setmonitoringbase.RequestFields with every
// field set: optional fields too, and one item in each list.
func SetMonitoringBaseRequest() setmonitoringbase.RequestFields {
	return setmonitoringbase.RequestFields{
		MonitoringBase: types.MonitoringBaseEnumTypeAll,
		CustomData:     new(testutil.CustomDataType()),
	}
}

// SetMonitoringBaseResponse returns setmonitoringbase.ResponseFields with every
// field set: optional fields too, and one item in each list.
func SetMonitoringBaseResponse() setmonitoringbase.ResponseFields {
	return setmonitoringbase.ResponseFields{
		Status:     types.GenericDeviceModelStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetMonitoringLevelRequest returns setmonitoringlevel.RequestFields with every
// field set: optional fields too, and one item in each list.
func SetMonitoringLevelRequest() setmonitoringlevel.RequestFields {
	return setmonitoringlevel.RequestFields{
		Severity:   testutil.Integer(validInteger),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetMonitoringLevelResponse returns setmonitoringlevel.ResponseFields with
// every field set: optional fields too, and one item in each list.
func SetMonitoringLevelResponse() setmonitoringlevel.ResponseFields {
	return setmonitoringlevel.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetNetworkProfileRequest returns setnetworkprofile.RequestFields with every
// field set: optional fields too, and one item in each list.
func SetNetworkProfileRequest() setnetworkprofile.RequestFields {
	return setnetworkprofile.RequestFields{
		ConfigurationSlot: testutil.Integer(validInteger),
		ConnectionData:    testutil.NetworkConnectionProfileType(),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// SetNetworkProfileResponse returns setnetworkprofile.ResponseFields with every
// field set: optional fields too, and one item in each list.
func SetNetworkProfileResponse() setnetworkprofile.ResponseFields {
	return setnetworkprofile.ResponseFields{
		Status:     types.SetNetworkProfileStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetVariableMonitoringRequest returns setvariablemonitoring.RequestFields with
// every field set: optional fields too, and one item in each list.
func SetVariableMonitoringRequest() setvariablemonitoring.RequestFields {
	return setvariablemonitoring.RequestFields{
		SetMonitoringData: []types.SetMonitoringDataType{
			testutil.SetMonitoringDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetVariableMonitoringResponse returns setvariablemonitoring.ResponseFields
// with every field set: optional fields too, and one item in each list.
func SetVariableMonitoringResponse() setvariablemonitoring.ResponseFields {
	return setvariablemonitoring.ResponseFields{
		SetMonitoringResult: []types.SetMonitoringResultType{
			testutil.SetMonitoringResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetVariablesRequest returns setvariables.RequestFields with every field set:
// optional fields too, and one item in each list.
func SetVariablesRequest() setvariables.RequestFields {
	return setvariables.RequestFields{
		SetVariableData: []types.SetVariableDataType{
			testutil.SetVariableDataType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// SetVariablesResponse returns setvariables.ResponseFields with every field
// set: optional fields too, and one item in each list.
func SetVariablesResponse() setvariables.ResponseFields {
	return setvariables.ResponseFields{
		SetVariableResult: []types.SetVariableResultType{
			testutil.SetVariableResultType(),
		},
		CustomData: new(testutil.CustomDataType()),
	}
}

// SignCertificateRequest returns signcertificate.RequestFields with every field
// set: optional fields too, and one item in each list.
func SignCertificateRequest() signcertificate.RequestFields {
	return signcertificate.RequestFields{
		Csr: testutil.String5500(),
		CertificateType: new(
			types.CertificateSigningUseEnumTypeChargingStationCertificate,
		),
		RequestId:           new(testutil.Integer(validInteger)),
		HashRootCertificate: new(testutil.CertificateHashDataType()),
		CustomData:          new(testutil.CustomDataType()),
	}
}

// SignCertificateResponse returns signcertificate.ResponseFields with every
// field set: optional fields too, and one item in each list.
func SignCertificateResponse() signcertificate.ResponseFields {
	return signcertificate.ResponseFields{
		Status:     types.GenericStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// StatusNotificationRequest returns statusnotification.RequestFields with every
// field set: optional fields too, and one item in each list.
func StatusNotificationRequest() statusnotification.RequestFields {
	return statusnotification.RequestFields{
		Timestamp:       testutil.DateTime(),
		ConnectorStatus: types.ConnectorStatusEnumTypeAvailable,
		EvseId:          testutil.Integer(validInteger),
		ConnectorId:     testutil.Integer(validInteger),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// StatusNotificationResponse returns statusnotification.ResponseFields with
// every field set: optional fields too, and one item in each list.
func StatusNotificationResponse() statusnotification.ResponseFields {
	return statusnotification.ResponseFields{
		CustomData: new(testutil.CustomDataType()),
	}
}

// TransactionEventRequest returns transactionevent.RequestFields with every
// field set: optional fields too, and one item in each list.
func TransactionEventRequest() transactionevent.RequestFields {
	return transactionevent.RequestFields{
		EventType:             types.TransactionEventEnumTypeEnded,
		Timestamp:             testutil.DateTime(),
		TriggerReason:         types.TriggerReasonEnumTypeAbnormalCondition,
		SeqNo:                 testutil.Integer(validInteger),
		Offline:               new(true),
		NumberOfPhasesUsed:    new(testutil.Integer(validInteger)),
		CableMaxCurrent:       new(testutil.Integer(validInteger)),
		ReservationId:         new(testutil.Integer(validInteger)),
		PreconditioningStatus: new(types.PreconditioningStatusEnumTypeUnknown),
		EvseSleep:             new(true),
		MeterValue: []types.MeterValueType{
			testutil.MeterValueType(),
		},
		IdToken:         new(testutil.IdTokenType()),
		Evse:            new(testutil.EVSEType()),
		TransactionInfo: testutil.TransactionType(),
		CostDetails:     new(testutil.CostDetailsType()),
		CustomData:      new(testutil.CustomDataType()),
	}
}

// TransactionEventResponse returns transactionevent.ResponseFields with every
// field set: optional fields too, and one item in each list.
func TransactionEventResponse() transactionevent.ResponseFields {
	return transactionevent.ResponseFields{
		TotalCost:              new(testutil.Decimal()),
		ChargingPriority:       new(testutil.Integer(validInteger)),
		IdTokenInfo:            new(testutil.IdTokenInfoType()),
		UpdatedPersonalMessage: new(testutil.MessageContentType()),
		UpdatedPersonalMessageExtra: []types.MessageContentType{
			testutil.MessageContentType(),
		},
		TransactionLimit: new(testutil.TransactionLimitType()),
		CustomData:       new(testutil.CustomDataType()),
	}
}

// TriggerMessageRequest returns triggermessage.RequestFields with every field
// set: optional fields too, and one item in each list.
func TriggerMessageRequest() triggermessage.RequestFields {
	return triggermessage.RequestFields{
		RequestedMessage: types.MessageTriggerEnumTypeBootNotification,
		CustomTrigger:    new(testutil.String50()),
		Evse:             new(testutil.EVSEType()),
		CustomData:       new(testutil.CustomDataType()),
	}
}

// TriggerMessageResponse returns triggermessage.ResponseFields with every field
// set: optional fields too, and one item in each list.
func TriggerMessageResponse() triggermessage.ResponseFields {
	return triggermessage.ResponseFields{
		Status:     types.TriggerMessageStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// UnlockConnectorRequest returns unlockconnector.RequestFields with every field
// set: optional fields too, and one item in each list.
func UnlockConnectorRequest() unlockconnector.RequestFields {
	return unlockconnector.RequestFields{
		EvseId:      testutil.Integer(validInteger),
		ConnectorId: testutil.Integer(validInteger),
		CustomData:  new(testutil.CustomDataType()),
	}
}

// UnlockConnectorResponse returns unlockconnector.ResponseFields with every
// field set: optional fields too, and one item in each list.
func UnlockConnectorResponse() unlockconnector.ResponseFields {
	return unlockconnector.ResponseFields{
		Status:     types.UnlockStatusEnumTypeUnlocked,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// UnpublishFirmwareRequest returns unpublishfirmware.RequestFields with every
// field set: optional fields too, and one item in each list.
func UnpublishFirmwareRequest() unpublishfirmware.RequestFields {
	return unpublishfirmware.RequestFields{
		Checksum:   testutil.Identifier32(),
		CustomData: new(testutil.CustomDataType()),
	}
}

// UnpublishFirmwareResponse returns unpublishfirmware.ResponseFields with every
// field set: optional fields too, and one item in each list.
func UnpublishFirmwareResponse() unpublishfirmware.ResponseFields {
	return unpublishfirmware.ResponseFields{
		Status:     types.UnpublishFirmwareStatusEnumTypeDownloadOngoing,
		CustomData: new(testutil.CustomDataType()),
	}
}

// UpdateDynamicScheduleRequest returns updatedynamicschedule.RequestFields with
// every field set: optional fields too, and one item in each list.
func UpdateDynamicScheduleRequest() updatedynamicschedule.RequestFields {
	return updatedynamicschedule.RequestFields{
		ChargingProfileId: testutil.Integer(validInteger),
		ScheduleUpdate:    testutil.ChargingScheduleUpdateType(),
		CustomData:        new(testutil.CustomDataType()),
	}
}

// UpdateDynamicScheduleResponse returns updatedynamicschedule.ResponseFields
// with every field set: optional fields too, and one item in each list.
func UpdateDynamicScheduleResponse() updatedynamicschedule.ResponseFields {
	return updatedynamicschedule.ResponseFields{
		Status:     types.ChargingProfileStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// UpdateFirmwareRequest returns updatefirmware.RequestFields with every field
// set: optional fields too, and one item in each list.
func UpdateFirmwareRequest() updatefirmware.RequestFields {
	return updatefirmware.RequestFields{
		Retries:       new(testutil.Integer(validInteger)),
		RetryInterval: new(testutil.Integer(validInteger)),
		RequestId:     testutil.Integer(validInteger),
		Firmware:      testutil.FirmwareType(),
		CustomData:    new(testutil.CustomDataType()),
	}
}

// UpdateFirmwareResponse returns updatefirmware.ResponseFields with every field
// set: optional fields too, and one item in each list.
func UpdateFirmwareResponse() updatefirmware.ResponseFields {
	return updatefirmware.ResponseFields{
		Status:     types.UpdateFirmwareStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// UsePriorityChargingRequest returns useprioritycharging.RequestFields with
// every field set: optional fields too, and one item in each list.
func UsePriorityChargingRequest() useprioritycharging.RequestFields {
	return useprioritycharging.RequestFields{
		TransactionId: testutil.Identifier36(),
		Activate:      true,
		CustomData:    new(testutil.CustomDataType()),
	}
}

// UsePriorityChargingResponse returns useprioritycharging.ResponseFields with
// every field set: optional fields too, and one item in each list.
func UsePriorityChargingResponse() useprioritycharging.ResponseFields {
	return useprioritycharging.ResponseFields{
		Status:     types.PriorityChargingStatusEnumTypeAccepted,
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}

// VatNumberValidationRequest returns vatnumbervalidation.RequestFields with
// every field set: optional fields too, and one item in each list.
func VatNumberValidationRequest() vatnumbervalidation.RequestFields {
	return vatnumbervalidation.RequestFields{
		VatNumber:  testutil.String20(),
		EvseId:     new(testutil.Integer(validInteger)),
		CustomData: new(testutil.CustomDataType()),
	}
}

// VatNumberValidationResponse returns vatnumbervalidation.ResponseFields with
// every field set: optional fields too, and one item in each list.
func VatNumberValidationResponse() vatnumbervalidation.ResponseFields {
	return vatnumbervalidation.ResponseFields{
		VatNumber:  testutil.String20(),
		EvseId:     new(testutil.Integer(validInteger)),
		Status:     types.GenericStatusEnumTypeAccepted,
		Company:    new(testutil.AddressType()),
		StatusInfo: new(testutil.StatusInfoType()),
		CustomData: new(testutil.CustomDataType()),
	}
}
