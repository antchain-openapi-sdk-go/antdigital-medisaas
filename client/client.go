// This file is auto-generated, don't edit it. Thanks.
package client

import (
	rpcutil "github.com/alibabacloud-go/tea-rpc-utils/service"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	antchainutil "github.com/antchain-openapi-sdk-go/antchain-util/service"
)

// Description:
//
// Model for initing client
type Config struct {
	// accesskey id
	AccessKeyId *string `json:"accessKeyId,omitempty" xml:"accessKeyId,omitempty"`
	// accesskey secret
	AccessKeySecret *string `json:"accessKeySecret,omitempty" xml:"accessKeySecret,omitempty"`
	// security token
	SecurityToken *string `json:"securityToken,omitempty" xml:"securityToken,omitempty"`
	// http protocol
	//
	// example:
	//
	// http
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// read timeout
	//
	// example:
	//
	// 10
	ReadTimeout *int `json:"readTimeout,omitempty" xml:"readTimeout,omitempty"`
	// connect timeout
	//
	// example:
	//
	// 10
	ConnectTimeout *int `json:"connectTimeout,omitempty" xml:"connectTimeout,omitempty"`
	// http proxy
	//
	// example:
	//
	// http://localhost
	HttpProxy *string `json:"httpProxy,omitempty" xml:"httpProxy,omitempty"`
	// https proxy
	//
	// example:
	//
	// https://localhost
	HttpsProxy *string `json:"httpsProxy,omitempty" xml:"httpsProxy,omitempty"`
	// endpoint
	//
	// example:
	//
	// cs.aliyuncs.com
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// proxy white list
	//
	// example:
	//
	// http://localhost
	NoProxy *string `json:"noProxy,omitempty" xml:"noProxy,omitempty"`
	// max idle conns
	//
	// example:
	//
	// 3
	MaxIdleConns *int `json:"maxIdleConns,omitempty" xml:"maxIdleConns,omitempty"`
	// user agent
	//
	// example:
	//
	// Alibabacloud/1
	UserAgent *string `json:"userAgent,omitempty" xml:"userAgent,omitempty"`
	// socks5 proxy
	Socks5Proxy *string `json:"socks5Proxy,omitempty" xml:"socks5Proxy,omitempty"`
	// socks5 network
	//
	// example:
	//
	// TCP
	Socks5NetWork *string `json:"socks5NetWork,omitempty" xml:"socks5NetWork,omitempty"`
	// 长链接最大空闲时长
	MaxIdleTimeMillis *int `json:"maxIdleTimeMillis,omitempty" xml:"maxIdleTimeMillis,omitempty"`
	// 长链接最大连接时长
	KeepAliveDurationMillis *int `json:"keepAliveDurationMillis,omitempty" xml:"keepAliveDurationMillis,omitempty"`
	// 最大连接数（长链接最大总数）
	MaxRequests *int `json:"maxRequests,omitempty" xml:"maxRequests,omitempty"`
	// 每个目标主机的最大连接数（分主机域名的长链接最大总数
	MaxRequestsPerHost *int `json:"maxRequestsPerHost,omitempty" xml:"maxRequestsPerHost,omitempty"`
}

func (s Config) String() string {
	return tea.Prettify(s)
}

func (s Config) GoString() string {
	return s.String()
}

func (s *Config) SetAccessKeyId(v string) *Config {
	s.AccessKeyId = &v
	return s
}

func (s *Config) SetAccessKeySecret(v string) *Config {
	s.AccessKeySecret = &v
	return s
}

func (s *Config) SetSecurityToken(v string) *Config {
	s.SecurityToken = &v
	return s
}

func (s *Config) SetProtocol(v string) *Config {
	s.Protocol = &v
	return s
}

func (s *Config) SetReadTimeout(v int) *Config {
	s.ReadTimeout = &v
	return s
}

func (s *Config) SetConnectTimeout(v int) *Config {
	s.ConnectTimeout = &v
	return s
}

func (s *Config) SetHttpProxy(v string) *Config {
	s.HttpProxy = &v
	return s
}

func (s *Config) SetHttpsProxy(v string) *Config {
	s.HttpsProxy = &v
	return s
}

func (s *Config) SetEndpoint(v string) *Config {
	s.Endpoint = &v
	return s
}

func (s *Config) SetNoProxy(v string) *Config {
	s.NoProxy = &v
	return s
}

func (s *Config) SetMaxIdleConns(v int) *Config {
	s.MaxIdleConns = &v
	return s
}

func (s *Config) SetUserAgent(v string) *Config {
	s.UserAgent = &v
	return s
}

func (s *Config) SetSocks5Proxy(v string) *Config {
	s.Socks5Proxy = &v
	return s
}

func (s *Config) SetSocks5NetWork(v string) *Config {
	s.Socks5NetWork = &v
	return s
}

func (s *Config) SetMaxIdleTimeMillis(v int) *Config {
	s.MaxIdleTimeMillis = &v
	return s
}

func (s *Config) SetKeepAliveDurationMillis(v int) *Config {
	s.KeepAliveDurationMillis = &v
	return s
}

func (s *Config) SetMaxRequests(v int) *Config {
	s.MaxRequests = &v
	return s
}

func (s *Config) SetMaxRequestsPerHost(v int) *Config {
	s.MaxRequestsPerHost = &v
	return s
}

// 拒绝明细列表（仅 rejected > 0 时返回）
type Errors struct {
	// 在 dataList 中的位置（0-based），方便定位是哪条数据出了问题
	// example:
	//
	// 1
	Index *int64 `json:"index,omitempty" xml:"index,omitempty" require:"true"`
	// 被拒绝数据的 dataId
	// example:
	//
	// xxx
	Dataid *string `json:"dataid,omitempty" xml:"dataid,omitempty" require:"true"`
	// 拒绝原因
	// example:
	//
	// xxx
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty" require:"true"`
}

func (s Errors) String() string {
	return tea.Prettify(s)
}

func (s Errors) GoString() string {
	return s.String()
}

func (s *Errors) SetIndex(v int64) *Errors {
	s.Index = &v
	return s
}

func (s *Errors) SetDataid(v string) *Errors {
	s.Dataid = &v
	return s
}

func (s *Errors) SetReason(v string) *Errors {
	s.Reason = &v
	return s
}

type QueryAntdigitalIntellidoctorHealthreportReportRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 用户ID
	UserId *string `json:"user_id,omitempty" xml:"user_id,omitempty" require:"true"`
	// 客户侧租户 Code
	CustomCode *string `json:"custom_code,omitempty" xml:"custom_code,omitempty" require:"true"`
	// 报告日期，report_type为daily:20260824;weekly:202617;monthly:202608;yearly:2026
	ReportDate *string `json:"report_date,omitempty" xml:"report_date,omitempty" require:"true"`
	// 报告类型,日/周/月/年报:daily / weekly / monthly / yearly
	ReportType *string `json:"report_type,omitempty" xml:"report_type,omitempty" require:"true"`
	// 设备ID
	DeviceId *string `json:"device_id,omitempty" xml:"device_id,omitempty"`
}

func (s QueryAntdigitalIntellidoctorHealthreportReportRequest) String() string {
	return tea.Prettify(s)
}

func (s QueryAntdigitalIntellidoctorHealthreportReportRequest) GoString() string {
	return s.String()
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetAuthToken(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.AuthToken = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetProductInstanceId(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetUserId(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.UserId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetCustomCode(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.CustomCode = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetReportDate(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.ReportDate = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetReportType(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.ReportType = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportRequest) SetDeviceId(v string) *QueryAntdigitalIntellidoctorHealthreportReportRequest {
	s.DeviceId = &v
	return s
}

type QueryAntdigitalIntellidoctorHealthreportReportResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 响应状态
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// 响应码
	Code *int64 `json:"code,omitempty" xml:"code,omitempty"`
}

func (s QueryAntdigitalIntellidoctorHealthreportReportResponse) String() string {
	return tea.Prettify(s)
}

func (s QueryAntdigitalIntellidoctorHealthreportReportResponse) GoString() string {
	return s.String()
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportResponse) SetReqMsgId(v string) *QueryAntdigitalIntellidoctorHealthreportReportResponse {
	s.ReqMsgId = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportResponse) SetResultCode(v string) *QueryAntdigitalIntellidoctorHealthreportReportResponse {
	s.ResultCode = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportResponse) SetResultMsg(v string) *QueryAntdigitalIntellidoctorHealthreportReportResponse {
	s.ResultMsg = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportResponse) SetSuccess(v bool) *QueryAntdigitalIntellidoctorHealthreportReportResponse {
	s.Success = &v
	return s
}

func (s *QueryAntdigitalIntellidoctorHealthreportReportResponse) SetCode(v int64) *QueryAntdigitalIntellidoctorHealthreportReportResponse {
	s.Code = &v
	return s
}

type ImportAntdigitalIntellidoctorHealthReportRequest struct {
	// OAuth模式下的授权token
	AuthToken         *string `json:"auth_token,omitempty" xml:"auth_token,omitempty"`
	ProductInstanceId *string `json:"product_instance_id,omitempty" xml:"product_instance_id,omitempty"`
	// 租户Code
	Customcode *string `json:"customcode,omitempty" xml:"customcode,omitempty" require:"true"`
	// 终端用户ID
	Userid *string `json:"userid,omitempty" xml:"userid,omitempty" require:"true"`
	// 物模型数据列表，JSON 数组字符串
	Datalist *string `json:"datalist,omitempty" xml:"datalist,omitempty" require:"true"`
}

func (s ImportAntdigitalIntellidoctorHealthReportRequest) String() string {
	return tea.Prettify(s)
}

func (s ImportAntdigitalIntellidoctorHealthReportRequest) GoString() string {
	return s.String()
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetAuthToken(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.AuthToken = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetProductInstanceId(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.ProductInstanceId = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetCustomcode(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.Customcode = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetUserid(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.Userid = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportRequest) SetDatalist(v string) *ImportAntdigitalIntellidoctorHealthReportRequest {
	s.Datalist = &v
	return s
}

type ImportAntdigitalIntellidoctorHealthReportResponse struct {
	// 请求唯一ID，用于链路跟踪和问题排查
	ReqMsgId *string `json:"req_msg_id,omitempty" xml:"req_msg_id,omitempty"`
	// 结果码，一般OK表示调用成功
	ResultCode *string `json:"result_code,omitempty" xml:"result_code,omitempty"`
	// 异常信息的文本描述
	ResultMsg *string `json:"result_msg,omitempty" xml:"result_msg,omitempty"`
	// 成功接收入库的数据条数
	Accepted *int64 `json:"accepted,omitempty" xml:"accepted,omitempty"`
	// 校验不通过被拒绝条数
	Rejected *int64 `json:"rejected,omitempty" xml:"rejected,omitempty"`
	// 拒绝明细列表（仅 rejected > 0 时返回）
	Errors *string `json:"errors,omitempty" xml:"errors,omitempty"`
}

func (s ImportAntdigitalIntellidoctorHealthReportResponse) String() string {
	return tea.Prettify(s)
}

func (s ImportAntdigitalIntellidoctorHealthReportResponse) GoString() string {
	return s.String()
}

func (s *ImportAntdigitalIntellidoctorHealthReportResponse) SetReqMsgId(v string) *ImportAntdigitalIntellidoctorHealthReportResponse {
	s.ReqMsgId = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportResponse) SetResultCode(v string) *ImportAntdigitalIntellidoctorHealthReportResponse {
	s.ResultCode = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportResponse) SetResultMsg(v string) *ImportAntdigitalIntellidoctorHealthReportResponse {
	s.ResultMsg = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportResponse) SetAccepted(v int64) *ImportAntdigitalIntellidoctorHealthReportResponse {
	s.Accepted = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportResponse) SetRejected(v int64) *ImportAntdigitalIntellidoctorHealthReportResponse {
	s.Rejected = &v
	return s
}

func (s *ImportAntdigitalIntellidoctorHealthReportResponse) SetErrors(v string) *ImportAntdigitalIntellidoctorHealthReportResponse {
	s.Errors = &v
	return s
}

type Client struct {
	Endpoint                *string
	RegionId                *string
	AccessKeyId             *string
	AccessKeySecret         *string
	Protocol                *string
	UserAgent               *string
	ReadTimeout             *int
	ConnectTimeout          *int
	HttpProxy               *string
	HttpsProxy              *string
	Socks5Proxy             *string
	Socks5NetWork           *string
	NoProxy                 *string
	MaxIdleConns            *int
	SecurityToken           *string
	MaxIdleTimeMillis       *int
	KeepAliveDurationMillis *int
	MaxRequests             *int
	MaxRequestsPerHost      *int
}

// Description:
//
// # Init client with Config
//
// @param config - config contains the necessary information to create a client
func NewClient(config *Config) (*Client, error) {
	client := new(Client)
	err := client.Init(config)
	return client, err
}

func (client *Client) Init(config *Config) (_err error) {
	if tea.BoolValue(util.IsUnset(config)) {
		_err = tea.NewSDKError(map[string]interface{}{
			"code":    "ParameterMissing",
			"message": "'config' can not be unset",
		})
		return _err
	}

	client.AccessKeyId = config.AccessKeyId
	client.AccessKeySecret = config.AccessKeySecret
	client.SecurityToken = config.SecurityToken
	client.Endpoint = config.Endpoint
	client.Protocol = config.Protocol
	client.UserAgent = config.UserAgent
	client.ReadTimeout = util.DefaultNumber(config.ReadTimeout, tea.Int(20000))
	client.ConnectTimeout = util.DefaultNumber(config.ConnectTimeout, tea.Int(20000))
	client.HttpProxy = config.HttpProxy
	client.HttpsProxy = config.HttpsProxy
	client.NoProxy = config.NoProxy
	client.Socks5Proxy = config.Socks5Proxy
	client.Socks5NetWork = config.Socks5NetWork
	client.MaxIdleConns = util.DefaultNumber(config.MaxIdleConns, tea.Int(60000))
	client.MaxIdleTimeMillis = util.DefaultNumber(config.MaxIdleTimeMillis, tea.Int(5))
	client.KeepAliveDurationMillis = util.DefaultNumber(config.KeepAliveDurationMillis, tea.Int(5000))
	client.MaxRequests = util.DefaultNumber(config.MaxRequests, tea.Int(100))
	client.MaxRequestsPerHost = util.DefaultNumber(config.MaxRequestsPerHost, tea.Int(100))
	return nil
}

// Description:
//
// # Encapsulate the request and invoke the network
//
// @param action - api name
//
// @param protocol - http or https
//
// @param method - e.g. GET
//
// @param pathname - pathname of every api
//
// @param request - which contains request params
//
// @param runtime - which controls some details of call api, such as retry times
//
// @return the response
func (client *Client) DoRequest(version *string, action *string, protocol *string, method *string, pathname *string, request map[string]interface{}, headers map[string]*string, runtime *util.RuntimeOptions) (_result map[string]interface{}, _err error) {
	_err = tea.Validate(runtime)
	if _err != nil {
		return _result, _err
	}
	_runtime := map[string]interface{}{
		"timeouted":          "retry",
		"readTimeout":        tea.IntValue(util.DefaultNumber(runtime.ReadTimeout, client.ReadTimeout)),
		"connectTimeout":     tea.IntValue(util.DefaultNumber(runtime.ConnectTimeout, client.ConnectTimeout)),
		"httpProxy":          tea.StringValue(util.DefaultString(runtime.HttpProxy, client.HttpProxy)),
		"httpsProxy":         tea.StringValue(util.DefaultString(runtime.HttpsProxy, client.HttpsProxy)),
		"noProxy":            tea.StringValue(util.DefaultString(runtime.NoProxy, client.NoProxy)),
		"maxIdleConns":       tea.IntValue(util.DefaultNumber(runtime.MaxIdleConns, client.MaxIdleConns)),
		"maxIdleTimeMillis":  tea.IntValue(client.MaxIdleTimeMillis),
		"keepAliveDuration":  tea.IntValue(client.KeepAliveDurationMillis),
		"maxRequests":        tea.IntValue(client.MaxRequests),
		"maxRequestsPerHost": tea.IntValue(client.MaxRequestsPerHost),
		"retry": map[string]interface{}{
			"retryable":   tea.BoolValue(runtime.Autoretry),
			"maxAttempts": tea.IntValue(util.DefaultNumber(runtime.MaxAttempts, tea.Int(3))),
		},
		"backoff": map[string]interface{}{
			"policy": tea.StringValue(util.DefaultString(runtime.BackoffPolicy, tea.String("no"))),
			"period": tea.IntValue(util.DefaultNumber(runtime.BackoffPeriod, tea.Int(1))),
		},
		"ignoreSSL": tea.BoolValue(runtime.IgnoreSSL),
	}

	_resp := make(map[string]interface{})
	for _retryTimes := 0; tea.BoolValue(tea.AllowRetry(_runtime["retry"], tea.Int(_retryTimes))); _retryTimes++ {
		if _retryTimes > 0 {
			_backoffTime := tea.GetBackoffTime(_runtime["backoff"], tea.Int(_retryTimes))
			if tea.IntValue(_backoffTime) > 0 {
				tea.Sleep(_backoffTime)
			}
		}

		_resp, _err = func() (map[string]interface{}, error) {
			request_ := tea.NewRequest()
			request_.Protocol = util.DefaultString(client.Protocol, protocol)
			request_.Method = method
			request_.Pathname = pathname
			request_.Query = map[string]*string{
				"method":           action,
				"version":          version,
				"sign_type":        tea.String("HmacSHA1"),
				"req_time":         antchainutil.GetTimestamp(),
				"req_msg_id":       antchainutil.GetNonce(),
				"access_key":       client.AccessKeyId,
				"base_sdk_version": tea.String("TeaSDK-2.0"),
				"sdk_version":      tea.String("1.2.2"),
				"_prod_code":       tea.String("MEDISAAS"),
				"_prod_channel":    tea.String("default"),
			}
			if !tea.BoolValue(util.Empty(client.SecurityToken)) {
				request_.Query["security_token"] = client.SecurityToken
			}

			request_.Headers = tea.Merge(map[string]*string{
				"host":       util.DefaultString(client.Endpoint, tea.String("openapi.antchain.antgroup.com")),
				"user-agent": util.GetUserAgent(client.UserAgent),
			}, headers)
			tmp := util.AnyifyMapValue(rpcutil.Query(request))
			request_.Body = tea.ToReader(util.ToFormString(tmp))
			request_.Headers["content-type"] = tea.String("application/x-www-form-urlencoded")
			signedParam := tea.Merge(request_.Query,
				rpcutil.Query(request))
			request_.Query["sign"] = antchainutil.GetSignature(signedParam, client.AccessKeySecret)
			response_, _err := tea.DoRequest(request_, _runtime)
			if _err != nil {
				return _result, _err
			}
			raw, _err := util.ReadAsString(response_.Body)
			if _err != nil {
				return _result, _err
			}

			obj := util.ParseJSON(raw)
			res, _err := util.AssertAsMap(obj)
			if _err != nil {
				return _result, _err
			}

			resp, _err := util.AssertAsMap(res["response"])
			if _err != nil {
				return _result, _err
			}

			if tea.BoolValue(antchainutil.HasError(raw, client.AccessKeySecret)) {
				_err = tea.NewSDKError(map[string]interface{}{
					"message": resp["result_msg"],
					"data":    resp,
					"code":    resp["result_code"],
				})
				return _result, _err
			}

			_result = resp
			return _result, _err
		}()
		if !tea.BoolValue(tea.Retryable(_err)) {
			break
		}
	}

	return _resp, _err
}

// Description:
//
// Description: 健康报告查询接口
//
// Summary: 健康报告查询接口
func (client *Client) QueryAntdigitalIntellidoctorHealthreportReport(request *QueryAntdigitalIntellidoctorHealthreportReportRequest) (_result *QueryAntdigitalIntellidoctorHealthreportReportResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryAntdigitalIntellidoctorHealthreportReportResponse{}
	_body, _err := client.QueryAntdigitalIntellidoctorHealthreportReportEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 健康报告查询接口
//
// Summary: 健康报告查询接口
func (client *Client) QueryAntdigitalIntellidoctorHealthreportReportEx(request *QueryAntdigitalIntellidoctorHealthreportReportRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *QueryAntdigitalIntellidoctorHealthreportReportResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &QueryAntdigitalIntellidoctorHealthreportReportResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.intellidoctor.healthreport.report.query"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}

// Description:
//
// Description: 健康报告采集接口
//
// Summary: 健康报告采集接口
func (client *Client) ImportAntdigitalIntellidoctorHealthReport(request *ImportAntdigitalIntellidoctorHealthReportRequest) (_result *ImportAntdigitalIntellidoctorHealthReportResponse, _err error) {
	runtime := &util.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ImportAntdigitalIntellidoctorHealthReportResponse{}
	_body, _err := client.ImportAntdigitalIntellidoctorHealthReportEx(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Description:
//
// Description: 健康报告采集接口
//
// Summary: 健康报告采集接口
func (client *Client) ImportAntdigitalIntellidoctorHealthReportEx(request *ImportAntdigitalIntellidoctorHealthReportRequest, headers map[string]*string, runtime *util.RuntimeOptions) (_result *ImportAntdigitalIntellidoctorHealthReportResponse, _err error) {
	_err = util.ValidateModel(request)
	if _err != nil {
		return _result, _err
	}
	_result = &ImportAntdigitalIntellidoctorHealthReportResponse{}
	_body, _err := client.DoRequest(tea.String("1.0"), tea.String("antdigital.intellidoctor.health.report.import"), tea.String("HTTPS"), tea.String("POST"), tea.String("/gateway.do"), tea.ToMap(request), headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = tea.Convert(_body, &_result)
	return _result, _err
}
