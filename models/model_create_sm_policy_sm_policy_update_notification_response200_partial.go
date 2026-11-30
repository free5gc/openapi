// Hand-written, not generated: kept across regeneration by hack/oss-overlay.
// hack/oss-overlay also adds the PartialSuccessReports field to the generated struct.
//
// The "200 OK" response to an SM policy update notification is either a UeCampingRep or an array of
// PartialSuccessReport (3GPP TS 29.512, clause 4.2.3.2 and table 5.5.2.2-2). A UeCampingRep is
// decoded into the fields of the UeCampingRep, an array into PartialSuccessReports.

package models

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

// MarshalJSON encodes the array of PartialSuccessReport when there is at least one report, the
// UeCampingRep otherwise: an empty array is not a valid response (minItems: 1).
func (o CreateSMPolicySmPolicyUpdateNotificationResponse200) MarshalJSON() ([]byte, error) {
	if len(o.PartialSuccessReports) > 0 {
		if err := validatePartialSuccessReports(o.PartialSuccessReports); err != nil {
			return nil, err
		}
		return json.Marshal(o.PartialSuccessReports)
	}
	type ueCampingRep CreateSMPolicySmPolicyUpdateNotificationResponse200
	return json.Marshal(ueCampingRep(o))
}

func (o *CreateSMPolicySmPolicyUpdateNotificationResponse200) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return errors.New("empty SM policy update notification response")
	}
	switch data[0] {
	case '[':
		var reports []Pcf_SMPolCtrl_PartialSuccessReport
		if err := json.Unmarshal(data, &reports); err != nil {
			return err
		}
		if err := validatePartialSuccessReports(reports); err != nil {
			return err
		}
		*o = CreateSMPolicySmPolicyUpdateNotificationResponse200{PartialSuccessReports: reports}
		return nil
	case 'n':
		// null
		return nil
	default:
		type ueCampingRep CreateSMPolicySmPolicyUpdateNotificationResponse200
		var rep ueCampingRep
		if err := json.Unmarshal(data, &rep); err != nil {
			return err
		}
		*o = CreateSMPolicySmPolicyUpdateNotificationResponse200(rep)
		return nil
	}
}

// validatePartialSuccessReports checks that the array has at least one report (minItems: 1) and
// that each report has its mandatory attributes (3GPP TS 29.512 clause 5.6.2.33, and the RuleReport
// and SessionRuleReport types it contains): an element such as {} or null is decoded into a zero
// value and is not a report.
func validatePartialSuccessReports(reports []Pcf_SMPolCtrl_PartialSuccessReport) error {
	if len(reports) == 0 {
		return errors.New("empty array of PartialSuccessReport")
	}
	for i, report := range reports {
		if report.FailureCause == "" {
			return fmt.Errorf("PartialSuccessReport[%d]: missing failureCause", i)
		}
		for j, ruleReport := range report.RuleReports {
			if len(ruleReport.PccRuleIds) == 0 || ruleReport.RuleStatus == "" {
				return fmt.Errorf("PartialSuccessReport[%d].ruleReports[%d]: missing pccRuleIds or ruleStatus", i, j)
			}
		}
		for j, sessRuleReport := range report.SessRuleReports {
			if len(sessRuleReport.RuleIds) == 0 || sessRuleReport.RuleStatus == "" {
				return fmt.Errorf("PartialSuccessReport[%d].sessRuleReports[%d]: missing ruleIds or ruleStatus", i, j)
			}
		}
	}
	return nil
}
