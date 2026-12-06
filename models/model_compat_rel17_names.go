// Hand-written file kept by hack/oss-overlay/keep.txt. Not generated.
//
// Deprecated aliases for exported names of the Rel-17 models that the Rel-19
// regeneration renamed without changing the value sent on the wire. They keep
// code written against the Rel-17 models compiling. Names whose value changed
// (for example the RuleOperation values with a space, TS 29.512 §5.6.3.11) are
// deliberately not aliased: that code has to be reviewed.

package models

// Rel-19 added SHARED_DATA_CHANGED (TS 29.510 §6.1.6.3.6), so "NF_" is no
// longer a common prefix of the values and stays in the constant names.
const (
	// Deprecated: use Nrf_NFMgmt_NotificationEventType_NF_REGISTERED.
	Nrf_NFMgmt_NotificationEventType_REGISTERED = Nrf_NFMgmt_NotificationEventType_NF_REGISTERED
	// Deprecated: use Nrf_NFMgmt_NotificationEventType_NF_DEREGISTERED.
	Nrf_NFMgmt_NotificationEventType_DEREGISTERED = Nrf_NFMgmt_NotificationEventType_NF_DEREGISTERED
	// Deprecated: use Nrf_NFMgmt_NotificationEventType_NF_PROFILE_CHANGED.
	Nrf_NFMgmt_NotificationEventType_PROFILE_CHANGED = Nrf_NFMgmt_NotificationEventType_NF_PROFILE_CHANGED
)

// Rel-19 added the BC_TRA_* values, so "MBS_SES_" is no longer a common prefix.
const (
	// Deprecated: use Amf_MBSBrd_NgapIeType_MBS_SES_REQ.
	Amf_MBSBrd_NgapIeType_REQ = Amf_MBSBrd_NgapIeType_MBS_SES_REQ
	// Deprecated: use Amf_MBSBrd_NgapIeType_MBS_SES_RSP.
	Amf_MBSBrd_NgapIeType_RSP = Amf_MBSBrd_NgapIeType_MBS_SES_RSP
	// Deprecated: use Amf_MBSBrd_NgapIeType_MBS_SES_FAIL.
	Amf_MBSBrd_NgapIeType_FAIL = Amf_MBSBrd_NgapIeType_MBS_SES_FAIL
	// Deprecated: use Amf_MBSBrd_NgapIeType_MBS_SES_REL_RSP.
	Amf_MBSBrd_NgapIeType_REL_RSP = Amf_MBSBrd_NgapIeType_MBS_SES_REL_RSP
)

// Rel-19 added AF_REQUESTED_QOS and AF_PROVISION_N3GPP_DEV_ID_INFO, so "AF_"
// became a common prefix and was dropped from the constant names.
const (
	// Deprecated: use Udm_SSAU_ServiceType_GUIDANCE_FOR_URSP.
	Udm_SSAU_ServiceType_AF_GUIDANCE_FOR_URSP = Udm_SSAU_ServiceType_GUIDANCE_FOR_URSP
)

// Types that the Rel-19 generation merged or renamed; the values are unchanged.
type (
	// Deprecated: use Udr_DR_SmsSupport.
	Amf_Comm_SmsSupport = Udr_DR_SmsSupport
	// Deprecated: use Chf_ConvCharging_RadioResourcesIndicator.
	Chf_ConvCharging_RadioResourcesId = Chf_ConvCharging_RadioResourcesIndicator
	// Deprecated: use Udr_DR_ProvisionedDataSetName (TS 29.505 renamed DataSetName;
	// Rel-19 keeps all Rel-17 values and adds new ones).
	Udr_DR_DataSetName = Udr_DR_ProvisionedDataSetName
)

const (
	// Deprecated: use Udr_DR_SmsSupport_3_GPP.
	Amf_Comm_SmsSupport_3_GPP = Udr_DR_SmsSupport_3_GPP
	// Deprecated: use Udr_DR_SmsSupport_NON_3_GPP.
	Amf_Comm_SmsSupport_NON_3_GPP = Udr_DR_SmsSupport_NON_3_GPP
	// Deprecated: use Udr_DR_SmsSupport_BOTH.
	Amf_Comm_SmsSupport_BOTH = Udr_DR_SmsSupport_BOTH
	// Deprecated: use Udr_DR_SmsSupport_NONE.
	Amf_Comm_SmsSupport_NONE = Udr_DR_SmsSupport_NONE
	// Deprecated: use Chf_ConvCharging_RadioResourcesIndicator_OPERATOR_PROVIDED.
	Chf_ConvCharging_RadioResourcesId_OPERATOR_PROVIDED = Chf_ConvCharging_RadioResourcesIndicator_OPERATOR_PROVIDED
	// Deprecated: use Chf_ConvCharging_RadioResourcesIndicator_CONFIGURED.
	Chf_ConvCharging_RadioResourcesId_CONFIGURED = Chf_ConvCharging_RadioResourcesIndicator_CONFIGURED
)

// Constants of Udr_DR_DataSetName, now Udr_DR_ProvisionedDataSetName with the same values.
const (
	// Deprecated: use Udr_DR_ProvisionedDataSetName_AM.
	Udr_DR_DataSetName_AM = Udr_DR_ProvisionedDataSetName_AM
	// Deprecated: use Udr_DR_ProvisionedDataSetName_EE_PROF.
	Udr_DR_DataSetName_EE_PROF = Udr_DR_ProvisionedDataSetName_EE_PROF
	// Deprecated: use Udr_DR_ProvisionedDataSetName_LCS_BCA.
	Udr_DR_DataSetName_LCS_BCA = Udr_DR_ProvisionedDataSetName_LCS_BCA
	// Deprecated: use Udr_DR_ProvisionedDataSetName_LCS_MO.
	Udr_DR_DataSetName_LCS_MO = Udr_DR_ProvisionedDataSetName_LCS_MO
	// Deprecated: use Udr_DR_ProvisionedDataSetName_LCS_PRIVACY.
	Udr_DR_DataSetName_LCS_PRIVACY = Udr_DR_ProvisionedDataSetName_LCS_PRIVACY
	// Deprecated: use Udr_DR_ProvisionedDataSetName_MBS.
	Udr_DR_DataSetName_MBS = Udr_DR_ProvisionedDataSetName_MBS
	// Deprecated: use Udr_DR_ProvisionedDataSetName_NIDD_AUTH.
	Udr_DR_DataSetName_NIDD_AUTH = Udr_DR_ProvisionedDataSetName_NIDD_AUTH
	// Deprecated: use Udr_DR_ProvisionedDataSetName_ODB.
	Udr_DR_DataSetName_ODB = Udr_DR_ProvisionedDataSetName_ODB
	// Deprecated: use Udr_DR_ProvisionedDataSetName_PP_PROF.
	Udr_DR_DataSetName_PP_PROF = Udr_DR_ProvisionedDataSetName_PP_PROF
	// Deprecated: use Udr_DR_ProvisionedDataSetName_PROSE.
	Udr_DR_DataSetName_PROSE = Udr_DR_ProvisionedDataSetName_PROSE
	// Deprecated: use Udr_DR_ProvisionedDataSetName_SM.
	Udr_DR_DataSetName_SM = Udr_DR_ProvisionedDataSetName_SM
	// Deprecated: use Udr_DR_ProvisionedDataSetName_SMF_SEL.
	Udr_DR_DataSetName_SMF_SEL = Udr_DR_ProvisionedDataSetName_SMF_SEL
	// Deprecated: use Udr_DR_ProvisionedDataSetName_SMS_MNG.
	Udr_DR_DataSetName_SMS_MNG = Udr_DR_ProvisionedDataSetName_SMS_MNG
	// Deprecated: use Udr_DR_ProvisionedDataSetName_SMS_SUB.
	Udr_DR_DataSetName_SMS_SUB = Udr_DR_ProvisionedDataSetName_SMS_SUB
	// Deprecated: use Udr_DR_ProvisionedDataSetName_TRACE.
	Udr_DR_DataSetName_TRACE = Udr_DR_ProvisionedDataSetName_TRACE
	// Deprecated: use Udr_DR_ProvisionedDataSetName_USER_CONSENT.
	Udr_DR_DataSetName_USER_CONSENT = Udr_DR_ProvisionedDataSetName_USER_CONSENT
	// Deprecated: use Udr_DR_ProvisionedDataSetName_V2_X.
	Udr_DR_DataSetName_V2_X = Udr_DR_ProvisionedDataSetName_V2_X
)
