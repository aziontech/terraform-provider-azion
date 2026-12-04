package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/aziontech/azionapi-go-sdk/edgeapplications"
	"github.com/aziontech/azionapi-go-sdk/edgefunctionsinstance_edgefirewall"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func SliceStringTypeToList(slice []types.String) types.List {
	if len(slice) == 0 {
		return types.ListValueMust(types.StringType, nil)
	}
	strs := []attr.Value{}
	for _, value := range slice {
		strs = append(strs, value)
	}
	return types.ListValueMust(types.StringType, strs)
}

func SliceIntTypeToList(slice []types.Int64) types.List {
	if len(slice) == 0 {
		return types.ListValueMust(types.Int64Type, nil)
	}
	integers := []attr.Value{}
	for _, value := range slice {
		integers = append(integers, value)
	}
	return types.ListValueMust(types.Int64Type, integers)
}

func SliceStringTypeToSet(slice []types.String) types.Set {
	if len(slice) == 0 {
		return types.SetNull(types.StringType)
	}
	strings := []attr.Value{}
	for _, value := range slice {
		strings = append(strings, value)
	}
	return types.SetValueMust(types.StringType, strings)
}

func SliceStringTypeToSetOrNull(slice []types.String) types.Set {
	if len(slice) == 0 {
		return types.SetValueMust(types.StringType, nil)
	}
	strings := []attr.Value{}
	for _, value := range slice {
		strings = append(strings, value)
	}
	return types.SetValueMust(types.StringType, strings)
}

func ConvertStringToInterface(jsonArgs string) (interface{}, error) {
	var data map[string]interface{}
	err := json.Unmarshal([]byte(jsonArgs), &data)
	if err != nil {
		fmt.Println("Error:", err)
		return nil, err
	}
	return data, err
}

func UnmarshallJsonArgs(jsonArgs string) (edgeapplications.ApplicationCreateInstanceRequestArgs, error) {
	var data edgeapplications.ApplicationCreateInstanceRequestArgs
	args := make(map[string]interface{})
	err := json.Unmarshal([]byte(jsonArgs), &data)
	if err != nil {
		fmt.Println("Error:", err)
		data.MapmapOfStringAny = &args
		return data, nil
	}
	return data, nil
}

func UnmarshallJsonArgsFirewall(jsonArgs string) (edgefunctionsinstance_edgefirewall.EdgeFunctionsInstanceJsonArgs, error) {
	var data edgefunctionsinstance_edgefirewall.EdgeFunctionsInstanceJsonArgs
	args := make(map[string]interface{})
	err := json.Unmarshal([]byte(jsonArgs), &data)
	if err != nil {
		fmt.Println("Error:", err)
		data.MapmapOfStringAny = &args
		return data, nil
	}
	return data, nil
}

func ConvertInterfaceToString(jsonArgs interface{}) (string, error) {
	jsonArgsStr, err := json.Marshal(jsonArgs)
	if err != nil {
		fmt.Println("Error:", err)
		return "{}", nil
	}

	return string(jsonArgsStr), err
}

func ConvertInterfaceToFloat64List(listInt interface{}) []types.Float64 {
	iListInt := listInt.([]interface{})
	var integers []types.Float64
	for _, v := range iListInt {
		if _, ok := v.(float64); !ok {
			return nil
		}
		integers = append(integers, types.Float64Value(v.(float64)))
	}
	return integers
}

func ConvertFloat64ToInterface(sliceInt []types.Float64) (interface{}, error) {
	var integers []float64
	for _, v := range sliceInt {
		integers = append(integers, v.ValueFloat64())
	}
	return integers, nil
}

func AtoiNoError(strToConv string, resp *resource.ReadResponse) int32 {
	intReturn, err := strconv.ParseInt(strToConv, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Value Conversion error ",
			"Could not convert String to Int",
		)
		return 0
	}
	if intReturn > math.MaxInt32 || intReturn < math.MinInt32 {
		resp.Diagnostics.AddError(
			"Value Overflow error",
			"Converted value exceeds the range of int32",
		)
		return 0
	}
	return int32(intReturn)
}

// CheckInt64toInt32Security check parse direct int64 to int32.
func CheckInt64toInt32Security(n int64) (int32, error) {
	if n < math.MinInt32 || n > math.MaxInt32 {
		return 0, errors.New("Overflow")
	}
	return int32(n), nil
}

func ExceedsValidRange(resp any, vl any) {
	summary := "Error: value exceeds the valid range"
	detail := "n32 exceeds int32 limits"
	if vl != nil {
		detail = fmt.Sprintf("n32 %v exceeds int32 limits", vl)
	}
	switch v := resp.(type) {
	case *resource.DeleteResponse:
		v.Diagnostics.AddError(summary, detail)
		return
	case *resource.CreateResponse:
		v.Diagnostics.AddError(summary, detail)
		return
	case *resource.SchemaResponse:
		v.Diagnostics.AddError(summary, detail)
		return
	case *resource.UpdateResponse:
		v.Diagnostics.AddError(summary, detail)
		return
	case *resource.ConfigureResponse:
		v.Diagnostics.AddError(summary, detail)
		return
	case *resource.ModifyPlanResponse:
		v.Diagnostics.AddError(summary, detail)
		return
	case *resource.ImportStateResponse:
		v.Diagnostics.AddError(summary, detail)
		return
	case *resource.UpgradeStateResponse:
		v.Diagnostics.AddError(summary, detail)
		return
	}
}

const (
	// retryBaseDelay is the wait before the first retry.
	retryBaseDelay = 5 * time.Second
	// retryMaxDelay caps the wait between two retries.
	retryMaxDelay = 2 * time.Minute
)

// sleep is replaced in tests.
var sleep = time.Sleep

// IsRetryableResponse reports whether a response should be retried:
// 429 (Too Many Requests) or 502 (Bad Gateway).
func IsRetryableResponse(response *http.Response) bool {
	if response == nil {
		return false
	}
	return response.StatusCode == http.StatusTooManyRequests || response.StatusCode == http.StatusBadGateway
}

// retryDelay returns how long to wait before retry number attempt (counted from 0).
// The wait doubles after each retry, from retryBaseDelay up to retryMaxDelay.
// A Retry-After header longer than that wait is honored.
func retryDelay(response *http.Response, attempt int) time.Duration {
	delay := retryMaxDelay
	if attempt < 16 {
		delay = retryBaseDelay * time.Duration(1<<attempt)
		if delay > retryMaxDelay {
			delay = retryMaxDelay
		}
	}
	if response != nil {
		if num, err := strconv.Atoi(response.Header.Get("retry-after")); err == nil {
			if headerDelay := time.Duration(num+1) * time.Second; headerDelay > delay {
				delay = headerDelay
			}
		}
	}
	return delay
}

// RetryOn429 retries an API call while the response status is 429 or 502.
// There is no limit on the number of retries; the wait grows after each one.
// It stops at the first response that is not retryable, or at an error
// without a response (for example, a canceled context).
func RetryOn429[T any](apiCall func() (T, *http.Response, error)) (T, *http.Response, error) {
	for attempt := 0; ; attempt++ {
		result, response, err := apiCall()
		if !IsRetryableResponse(response) {
			return result, response, err
		}
		if response.Body != nil {
			_ = response.Body.Close()
		}
		sleep(retryDelay(response, attempt))
	}
}

// RetryOn429Delete retries a delete call while the response status is 429 or 502.
// There is no limit on the number of retries; the wait grows after each one.
func RetryOn429Delete(apiCall func() (*http.Response, error)) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		response, err := apiCall()
		if !IsRetryableResponse(response) {
			return response, err
		}
		if response.Body != nil {
			_ = response.Body.Close()
		}
		sleep(retryDelay(response, attempt))
	}
}
