package sample_test

import (
	"testing"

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
	"github.com/evcorehq/ocpp21j/internal/testutil"
	"github.com/evcorehq/ocpp21j/internal/testutil/sample"
)

// TestSamples checks that each sample builds its message with no error.
//
//nolint:funlen,maintidx,revive // One entry for each message part.
func TestSamples(t *testing.T) {
	t.Parallel()

	tests := map[string]func() error{
		"adjustperiodiceventstream.Request": testutil.Build(
			sample.AdjustPeriodicEventStreamRequest,
			adjustperiodiceventstream.NewRequest,
		),
		"adjustperiodiceventstream.Response": testutil.Build(
			sample.AdjustPeriodicEventStreamResponse,
			adjustperiodiceventstream.NewResponse,
		),
		"afrrsignal.Request": testutil.Build(
			sample.AFRRSignalRequest,
			testutil.NoError(afrrsignal.NewRequest),
		),
		"afrrsignal.Response": testutil.Build(
			sample.AFRRSignalResponse,
			afrrsignal.NewResponse,
		),
		"authorize.Request": testutil.Build(
			sample.AuthorizeRequest,
			authorize.NewRequest,
		),
		"authorize.Response": testutil.Build(
			sample.AuthorizeResponse,
			authorize.NewResponse,
		),
		"batteryswap.Request": testutil.Build(
			sample.BatterySwapRequest,
			batteryswap.NewRequest,
		),
		"batteryswap.Response": testutil.Build(
			sample.BatterySwapResponse,
			testutil.NoError(batteryswap.NewResponse),
		),
		"bootnotification.Request": testutil.Build(
			sample.BootNotificationRequest,
			bootnotification.NewRequest,
		),
		"bootnotification.Response": testutil.Build(
			sample.BootNotificationResponse,
			bootnotification.NewResponse,
		),
		"cancelreservation.Request": testutil.Build(
			sample.CancelReservationRequest,
			cancelreservation.NewRequest,
		),
		"cancelreservation.Response": testutil.Build(
			sample.CancelReservationResponse,
			cancelreservation.NewResponse,
		),
		"certificatesigned.Request": testutil.Build(
			sample.CertificateSignedRequest,
			certificatesigned.NewRequest,
		),
		"certificatesigned.Response": testutil.Build(
			sample.CertificateSignedResponse,
			certificatesigned.NewResponse,
		),
		"changeavailability.Request": testutil.Build(
			sample.ChangeAvailabilityRequest,
			changeavailability.NewRequest,
		),
		"changeavailability.Response": testutil.Build(
			sample.ChangeAvailabilityResponse,
			changeavailability.NewResponse,
		),
		"changetransactiontariff.Request": testutil.Build(
			sample.ChangeTransactionTariffRequest,
			testutil.NoError(changetransactiontariff.NewRequest),
		),
		"changetransactiontariff.Response": testutil.Build(
			sample.ChangeTransactionTariffResponse,
			changetransactiontariff.NewResponse,
		),
		"clearcache.Request": testutil.Build(
			sample.ClearCacheRequest,
			testutil.NoError(clearcache.NewRequest),
		),
		"clearcache.Response": testutil.Build(
			sample.ClearCacheResponse,
			clearcache.NewResponse,
		),
		"clearchargingprofile.Request": testutil.Build(
			sample.ClearChargingProfileRequest,
			testutil.NoError(clearchargingprofile.NewRequest),
		),
		"clearchargingprofile.Response": testutil.Build(
			sample.ClearChargingProfileResponse,
			clearchargingprofile.NewResponse,
		),
		"cleardercontrol.Request": testutil.Build(
			sample.ClearDERControlRequest,
			cleardercontrol.NewRequest,
		),
		"cleardercontrol.Response": testutil.Build(
			sample.ClearDERControlResponse,
			cleardercontrol.NewResponse,
		),
		"cleardisplaymessage.Request": testutil.Build(
			sample.ClearDisplayMessageRequest,
			cleardisplaymessage.NewRequest,
		),
		"cleardisplaymessage.Response": testutil.Build(
			sample.ClearDisplayMessageResponse,
			cleardisplaymessage.NewResponse,
		),
		"clearedcharginglimit.Request": testutil.Build(
			sample.ClearedChargingLimitRequest,
			clearedcharginglimit.NewRequest,
		),
		"clearedcharginglimit.Response": testutil.Build(
			sample.ClearedChargingLimitResponse,
			testutil.NoError(clearedcharginglimit.NewResponse),
		),
		"cleartariffs.Request": testutil.Build(
			sample.ClearTariffsRequest,
			cleartariffs.NewRequest,
		),
		"cleartariffs.Response": testutil.Build(
			sample.ClearTariffsResponse,
			cleartariffs.NewResponse,
		),
		"clearvariablemonitoring.Request": testutil.Build(
			sample.ClearVariableMonitoringRequest,
			clearvariablemonitoring.NewRequest,
		),
		"clearvariablemonitoring.Response": testutil.Build(
			sample.ClearVariableMonitoringResponse,
			clearvariablemonitoring.NewResponse,
		),
		"closeperiodiceventstream.Request": testutil.Build(
			sample.ClosePeriodicEventStreamRequest,
			closeperiodiceventstream.NewRequest,
		),
		"closeperiodiceventstream.Response": testutil.Build(
			sample.ClosePeriodicEventStreamResponse,
			testutil.NoError(closeperiodiceventstream.NewResponse),
		),
		"costupdated.Request": testutil.Build(
			sample.CostUpdatedRequest,
			testutil.NoError(costupdated.NewRequest),
		),
		"costupdated.Response": testutil.Build(
			sample.CostUpdatedResponse,
			testutil.NoError(costupdated.NewResponse),
		),
		"customerinformation.Request": testutil.Build(
			sample.CustomerInformationRequest,
			customerinformation.NewRequest,
		),
		"customerinformation.Response": testutil.Build(
			sample.CustomerInformationResponse,
			customerinformation.NewResponse,
		),
		"datatransfer.Request": testutil.Build(
			sample.DataTransferRequest,
			testutil.NoError(datatransfer.NewRequest),
		),
		"datatransfer.Response": testutil.Build(
			sample.DataTransferResponse,
			datatransfer.NewResponse,
		),
		"deletecertificate.Request": testutil.Build(
			sample.DeleteCertificateRequest,
			deletecertificate.NewRequest,
		),
		"deletecertificate.Response": testutil.Build(
			sample.DeleteCertificateResponse,
			deletecertificate.NewResponse,
		),
		"firmwarestatusnotification.Request": testutil.Build(
			sample.FirmwareStatusNotificationRequest,
			firmwarestatusnotification.NewRequest,
		),
		"firmwarestatusnotification.Response": testutil.Build(
			sample.FirmwareStatusNotificationResponse,
			testutil.NoError(firmwarestatusnotification.NewResponse),
		),
		"get15118evcertificate.Request": testutil.Build(
			sample.Get15118EVCertificateRequest,
			get15118evcertificate.NewRequest,
		),
		"get15118evcertificate.Response": testutil.Build(
			sample.Get15118EVCertificateResponse,
			get15118evcertificate.NewResponse,
		),
		"getbasereport.Request": testutil.Build(
			sample.GetBaseReportRequest,
			getbasereport.NewRequest,
		),
		"getbasereport.Response": testutil.Build(
			sample.GetBaseReportResponse,
			getbasereport.NewResponse,
		),
		"getcertificatechainstatus.Request": testutil.Build(
			sample.GetCertificateChainStatusRequest,
			getcertificatechainstatus.NewRequest,
		),
		"getcertificatechainstatus.Response": testutil.Build(
			sample.GetCertificateChainStatusResponse,
			getcertificatechainstatus.NewResponse,
		),
		"getcertificatestatus.Request": testutil.Build(
			sample.GetCertificateStatusRequest,
			getcertificatestatus.NewRequest,
		),
		"getcertificatestatus.Response": testutil.Build(
			sample.GetCertificateStatusResponse,
			getcertificatestatus.NewResponse,
		),
		"getchargingprofiles.Request": testutil.Build(
			sample.GetChargingProfilesRequest,
			getchargingprofiles.NewRequest,
		),
		"getchargingprofiles.Response": testutil.Build(
			sample.GetChargingProfilesResponse,
			getchargingprofiles.NewResponse,
		),
		"getcompositeschedule.Request": testutil.Build(
			sample.GetCompositeScheduleRequest,
			getcompositeschedule.NewRequest,
		),
		"getcompositeschedule.Response": testutil.Build(
			sample.GetCompositeScheduleResponse,
			getcompositeschedule.NewResponse,
		),
		"getdercontrol.Request": testutil.Build(
			sample.GetDERControlRequest,
			getdercontrol.NewRequest,
		),
		"getdercontrol.Response": testutil.Build(
			sample.GetDERControlResponse,
			getdercontrol.NewResponse,
		),
		"getdisplaymessages.Request": testutil.Build(
			sample.GetDisplayMessagesRequest,
			getdisplaymessages.NewRequest,
		),
		"getdisplaymessages.Response": testutil.Build(
			sample.GetDisplayMessagesResponse,
			getdisplaymessages.NewResponse,
		),
		"getinstalledcertificateids.Request": testutil.Build(
			sample.GetInstalledCertificateIDsRequest,
			getinstalledcertificateids.NewRequest,
		),
		"getinstalledcertificateids.Response": testutil.Build(
			sample.GetInstalledCertificateIDsResponse,
			getinstalledcertificateids.NewResponse,
		),
		"getlocallistversion.Request": testutil.Build(
			sample.GetLocalListVersionRequest,
			testutil.NoError(getlocallistversion.NewRequest),
		),
		"getlocallistversion.Response": testutil.Build(
			sample.GetLocalListVersionResponse,
			testutil.NoError(getlocallistversion.NewResponse),
		),
		"getlog.Request": testutil.Build(
			sample.GetLogRequest,
			getlog.NewRequest,
		),
		"getlog.Response": testutil.Build(
			sample.GetLogResponse,
			getlog.NewResponse,
		),
		"getmonitoringreport.Request": testutil.Build(
			sample.GetMonitoringReportRequest,
			getmonitoringreport.NewRequest,
		),
		"getmonitoringreport.Response": testutil.Build(
			sample.GetMonitoringReportResponse,
			getmonitoringreport.NewResponse,
		),
		"getperiodiceventstream.Request": testutil.Build(
			sample.GetPeriodicEventStreamRequest,
			testutil.NoError(getperiodiceventstream.NewRequest),
		),
		"getperiodiceventstream.Response": testutil.Build(
			sample.GetPeriodicEventStreamResponse,
			testutil.NoError(getperiodiceventstream.NewResponse),
		),
		"getreport.Request": testutil.Build(
			sample.GetReportRequest,
			getreport.NewRequest,
		),
		"getreport.Response": testutil.Build(
			sample.GetReportResponse,
			getreport.NewResponse,
		),
		"gettariffs.Request": testutil.Build(
			sample.GetTariffsRequest,
			gettariffs.NewRequest,
		),
		"gettariffs.Response": testutil.Build(
			sample.GetTariffsResponse,
			gettariffs.NewResponse,
		),
		"gettransactionstatus.Request": testutil.Build(
			sample.GetTransactionStatusRequest,
			testutil.NoError(gettransactionstatus.NewRequest),
		),
		"gettransactionstatus.Response": testutil.Build(
			sample.GetTransactionStatusResponse,
			testutil.NoError(gettransactionstatus.NewResponse),
		),
		"getvariables.Request": testutil.Build(
			sample.GetVariablesRequest,
			getvariables.NewRequest,
		),
		"getvariables.Response": testutil.Build(
			sample.GetVariablesResponse,
			getvariables.NewResponse,
		),
		"heartbeat.Request": testutil.Build(
			sample.HeartbeatRequest,
			testutil.NoError(heartbeat.NewRequest),
		),
		"heartbeat.Response": testutil.Build(
			sample.HeartbeatResponse,
			testutil.NoError(heartbeat.NewResponse),
		),
		"installcertificate.Request": testutil.Build(
			sample.InstallCertificateRequest,
			installcertificate.NewRequest,
		),
		"installcertificate.Response": testutil.Build(
			sample.InstallCertificateResponse,
			installcertificate.NewResponse,
		),
		"logstatusnotification.Request": testutil.Build(
			sample.LogStatusNotificationRequest,
			logstatusnotification.NewRequest,
		),
		"logstatusnotification.Response": testutil.Build(
			sample.LogStatusNotificationResponse,
			testutil.NoError(logstatusnotification.NewResponse),
		),
		"metervalues.Request": testutil.Build(
			sample.MeterValuesRequest,
			metervalues.NewRequest,
		),
		"metervalues.Response": testutil.Build(
			sample.MeterValuesResponse,
			testutil.NoError(metervalues.NewResponse),
		),
		"notifyallowedenergytransfer.Request": testutil.Build(
			sample.NotifyAllowedEnergyTransferRequest,
			notifyallowedenergytransfer.NewRequest,
		),
		"notifyallowedenergytransfer.Response": testutil.Build(
			sample.NotifyAllowedEnergyTransferResponse,
			notifyallowedenergytransfer.NewResponse,
		),
		"notifycharginglimit.Request": testutil.Build(
			sample.NotifyChargingLimitRequest,
			notifycharginglimit.NewRequest,
		),
		"notifycharginglimit.Response": testutil.Build(
			sample.NotifyChargingLimitResponse,
			testutil.NoError(notifycharginglimit.NewResponse),
		),
		"notifycustomerinformation.Request": testutil.Build(
			sample.NotifyCustomerInformationRequest,
			notifycustomerinformation.NewRequest,
		),
		"notifycustomerinformation.Response": testutil.Build(
			sample.NotifyCustomerInformationResponse,
			testutil.NoError(notifycustomerinformation.NewResponse),
		),
		"notifyderalarm.Request": testutil.Build(
			sample.NotifyDERAlarmRequest,
			notifyderalarm.NewRequest,
		),
		"notifyderalarm.Response": testutil.Build(
			sample.NotifyDERAlarmResponse,
			testutil.NoError(notifyderalarm.NewResponse),
		),
		"notifyderstartstop.Request": testutil.Build(
			sample.NotifyDERStartStopRequest,
			notifyderstartstop.NewRequest,
		),
		"notifyderstartstop.Response": testutil.Build(
			sample.NotifyDERStartStopResponse,
			testutil.NoError(notifyderstartstop.NewResponse),
		),
		"notifydisplaymessages.Request": testutil.Build(
			sample.NotifyDisplayMessagesRequest,
			notifydisplaymessages.NewRequest,
		),
		"notifydisplaymessages.Response": testutil.Build(
			sample.NotifyDisplayMessagesResponse,
			testutil.NoError(notifydisplaymessages.NewResponse),
		),
		"notifyevchargingneeds.Request": testutil.Build(
			sample.NotifyEVChargingNeedsRequest,
			notifyevchargingneeds.NewRequest,
		),
		"notifyevchargingneeds.Response": testutil.Build(
			sample.NotifyEVChargingNeedsResponse,
			notifyevchargingneeds.NewResponse,
		),
		"notifyevchargingschedule.Request": testutil.Build(
			sample.NotifyEVChargingScheduleRequest,
			notifyevchargingschedule.NewRequest,
		),
		"notifyevchargingschedule.Response": testutil.Build(
			sample.NotifyEVChargingScheduleResponse,
			notifyevchargingschedule.NewResponse,
		),
		"notifyevent.Request": testutil.Build(
			sample.NotifyEventRequest,
			notifyevent.NewRequest,
		),
		"notifyevent.Response": testutil.Build(
			sample.NotifyEventResponse,
			testutil.NoError(notifyevent.NewResponse),
		),
		"notifymonitoringreport.Request": testutil.Build(
			sample.NotifyMonitoringReportRequest,
			notifymonitoringreport.NewRequest,
		),
		"notifymonitoringreport.Response": testutil.Build(
			sample.NotifyMonitoringReportResponse,
			testutil.NoError(notifymonitoringreport.NewResponse),
		),
		"notifyperiodiceventstream.Request": testutil.Build(
			sample.NotifyPeriodicEventStreamRequest,
			notifyperiodiceventstream.NewRequest,
		),
		"notifyprioritycharging.Request": testutil.Build(
			sample.NotifyPriorityChargingRequest,
			testutil.NoError(notifyprioritycharging.NewRequest),
		),
		"notifyprioritycharging.Response": testutil.Build(
			sample.NotifyPriorityChargingResponse,
			testutil.NoError(notifyprioritycharging.NewResponse),
		),
		"notifyreport.Request": testutil.Build(
			sample.NotifyReportRequest,
			notifyreport.NewRequest,
		),
		"notifyreport.Response": testutil.Build(
			sample.NotifyReportResponse,
			testutil.NoError(notifyreport.NewResponse),
		),
		"notifysettlement.Request": testutil.Build(
			sample.NotifySettlementRequest,
			notifysettlement.NewRequest,
		),
		"notifysettlement.Response": testutil.Build(
			sample.NotifySettlementResponse,
			testutil.NoError(notifysettlement.NewResponse),
		),
		"notifywebpaymentstarted.Request": testutil.Build(
			sample.NotifyWebPaymentStartedRequest,
			notifywebpaymentstarted.NewRequest,
		),
		"notifywebpaymentstarted.Response": testutil.Build(
			sample.NotifyWebPaymentStartedResponse,
			testutil.NoError(notifywebpaymentstarted.NewResponse),
		),
		"openperiodiceventstream.Request": testutil.Build(
			sample.OpenPeriodicEventStreamRequest,
			testutil.NoError(openperiodiceventstream.NewRequest),
		),
		"openperiodiceventstream.Response": testutil.Build(
			sample.OpenPeriodicEventStreamResponse,
			openperiodiceventstream.NewResponse,
		),
		"publishfirmware.Request": testutil.Build(
			sample.PublishFirmwareRequest,
			publishfirmware.NewRequest,
		),
		"publishfirmware.Response": testutil.Build(
			sample.PublishFirmwareResponse,
			publishfirmware.NewResponse,
		),
		"publishfirmwarestatusnotification.Request": testutil.Build(
			sample.PublishFirmwareStatusNotificationRequest,
			publishfirmwarestatusnotification.NewRequest,
		),
		"publishfirmwarestatusnotification.Response": testutil.Build(
			sample.PublishFirmwareStatusNotificationResponse,
			testutil.NoError(publishfirmwarestatusnotification.NewResponse),
		),
		"pulldynamicscheduleupdate.Request": testutil.Build(
			sample.PullDynamicScheduleUpdateRequest,
			testutil.NoError(pulldynamicscheduleupdate.NewRequest),
		),
		"pulldynamicscheduleupdate.Response": testutil.Build(
			sample.PullDynamicScheduleUpdateResponse,
			pulldynamicscheduleupdate.NewResponse,
		),
		"reportchargingprofiles.Request": testutil.Build(
			sample.ReportChargingProfilesRequest,
			reportchargingprofiles.NewRequest,
		),
		"reportchargingprofiles.Response": testutil.Build(
			sample.ReportChargingProfilesResponse,
			testutil.NoError(reportchargingprofiles.NewResponse),
		),
		"reportdercontrol.Request": testutil.Build(
			sample.ReportDERControlRequest,
			reportdercontrol.NewRequest,
		),
		"reportdercontrol.Response": testutil.Build(
			sample.ReportDERControlResponse,
			testutil.NoError(reportdercontrol.NewResponse),
		),
		"requestbatteryswap.Request": testutil.Build(
			sample.RequestBatterySwapRequest,
			testutil.NoError(requestbatteryswap.NewRequest),
		),
		"requestbatteryswap.Response": testutil.Build(
			sample.RequestBatterySwapResponse,
			requestbatteryswap.NewResponse,
		),
		"requeststarttransaction.Request": testutil.Build(
			sample.RequestStartTransactionRequest,
			requeststarttransaction.NewRequest,
		),
		"requeststarttransaction.Response": testutil.Build(
			sample.RequestStartTransactionResponse,
			requeststarttransaction.NewResponse,
		),
		"requeststoptransaction.Request": testutil.Build(
			sample.RequestStopTransactionRequest,
			testutil.NoError(requeststoptransaction.NewRequest),
		),
		"requeststoptransaction.Response": testutil.Build(
			sample.RequestStopTransactionResponse,
			requeststoptransaction.NewResponse,
		),
		"reservationstatusupdate.Request": testutil.Build(
			sample.ReservationStatusUpdateRequest,
			reservationstatusupdate.NewRequest,
		),
		"reservationstatusupdate.Response": testutil.Build(
			sample.ReservationStatusUpdateResponse,
			testutil.NoError(reservationstatusupdate.NewResponse),
		),
		"reservenow.Request": testutil.Build(
			sample.ReserveNowRequest,
			reservenow.NewRequest,
		),
		"reservenow.Response": testutil.Build(
			sample.ReserveNowResponse,
			reservenow.NewResponse,
		),
		"reset.Request": testutil.Build(
			sample.ResetRequest,
			reset.NewRequest,
		),
		"reset.Response": testutil.Build(
			sample.ResetResponse,
			reset.NewResponse,
		),
		"securityeventnotification.Request": testutil.Build(
			sample.SecurityEventNotificationRequest,
			testutil.NoError(securityeventnotification.NewRequest),
		),
		"securityeventnotification.Response": testutil.Build(
			sample.SecurityEventNotificationResponse,
			testutil.NoError(securityeventnotification.NewResponse),
		),
		"sendlocallist.Request": testutil.Build(
			sample.SendLocalListRequest,
			sendlocallist.NewRequest,
		),
		"sendlocallist.Response": testutil.Build(
			sample.SendLocalListResponse,
			sendlocallist.NewResponse,
		),
		"setchargingprofile.Request": testutil.Build(
			sample.SetChargingProfileRequest,
			setchargingprofile.NewRequest,
		),
		"setchargingprofile.Response": testutil.Build(
			sample.SetChargingProfileResponse,
			setchargingprofile.NewResponse,
		),
		"setdefaulttariff.Request": testutil.Build(
			sample.SetDefaultTariffRequest,
			setdefaulttariff.NewRequest,
		),
		"setdefaulttariff.Response": testutil.Build(
			sample.SetDefaultTariffResponse,
			setdefaulttariff.NewResponse,
		),
		"setdercontrol.Request": testutil.Build(
			sample.SetDERControlRequest,
			setdercontrol.NewRequest,
		),
		"setdercontrol.Response": testutil.Build(
			sample.SetDERControlResponse,
			setdercontrol.NewResponse,
		),
		"setdisplaymessage.Request": testutil.Build(
			sample.SetDisplayMessageRequest,
			setdisplaymessage.NewRequest,
		),
		"setdisplaymessage.Response": testutil.Build(
			sample.SetDisplayMessageResponse,
			setdisplaymessage.NewResponse,
		),
		"setmonitoringbase.Request": testutil.Build(
			sample.SetMonitoringBaseRequest,
			setmonitoringbase.NewRequest,
		),
		"setmonitoringbase.Response": testutil.Build(
			sample.SetMonitoringBaseResponse,
			setmonitoringbase.NewResponse,
		),
		"setmonitoringlevel.Request": testutil.Build(
			sample.SetMonitoringLevelRequest,
			setmonitoringlevel.NewRequest,
		),
		"setmonitoringlevel.Response": testutil.Build(
			sample.SetMonitoringLevelResponse,
			setmonitoringlevel.NewResponse,
		),
		"setnetworkprofile.Request": testutil.Build(
			sample.SetNetworkProfileRequest,
			setnetworkprofile.NewRequest,
		),
		"setnetworkprofile.Response": testutil.Build(
			sample.SetNetworkProfileResponse,
			setnetworkprofile.NewResponse,
		),
		"setvariablemonitoring.Request": testutil.Build(
			sample.SetVariableMonitoringRequest,
			setvariablemonitoring.NewRequest,
		),
		"setvariablemonitoring.Response": testutil.Build(
			sample.SetVariableMonitoringResponse,
			setvariablemonitoring.NewResponse,
		),
		"setvariables.Request": testutil.Build(
			sample.SetVariablesRequest,
			setvariables.NewRequest,
		),
		"setvariables.Response": testutil.Build(
			sample.SetVariablesResponse,
			setvariables.NewResponse,
		),
		"signcertificate.Request": testutil.Build(
			sample.SignCertificateRequest,
			signcertificate.NewRequest,
		),
		"signcertificate.Response": testutil.Build(
			sample.SignCertificateResponse,
			signcertificate.NewResponse,
		),
		"statusnotification.Request": testutil.Build(
			sample.StatusNotificationRequest,
			statusnotification.NewRequest,
		),
		"statusnotification.Response": testutil.Build(
			sample.StatusNotificationResponse,
			testutil.NoError(statusnotification.NewResponse),
		),
		"transactionevent.Request": testutil.Build(
			sample.TransactionEventRequest,
			transactionevent.NewRequest,
		),
		"transactionevent.Response": testutil.Build(
			sample.TransactionEventResponse,
			transactionevent.NewResponse,
		),
		"triggermessage.Request": testutil.Build(
			sample.TriggerMessageRequest,
			triggermessage.NewRequest,
		),
		"triggermessage.Response": testutil.Build(
			sample.TriggerMessageResponse,
			triggermessage.NewResponse,
		),
		"unlockconnector.Request": testutil.Build(
			sample.UnlockConnectorRequest,
			unlockconnector.NewRequest,
		),
		"unlockconnector.Response": testutil.Build(
			sample.UnlockConnectorResponse,
			unlockconnector.NewResponse,
		),
		"unpublishfirmware.Request": testutil.Build(
			sample.UnpublishFirmwareRequest,
			testutil.NoError(unpublishfirmware.NewRequest),
		),
		"unpublishfirmware.Response": testutil.Build(
			sample.UnpublishFirmwareResponse,
			unpublishfirmware.NewResponse,
		),
		"updatedynamicschedule.Request": testutil.Build(
			sample.UpdateDynamicScheduleRequest,
			testutil.NoError(updatedynamicschedule.NewRequest),
		),
		"updatedynamicschedule.Response": testutil.Build(
			sample.UpdateDynamicScheduleResponse,
			updatedynamicschedule.NewResponse,
		),
		"updatefirmware.Request": testutil.Build(
			sample.UpdateFirmwareRequest,
			updatefirmware.NewRequest,
		),
		"updatefirmware.Response": testutil.Build(
			sample.UpdateFirmwareResponse,
			updatefirmware.NewResponse,
		),
		"useprioritycharging.Request": testutil.Build(
			sample.UsePriorityChargingRequest,
			testutil.NoError(useprioritycharging.NewRequest),
		),
		"useprioritycharging.Response": testutil.Build(
			sample.UsePriorityChargingResponse,
			useprioritycharging.NewResponse,
		),
		"vatnumbervalidation.Request": testutil.Build(
			sample.VatNumberValidationRequest,
			vatnumbervalidation.NewRequest,
		),
		"vatnumbervalidation.Response": testutil.Build(
			sample.VatNumberValidationResponse,
			vatnumbervalidation.NewResponse,
		),
	}

	for name, build := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			testutil.RequireNoError(t, build())
		})
	}
}
