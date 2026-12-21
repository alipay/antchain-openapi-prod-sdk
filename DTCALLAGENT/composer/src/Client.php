<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\DTCALLAGENT;

use AlibabaCloud\Tea\Utils\Utils;
use AlibabaCloud\Tea\Exception\TeaError;
use \Exception;
use AlibabaCloud\Tea\Exception\TeaUnableRetryError;
use AlibabaCloud\Tea\Tea;
use AlibabaCloud\Tea\Request;
use AntChain\Util\UtilClient;
use AlibabaCloud\Tea\RpcUtils\RpcUtils;

use AlibabaCloud\Tea\Utils\Utils\RuntimeOptions;
use AntChain\DTCALLAGENT\Models\QueryVoiceserviceQuerycalldetailRequest;
use AntChain\DTCALLAGENT\Models\QueryVoiceserviceQuerycalldetailResponse;
use AntChain\DTCALLAGENT\Models\SendVoiceserviceSinglecallRequest;
use AntChain\DTCALLAGENT\Models\SendVoiceserviceSinglecallResponse;
use AntChain\DTCALLAGENT\Models\SendVoiceserviceSmartcallRequest;
use AntChain\DTCALLAGENT\Models\SendVoiceserviceSmartcallResponse;
use AntChain\DTCALLAGENT\Models\QueryTaskRequest;
use AntChain\DTCALLAGENT\Models\QueryTaskResponse;
use AntChain\DTCALLAGENT\Models\ImportDispatcherOrderRequest;
use AntChain\DTCALLAGENT\Models\ImportDispatcherOrderResponse;
use AntChain\DTCALLAGENT\Models\ExecuteVoiceinspectionRequest;
use AntChain\DTCALLAGENT\Models\ExecuteVoiceinspectionResponse;
use AntChain\DTCALLAGENT\Models\QueryVoiceinspectionRequest;
use AntChain\DTCALLAGENT\Models\QueryVoiceinspectionResponse;
use AntChain\DTCALLAGENT\Models\UpdateRobotagentpromptRequest;
use AntChain\DTCALLAGENT\Models\UpdateRobotagentpromptResponse;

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
            // 外呼任务简单对象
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
                    "sdk_version" => "1.0.1",
                    "_prod_code" => "DTCALLAGENT",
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
     * Description: 通过租户ID、业务Code、通话的唯一识别ID以及通话时间查询呼叫详情数据
     * Summary: 呼叫详情查询
     * @param QueryVoiceserviceQuerycalldetailRequest $request
     * @return QueryVoiceserviceQuerycalldetailResponse
     */
    public function queryVoiceserviceQuerycalldetail($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryVoiceserviceQuerycalldetailEx($request, $headers, $runtime);
    }

    /**
     * Description: 通过租户ID、业务Code、通话的唯一识别ID以及通话时间查询呼叫详情数据
     * Summary: 呼叫详情查询
     * @param QueryVoiceserviceQuerycalldetailRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryVoiceserviceQuerycalldetailResponse
     */
    public function queryVoiceserviceQuerycalldetailEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryVoiceserviceQuerycalldetailResponse::fromMap($this->doRequest("1.0", "antcloud.dtcallagent.voiceservice.querycalldetail.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 通知类外呼
     * Summary: 通知类外呼
     * @param SendVoiceserviceSinglecallRequest $request
     * @return SendVoiceserviceSinglecallResponse
     */
    public function sendVoiceserviceSinglecall($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->sendVoiceserviceSinglecallEx($request, $headers, $runtime);
    }

    /**
     * Description: 通知类外呼
     * Summary: 通知类外呼
     * @param SendVoiceserviceSinglecallRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return SendVoiceserviceSinglecallResponse
     */
    public function sendVoiceserviceSinglecallEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return SendVoiceserviceSinglecallResponse::fromMap($this->doRequest("1.0", "antcloud.dtcallagent.voiceservice.singlecall.send", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 说明需要配合接入智能外呼回调接口联合使用，语音平台发起呼叫后会把转换后的语音文本回传给接入方，接入方把下一步的执行动作返回给语音平台
     * Summary: 交互类外呼
     * @param SendVoiceserviceSmartcallRequest $request
     * @return SendVoiceserviceSmartcallResponse
     */
    public function sendVoiceserviceSmartcall($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->sendVoiceserviceSmartcallEx($request, $headers, $runtime);
    }

    /**
     * Description: 说明需要配合接入智能外呼回调接口联合使用，语音平台发起呼叫后会把转换后的语音文本回传给接入方，接入方把下一步的执行动作返回给语音平台
     * Summary: 交互类外呼
     * @param SendVoiceserviceSmartcallRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return SendVoiceserviceSmartcallResponse
     */
    public function sendVoiceserviceSmartcallEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return SendVoiceserviceSmartcallResponse::fromMap($this->doRequest("1.0", "antcloud.dtcallagent.voiceservice.smartcall.send", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 外呼任务查询接口
     * Summary: 外呼任务查询接口
     * @param QueryTaskRequest $request
     * @return QueryTaskResponse
     */
    public function queryTask($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryTaskEx($request, $headers, $runtime);
    }

    /**
     * Description: 外呼任务查询接口
     * Summary: 外呼任务查询接口
     * @param QueryTaskRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryTaskResponse
     */
    public function queryTaskEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryTaskResponse::fromMap($this->doRequest("1.0", "antcloud.dtcallagent.task.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 对外批量收单接口
     * Summary: 对外批量收单接口
     * @param ImportDispatcherOrderRequest $request
     * @return ImportDispatcherOrderResponse
     */
    public function importDispatcherOrder($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->importDispatcherOrderEx($request, $headers, $runtime);
    }

    /**
     * Description: 对外批量收单接口
     * Summary: 对外批量收单接口
     * @param ImportDispatcherOrderRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ImportDispatcherOrderResponse
     */
    public function importDispatcherOrderEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ImportDispatcherOrderResponse::fromMap($this->doRequest("1.0", "antcloud.dtcallagent.dispatcher.order.import", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 黑牛质检接口
     * Summary: 黑牛质检接口
     * @param ExecuteVoiceinspectionRequest $request
     * @return ExecuteVoiceinspectionResponse
     */
    public function executeVoiceinspection($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->executeVoiceinspectionEx($request, $headers, $runtime);
    }

    /**
     * Description: 黑牛质检接口
     * Summary: 黑牛质检接口
     * @param ExecuteVoiceinspectionRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecuteVoiceinspectionResponse
     */
    public function executeVoiceinspectionEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecuteVoiceinspectionResponse::fromMap($this->doRequest("1.0", "antcloud.dtcallagent.voiceinspection.execute", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 黑牛质检接口查询结果
     * Summary: 黑牛质检接口查询结果
     * @param QueryVoiceinspectionRequest $request
     * @return QueryVoiceinspectionResponse
     */
    public function queryVoiceinspection($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryVoiceinspectionEx($request, $headers, $runtime);
    }

    /**
     * Description: 黑牛质检接口查询结果
     * Summary: 黑牛质检接口查询结果
     * @param QueryVoiceinspectionRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryVoiceinspectionResponse
     */
    public function queryVoiceinspectionEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryVoiceinspectionResponse::fromMap($this->doRequest("1.0", "antcloud.dtcallagent.voiceinspection.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 数小言支持提示词编辑
     * Summary: 数小言支持提示词编辑
     * @param UpdateRobotagentpromptRequest $request
     * @return UpdateRobotagentpromptResponse
     */
    public function updateRobotagentprompt($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->updateRobotagentpromptEx($request, $headers, $runtime);
    }

    /**
     * Description: 数小言支持提示词编辑
     * Summary: 数小言支持提示词编辑
     * @param UpdateRobotagentpromptRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return UpdateRobotagentpromptResponse
     */
    public function updateRobotagentpromptEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return UpdateRobotagentpromptResponse::fromMap($this->doRequest("1.0", "antcloud.dtcallagent.robotagentprompt.update", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }
}
