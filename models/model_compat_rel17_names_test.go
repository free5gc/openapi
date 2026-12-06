package models

import "testing"

// The deprecated Rel-17 names must keep their Rel-17 wire values.
func TestCompatRel17Names(t *testing.T) {
	cases := []struct {
		got  string
		want string
	}{
		{string(Nrf_NFMgmt_NotificationEventType_REGISTERED), "NF_REGISTERED"},
		{string(Nrf_NFMgmt_NotificationEventType_DEREGISTERED), "NF_DEREGISTERED"},
		{string(Nrf_NFMgmt_NotificationEventType_PROFILE_CHANGED), "NF_PROFILE_CHANGED"},
		{string(Amf_MBSBrd_NgapIeType_REQ), "MBS_SES_REQ"},
		{string(Amf_MBSBrd_NgapIeType_RSP), "MBS_SES_RSP"},
		{string(Amf_MBSBrd_NgapIeType_FAIL), "MBS_SES_FAIL"},
		{string(Amf_MBSBrd_NgapIeType_REL_RSP), "MBS_SES_REL_RSP"},
		{string(Udm_SSAU_ServiceType_AF_GUIDANCE_FOR_URSP), "AF_GUIDANCE_FOR_URSP"},
		{string(Amf_Comm_SmsSupport_3_GPP), "3GPP"},
		{string(Amf_Comm_SmsSupport_NON_3_GPP), "NON_3GPP"},
		{string(Amf_Comm_SmsSupport_BOTH), "BOTH"},
		{string(Amf_Comm_SmsSupport_NONE), "NONE"},
		{string(Chf_ConvCharging_RadioResourcesId_OPERATOR_PROVIDED), "OPERATOR_PROVIDED"},
		{string(Chf_ConvCharging_RadioResourcesId_CONFIGURED), "CONFIGURED"},
		{string(Udr_DR_DataSetName_AM), "AM"},
		{string(Udr_DR_DataSetName_EE_PROF), "EE_PROF"},
		{string(Udr_DR_DataSetName_LCS_BCA), "LCS_BCA"},
		{string(Udr_DR_DataSetName_LCS_MO), "LCS_MO"},
		{string(Udr_DR_DataSetName_LCS_PRIVACY), "LCS_PRIVACY"},
		{string(Udr_DR_DataSetName_MBS), "MBS"},
		{string(Udr_DR_DataSetName_NIDD_AUTH), "NIDD_AUTH"},
		{string(Udr_DR_DataSetName_ODB), "ODB"},
		{string(Udr_DR_DataSetName_PP_PROF), "PP_PROF"},
		{string(Udr_DR_DataSetName_PROSE), "PROSE"},
		{string(Udr_DR_DataSetName_SM), "SM"},
		{string(Udr_DR_DataSetName_SMF_SEL), "SMF_SEL"},
		{string(Udr_DR_DataSetName_SMS_MNG), "SMS_MNG"},
		{string(Udr_DR_DataSetName_SMS_SUB), "SMS_SUB"},
		{string(Udr_DR_DataSetName_TRACE), "TRACE"},
		{string(Udr_DR_DataSetName_USER_CONSENT), "USER_CONSENT"},
		{string(Udr_DR_DataSetName_V2_X), "V2X"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
	var s Amf_Comm_SmsSupport = Udr_DR_SmsSupport_BOTH // type alias, not a new type
	_ = s
	var d Udr_DR_DataSetName = Udr_DR_ProvisionedDataSetName_TRACE
	_ = d
}
