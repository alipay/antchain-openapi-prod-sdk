<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\RESOLVESERVICE;

use AlibabaCloud\Tea\Utils\Utils;
use AlibabaCloud\Tea\Exception\TeaError;
use \Exception;
use AlibabaCloud\Tea\Exception\TeaUnableRetryError;
use AlibabaCloud\Tea\Tea;
use AlibabaCloud\Tea\Request;
use AntChain\Util\UtilClient;
use AlibabaCloud\Tea\RpcUtils\RpcUtils;

use AlibabaCloud\Tea\Utils\Utils\RuntimeOptions;
use AntChain\RESOLVESERVICE\Models\QueryCustomerOverdueRequest;
use AntChain\RESOLVESERVICE\Models\QueryCustomerOverdueResponse;
use AntChain\RESOLVESERVICE\Models\QueryCustomerRepaylinkRequest;
use AntChain\RESOLVESERVICE\Models\QueryCustomerRepaylinkResponse;
use AntChain\RESOLVESERVICE\Models\QueryCustomerWxleadlinkRequest;
use AntChain\RESOLVESERVICE\Models\QueryCustomerWxleadlinkResponse;
use AntChain\RESOLVESERVICE\Models\QueryCustomerTransartificialRequest;
use AntChain\RESOLVESERVICE\Models\QueryCustomerTransartificialResponse;
use AntChain\RESOLVESERVICE\Models\CallbackTaskCallresultRequest;
use AntChain\RESOLVESERVICE\Models\CallbackTaskCallresultResponse;
use AntChain\RESOLVESERVICE\Models\CallbackTaskSmsresultRequest;
use AntChain\RESOLVESERVICE\Models\CallbackTaskSmsresultResponse;
use AntChain\RESOLVESERVICE\Models\PushCustomerInternalmsgRequest;
use AntChain\RESOLVESERVICE\Models\PushCustomerInternalmsgResponse;
use AntChain\RESOLVESERVICE\Models\CallbackProviderRobotcallRequest;
use AntChain\RESOLVESERVICE\Models\CallbackProviderRobotcallResponse;
use AntChain\RESOLVESERVICE\Models\CallbackLvRobotcallRequest;
use AntChain\RESOLVESERVICE\Models\CallbackLvRobotcallResponse;
use AntChain\RESOLVESERVICE\Models\QueryCustomerOutcallRequest;
use AntChain\RESOLVESERVICE\Models\QueryCustomerOutcallResponse;

class Client {
    protected $_endpoint;

    protected $_regionId;

    protected $_accessKeyId;

    protected $_accessKeySecret;

    protected $_protocol;

    protected $_userAgent;

    protected $_readTimeout;

    protected $_connectTimeout;

    protected $_httpProxy;

    protected $_httpsProxy;

    protected $_socks5Proxy;

    protected $_socks5NetWork;

    protected $_noProxy;

    protected $_maxIdleConns;

    protected $_securityToken;

    protected $_maxIdleTimeMillis;

    protected $_keepAliveDurationMillis;

    protected $_maxRequests;

    protected $_maxRequestsPerHost;

    /**
     * Init client with Config
     * @param config config contains the necessary information to create a client
     */
    public function __construct($config){
        if (Utils::isUnset($config)) {
            throw new TeaError([
                "code" => "ParameterMissing",
                "message" => "'config' can not be unset"
            ]);
        }
        $this->_accessKeyId = $config->accessKeyId;
        $this->_accessKeySecret = $config->accessKeySecret;
        $this->_securityToken = $config->securityToken;
        $this->_endpoint = $config->endpoint;
        $this->_protocol = $config->protocol;
        $this->_userAgent = $config->userAgent;
        $this->_readTimeout = Utils::defaultNumber($config->readTimeout, 20000);
        $this->_connectTimeout = Utils::defaultNumber($config->connectTimeout, 20000);
        $this->_httpProxy = $config->httpProxy;
        $this->_httpsProxy = $config->httpsProxy;
        $this->_noProxy = $config->noProxy;
        $this->_socks5Proxy = $config->socks5Proxy;
        $this->_socks5NetWork = $config->socks5NetWork;
        $this->_maxIdleConns = Utils::defaultNumber($config->maxIdleConns, 60000);
        $this->_maxIdleTimeMillis = Utils::defaultNumber($config->maxIdleTimeMillis, 5);
        $this->_keepAliveDurationMillis = Utils::defaultNumber($config->keepAliveDurationMillis, 5000);
        $this->_maxRequests = Utils::defaultNumber($config->maxRequests, 100);
        $this->_maxRequestsPerHost = Utils::defaultNumber($config->maxRequestsPerHost, 100);
    }

    /**
     * Encapsulate the request and invoke the network
     * @param string $version
     * @param string $action api name
     * @param string $protocol http or https
     * @param string $method e.g. GET
     * @param string $pathname pathname of every api
     * @param mixed[] $request which contains request params
     * @param string[] $headers
     * @param RuntimeOptions $runtime which controls some details of call api, such as retry times
     * @return array the response
     * @throws TeaError
     * @throws Exception
     * @throws TeaUnableRetryError
     */
    public function doRequest($version, $action, $protocol, $method, $pathname, $request, $headers, $runtime){
        $runtime->validate();
        $_runtime = [
            "timeouted" => "retry",
            "readTimeout" => Utils::defaultNumber($runtime->readTimeout, $this->_readTimeout),
            "connectTimeout" => Utils::defaultNumber($runtime->connectTimeout, $this->_connectTimeout),
            "httpProxy" => Utils::defaultString($runtime->httpProxy, $this->_httpProxy),
            "httpsProxy" => Utils::defaultString($runtime->httpsProxy, $this->_httpsProxy),
            "noProxy" => Utils::defaultString($runtime->noProxy, $this->_noProxy),
            "maxIdleConns" => Utils::defaultNumber($runtime->maxIdleConns, $this->_maxIdleConns),
            "maxIdleTimeMillis" => $this->_maxIdleTimeMillis,
            "keepAliveDuration" => $this->_keepAliveDurationMillis,
            "maxRequests" => $this->_maxRequests,
            "maxRequestsPerHost" => $this->_maxRequestsPerHost,
            "retry" => [
                "retryable" => $runtime->autoretry,
                "maxAttempts" => Utils::defaultNumber($runtime->maxAttempts, 3)
            ],
            "backoff" => [
                "policy" => Utils::defaultString($runtime->backoffPolicy, "no"),
                "period" => Utils::defaultNumber($runtime->backoffPeriod, 1)
            ],
            "ignoreSSL" => $runtime->ignoreSSL,
            // 通话标签
        ];
        $_lastRequest = null;
        $_lastException = null;
        $_now = time();
        $_retryTimes = 0;
        while (Tea::allowRetry(@$_runtime["retry"], $_retryTimes, $_now)) {
            if ($_retryTimes > 0) {
                $_backoffTime = Tea::getBackoffTime(@$_runtime["backoff"], $_retryTimes);
                if ($_backoffTime > 0) {
                    Tea::sleep($_backoffTime);
                }
            }
            $_retryTimes = $_retryTimes + 1;
            try {
                $_request = new Request();
                $_request->protocol = Utils::defaultString($this->_protocol, $protocol);
                $_request->method = $method;
                $_request->pathname = $pathname;
                $_request->query = [
                    "method" => $action,
                    "version" => $version,
                    "sign_type" => "HmacSHA1",
                    "req_time" => UtilClient::getTimestamp(),
                    "req_msg_id" => UtilClient::getNonce(),
                    "access_key" => $this->_accessKeyId,
                    "base_sdk_version" => "TeaSDK-2.0",
                    "sdk_version" => "2.0.0",
                    "_prod_code" => "RESOLVESERVICE",
                    "_prod_channel" => "default"
                ];
                if (!Utils::empty_($this->_securityToken)) {
                    $_request->query["security_token"] = $this->_securityToken;
                }
                $_request->headers = Tea::merge([
                    "host" => Utils::defaultString($this->_endpoint, "openapi.antchain.antgroup.com"),
                    "user-agent" => Utils::getUserAgent($this->_userAgent)
                ], $headers);
                $tmp = Utils::anyifyMapValue(RpcUtils::query($request));
                $_request->body = Utils::toFormString($tmp);
                $_request->headers["content-type"] = "application/x-www-form-urlencoded";
                $signedParam = Tea::merge($_request->query, RpcUtils::query($request));
                $_request->query["sign"] = UtilClient::getSignature($signedParam, $this->_accessKeySecret);
                $_lastRequest = $_request;
                $_response= Tea::send($_request, $_runtime);
                $raw = Utils::readAsString($_response->body);
                $obj = Utils::parseJSON($raw);
                $res = Utils::assertAsMap($obj);
                $resp = Utils::assertAsMap(@$res["response"]);
                if (UtilClient::hasError($raw, $this->_accessKeySecret)) {
                    throw new TeaError([
                        "message" => @$resp["result_msg"],
                        "data" => $resp,
                        "code" => @$resp["result_code"]
                    ]);
                }
                return $resp;
            }
            catch (Exception $e) {
                if (!($e instanceof TeaError)) {
                    $e = new TeaError([], $e->getMessage(), $e->getCode(), $e);
                }
                if (Tea::isRetryable($e)) {
                    $_lastException = $e;
                    continue;
                }
                throw $e;
            }
        }
        throw new TeaUnableRetryError($_lastRequest, $_lastException);
    }

    /**
     * Description: 查询360客户是否逾期
     * Summary: 查询360客户是否逾期
     * @param QueryCustomerOverdueRequest $request
     * @return QueryCustomerOverdueResponse
     */
    public function queryCustomerOverdue($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryCustomerOverdueEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询360客户是否逾期
     * Summary: 查询360客户是否逾期
     * @param QueryCustomerOverdueRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryCustomerOverdueResponse
     */
    public function queryCustomerOverdueEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryCustomerOverdueResponse::fromMap($this->doRequest("1.0", "antdigital.resolveservice.customer.overdue.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询360客户快捷还款预链接码
     * Summary: 查询360客户快捷还款预链接码
     * @param QueryCustomerRepaylinkRequest $request
     * @return QueryCustomerRepaylinkResponse
     */
    public function queryCustomerRepaylink($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryCustomerRepaylinkEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询360客户快捷还款预链接码
     * Summary: 查询360客户快捷还款预链接码
     * @param QueryCustomerRepaylinkRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryCustomerRepaylinkResponse
     */
    public function queryCustomerRepaylinkEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryCustomerRepaylinkResponse::fromMap($this->doRequest("1.0", "antdigital.resolveservice.customer.repaylink.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询360客户微信获客链接
     * Summary: 查询360客户微信获客链接
     * @param QueryCustomerWxleadlinkRequest $request
     * @return QueryCustomerWxleadlinkResponse
     */
    public function queryCustomerWxleadlink($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryCustomerWxleadlinkEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询360客户微信获客链接
     * Summary: 查询360客户微信获客链接
     * @param QueryCustomerWxleadlinkRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryCustomerWxleadlinkResponse
     */
    public function queryCustomerWxleadlinkEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryCustomerWxleadlinkResponse::fromMap($this->doRequest("1.0", "antdigital.resolveservice.customer.wxleadlink.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询360客户次日是否提前转人工
     * Summary: 查询360客户次日是否提前转人工
     * @param QueryCustomerTransartificialRequest $request
     * @return QueryCustomerTransartificialResponse
     */
    public function queryCustomerTransartificial($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryCustomerTransartificialEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询360客户次日是否提前转人工
     * Summary: 查询360客户次日是否提前转人工
     * @param QueryCustomerTransartificialRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryCustomerTransartificialResponse
     */
    public function queryCustomerTransartificialEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryCustomerTransartificialResponse::fromMap($this->doRequest("1.0", "antdigital.resolveservice.customer.transartificial.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 94拨打结果回传
     * Summary: 94拨打结果回传
     * @param CallbackTaskCallresultRequest $request
     * @return CallbackTaskCallresultResponse
     */
    public function callbackTaskCallresult($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackTaskCallresultEx($request, $headers, $runtime);
    }

    /**
     * Description: 94拨打结果回传
     * Summary: 94拨打结果回传
     * @param CallbackTaskCallresultRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackTaskCallresultResponse
     */
    public function callbackTaskCallresultEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackTaskCallresultResponse::fromMap($this->doRequest("1.0", "antdigital.resolveservice.task.callresult.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 94短信结果回传
     * Summary: 94短信结果回传
     * @param CallbackTaskSmsresultRequest $request
     * @return CallbackTaskSmsresultResponse
     */
    public function callbackTaskSmsresult($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackTaskSmsresultEx($request, $headers, $runtime);
    }

    /**
     * Description: 94短信结果回传
     * Summary: 94短信结果回传
     * @param CallbackTaskSmsresultRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackTaskSmsresultResponse
     */
    public function callbackTaskSmsresultEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackTaskSmsresultResponse::fromMap($this->doRequest("1.0", "antdigital.resolveservice.task.smsresult.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 94回推360客户行为接口
     * Summary: 94回推360客户行为接口
     * @param PushCustomerInternalmsgRequest $request
     * @return PushCustomerInternalmsgResponse
     */
    public function pushCustomerInternalmsg($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->pushCustomerInternalmsgEx($request, $headers, $runtime);
    }

    /**
     * Description: 94回推360客户行为接口
     * Summary: 94回推360客户行为接口
     * @param PushCustomerInternalmsgRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return PushCustomerInternalmsgResponse
     */
    public function pushCustomerInternalmsgEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return PushCustomerInternalmsgResponse::fromMap($this->doRequest("1.0", "antdigital.resolveservice.customer.internalmsg.push", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 供应商回执回调
     * Summary: 供应商回执回调
     * @param CallbackProviderRobotcallRequest $request
     * @return CallbackProviderRobotcallResponse
     */
    public function callbackProviderRobotcall($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackProviderRobotcallEx($request, $headers, $runtime);
    }

    /**
     * Description: 供应商回执回调
     * Summary: 供应商回执回调
     * @param CallbackProviderRobotcallRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackProviderRobotcallResponse
     */
    public function callbackProviderRobotcallEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackProviderRobotcallResponse::fromMap($this->doRequest("1.0", "antdigital.resolveservice.provider.robotcall.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 律光外呼回执
     * Summary: 律光外呼回执
     * @param CallbackLvRobotcallRequest $request
     * @return CallbackLvRobotcallResponse
     */
    public function callbackLvRobotcall($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackLvRobotcallEx($request, $headers, $runtime);
    }

    /**
     * Description: 律光外呼回执
     * Summary: 律光外呼回执
     * @param CallbackLvRobotcallRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackLvRobotcallResponse
     */
    public function callbackLvRobotcallEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackLvRobotcallResponse::fromMap($this->doRequest("1.0", "antdigital.resolveservice.lv.robotcall.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询360客户是否可外呼
     * Summary: 查询360客户是否可外呼
     * @param QueryCustomerOutcallRequest $request
     * @return QueryCustomerOutcallResponse
     */
    public function queryCustomerOutcall($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryCustomerOutcallEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询360客户是否可外呼
     * Summary: 查询360客户是否可外呼
     * @param QueryCustomerOutcallRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryCustomerOutcallResponse
     */
    public function queryCustomerOutcallEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryCustomerOutcallResponse::fromMap($this->doRequest("1.0", "antdigital.resolveservice.customer.outcall.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }
}
