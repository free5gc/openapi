package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateSMPolicySmPolicyUpdateNotificationResponse200JSON(t *testing.T) {
	partialSuccess := `[{"failureCause":"PCC_RULE_EVENT","ruleReports":[{"pccRuleIds":["PccRule-2"],` +
		`"ruleStatus":"INACTIVE","failureCode":"RES_ALLO_FAIL"}]}]`
	ueCampingRep := `{"ueTimeZone":"+08:00","netLocAccSupp":"LOC_NOT_SUPPORTED"}`

	tests := []struct {
		name  string
		input string
		want  CreateSMPolicySmPolicyUpdateNotificationResponse200
	}{
		{
			name:  "UeCampingRep",
			input: ueCampingRep,
			want: CreateSMPolicySmPolicyUpdateNotificationResponse200{
				UeTimeZone:    "+08:00",
				NetLocAccSupp: Pcf_SMPolCtrl_NetLocAccessSupport_LOC_NOT_SUPPORTED,
			},
		},
		{
			name:  "array of PartialSuccessReport",
			input: partialSuccess,
			want: CreateSMPolicySmPolicyUpdateNotificationResponse200{
				PartialSuccessReports: []Pcf_SMPolCtrl_PartialSuccessReport{{
					FailureCause: Pcf_SMPolCtrl_FailureCause_PCC_RULE_EVENT,
					RuleReports: []Pcf_SMPolCtrl_RuleReport{{
						PccRuleIds:  []string{"PccRule-2"},
						RuleStatus:  Pcf_SMPolCtrl_RuleStatus_INACTIVE,
						FailureCode: Pcf_SMPolCtrl_FailureCode_RES_ALLO_FAIL,
					}},
				}},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got CreateSMPolicySmPolicyUpdateNotificationResponse200
			require.NoError(t, json.Unmarshal([]byte(tc.input), &got))
			require.Equal(t, tc.want, got)

			encoded, err := json.Marshal(got)
			require.NoError(t, err)
			require.JSONEq(t, tc.input, string(encoded))
		})
	}
}

func TestCreateSMPolicySmPolicyUpdateNotificationResponse200InvalidJSON(t *testing.T) {
	for _, input := range []string{
		`[]`,
		`"UeCampingRep"`,
		`[{"ruleReports":{}}]`,
		// Elements decoded into zero values
		`[{}]`,
		`[null]`,
		// Missing mandatory attributes
		`[{"ruleReports":[{"pccRuleIds":["PccRule-2"],"ruleStatus":"INACTIVE"}]}]`,
		`[{"failureCause":"PCC_RULE_EVENT","ruleReports":[{}]}]`,
		`[{"failureCause":"PCC_RULE_EVENT","ruleReports":[{"pccRuleIds":["PccRule-2"]}]}]`,
		`[{"failureCause":"PCC_RULE_EVENT","ruleReports":[{"ruleStatus":"INACTIVE"}]}]`,
		`[{"failureCause":"RULE_PERMANENT_ERROR","sessRuleReports":[{"ruleStatus":"INACTIVE"}]}]`,
		`[{"failureCause":"RULE_PERMANENT_ERROR","sessRuleReports":[{"ruleIds":["SessRule-1"]}]}]`,
	} {
		var got CreateSMPolicySmPolicyUpdateNotificationResponse200
		require.Error(t, json.Unmarshal([]byte(input), &got), input)
	}
}

// An empty array is not a valid response (minItems: 1): it is encoded as the UeCampingRep, which
// decodes back, instead of an array that would be rejected.
func TestCreateSMPolicySmPolicyUpdateNotificationResponse200MarshalEmptyReports(t *testing.T) {
	response := CreateSMPolicySmPolicyUpdateNotificationResponse200{
		UeTimeZone:            "+08:00",
		PartialSuccessReports: []Pcf_SMPolCtrl_PartialSuccessReport{},
	}
	encoded, err := json.Marshal(response)
	require.NoError(t, err)
	require.JSONEq(t, `{"ueTimeZone":"+08:00"}`, string(encoded))

	var decoded CreateSMPolicySmPolicyUpdateNotificationResponse200
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	require.Equal(t, CreateSMPolicySmPolicyUpdateNotificationResponse200{UeTimeZone: "+08:00"}, decoded)
}

// Reports missing mandatory attributes are not encoded either.
func TestCreateSMPolicySmPolicyUpdateNotificationResponse200MarshalInvalidReports(t *testing.T) {
	for _, reports := range [][]Pcf_SMPolCtrl_PartialSuccessReport{
		{{}},
		{{FailureCause: Pcf_SMPolCtrl_FailureCause_PCC_RULE_EVENT, RuleReports: []Pcf_SMPolCtrl_RuleReport{{}}}},
	} {
		_, err := json.Marshal(CreateSMPolicySmPolicyUpdateNotificationResponse200{PartialSuccessReports: reports})
		require.Error(t, err)
	}
}
