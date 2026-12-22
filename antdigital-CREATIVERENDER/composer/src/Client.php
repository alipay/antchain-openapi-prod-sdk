<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER;

use AlibabaCloud\Tea\Utils\Utils;
use AlibabaCloud\Tea\Exception\TeaError;
use \Exception;
use AlibabaCloud\Tea\Exception\TeaUnableRetryError;
use AlibabaCloud\Tea\Tea;
use AlibabaCloud\Tea\Request;
use AntChain\Util\UtilClient;
use AlibabaCloud\Tea\RpcUtils\RpcUtils;

use AlibabaCloud\Tea\Utils\Utils\RuntimeOptions;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentChatCreativeRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentChatCreativeResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeChatRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeChatResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeResultRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeResultResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentTaskCreditRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentTaskCreditResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeMaterialRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeMaterialResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeVideoRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeVideoResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeVideoRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeVideoResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeImageeditRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeImageeditResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeImageeditRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeImageeditResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentFileUploadRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentFileUploadResponse;
use AntChain\CREATIVERENDER\Models\CreateAntcloudGatewayxFileUploadRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeScriptRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeScriptResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeScriptRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeScriptResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeScriptexpandRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeScriptexpandResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeScriptexpandRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeScriptexpandResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeTemplateRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeTemplateResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeStoryboardRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeStoryboardResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeStoryboardRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeStoryboardResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeRemakeRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentCreativeRemakeResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeRemakeRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeRemakeResponse;
use AntChain\CREATIVERENDER\Models\PushAntcloudMarketingagentCreativeMaterialRequest;
use AntChain\CREATIVERENDER\Models\PushAntcloudMarketingagentCreativeMaterialResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentTemplateAnalysisRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentTemplateAnalysisResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentTemplateAnalysisRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentTemplateAnalysisResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentVideoStoryboardRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentVideoStoryboardResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentVideoStoryboardRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentVideoStoryboardResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentVideoRemakeRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentVideoRemakeResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentVideoRemakeRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentVideoRemakeResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentVideotemplateAnalysisRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentVideotemplateAnalysisResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentVideotemplateAnalysisRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentVideotemplateAnalysisResponse;
use AntChain\CREATIVERENDER\Models\PushAntcloudMarketingagentCreativeMaterialtemplateRequest;
use AntChain\CREATIVERENDER\Models\PushAntcloudMarketingagentCreativeMaterialtemplateResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeMaterialtemplateRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentCreativeMaterialtemplateResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentMixScriptRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentMixScriptResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentMixScriptRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentMixScriptResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentMixRegenerateRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentMixRegenerateResponse;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentMixRenderRequest;
use AntChain\CREATIVERENDER\Models\ExecAntcloudMarketingagentMixRenderResponse;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentMixRenderRequest;
use AntChain\CREATIVERENDER\Models\QueryAntcloudMarketingagentMixRenderResponse;
use AntChain\CREATIVERENDER\Models\InitAntcloudMarketingagentCreativeChunkRequest;
use AntChain\CREATIVERENDER\Models\InitAntcloudMarketingagentCreativeChunkResponse;
use AntChain\CREATIVERENDER\Models\PushAntcloudMarketingagentCreativeChunkRequest;
use AntChain\CREATIVERENDER\Models\PushAntcloudMarketingagentCreativeChunkResponse;
use AntChain\CREATIVERENDER\Models\SaveAntcloudMarketingagentCreativeChunkRequest;
use AntChain\CREATIVERENDER\Models\SaveAntcloudMarketingagentCreativeChunkResponse;
use AntChain\CREATIVERENDER\Models\CreateAntcloudGatewayxFileUploadResponse;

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
            // DataPart represents a structured blob.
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
                    "sdk_version" => "2.2.16",
                    "_prod_code" => "CREATIVERENDER",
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
     * Description: 创意素材中心chat生图接口
     * Summary: 创意素材中心chat生图接口
     * @param ExecAntcloudMarketingagentChatCreativeRequest $request
     * @return ExecAntcloudMarketingagentChatCreativeResponse
     */
    public function execAntcloudMarketingagentChatCreative($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentChatCreativeEx($request, $headers, $runtime);
    }

    /**
     * Description: 创意素材中心chat生图接口
     * Summary: 创意素材中心chat生图接口
     * @param ExecAntcloudMarketingagentChatCreativeRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentChatCreativeResponse
     */
    public function execAntcloudMarketingagentChatCreativeEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentChatCreativeResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.chat.creative.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 创意素材chat接口
     * Summary: 创意素材chat接口
     * @param ExecAntcloudMarketingagentCreativeChatRequest $request
     * @return ExecAntcloudMarketingagentCreativeChatResponse
     */
    public function execAntcloudMarketingagentCreativeChat($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentCreativeChatEx($request, $headers, $runtime);
    }

    /**
     * Description: 创意素材chat接口
     * Summary: 创意素材chat接口
     * @param ExecAntcloudMarketingagentCreativeChatRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentCreativeChatResponse
     */
    public function execAntcloudMarketingagentCreativeChatEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentCreativeChatResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.chat.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: chat结果查询接口
     * Summary: chat结果查询接口
     * @param QueryAntcloudMarketingagentCreativeResultRequest $request
     * @return QueryAntcloudMarketingagentCreativeResultResponse
     */
    public function queryAntcloudMarketingagentCreativeResult($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentCreativeResultEx($request, $headers, $runtime);
    }

    /**
     * Description: chat结果查询接口
     * Summary: chat结果查询接口
     * @param QueryAntcloudMarketingagentCreativeResultRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentCreativeResultResponse
     */
    public function queryAntcloudMarketingagentCreativeResultEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentCreativeResultResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.result.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: credit查询
     * Summary: credit查询
     * @param QueryAntcloudMarketingagentTaskCreditRequest $request
     * @return QueryAntcloudMarketingagentTaskCreditResponse
     */
    public function queryAntcloudMarketingagentTaskCredit($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentTaskCreditEx($request, $headers, $runtime);
    }

    /**
     * Description: credit查询
     * Summary: credit查询
     * @param QueryAntcloudMarketingagentTaskCreditRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentTaskCreditResponse
     */
    public function queryAntcloudMarketingagentTaskCreditEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentTaskCreditResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.task.credit.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 素材查询接口
     * Summary: 素材查询接口
     * @param QueryAntcloudMarketingagentCreativeMaterialRequest $request
     * @return QueryAntcloudMarketingagentCreativeMaterialResponse
     */
    public function queryAntcloudMarketingagentCreativeMaterial($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentCreativeMaterialEx($request, $headers, $runtime);
    }

    /**
     * Description: 素材查询接口
     * Summary: 素材查询接口
     * @param QueryAntcloudMarketingagentCreativeMaterialRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentCreativeMaterialResponse
     */
    public function queryAntcloudMarketingagentCreativeMaterialEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentCreativeMaterialResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.material.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: AI视频生成接口
     * Summary: AI视频生成接口
     * @param ExecAntcloudMarketingagentCreativeVideoRequest $request
     * @return ExecAntcloudMarketingagentCreativeVideoResponse
     */
    public function execAntcloudMarketingagentCreativeVideo($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentCreativeVideoEx($request, $headers, $runtime);
    }

    /**
     * Description: AI视频生成接口
     * Summary: AI视频生成接口
     * @param ExecAntcloudMarketingagentCreativeVideoRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentCreativeVideoResponse
     */
    public function execAntcloudMarketingagentCreativeVideoEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentCreativeVideoResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.video.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 视频任务查询接口
     * Summary: 视频任务查询接口
     * @param QueryAntcloudMarketingagentCreativeVideoRequest $request
     * @return QueryAntcloudMarketingagentCreativeVideoResponse
     */
    public function queryAntcloudMarketingagentCreativeVideo($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentCreativeVideoEx($request, $headers, $runtime);
    }

    /**
     * Description: 视频任务查询接口
     * Summary: 视频任务查询接口
     * @param QueryAntcloudMarketingagentCreativeVideoRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentCreativeVideoResponse
     */
    public function queryAntcloudMarketingagentCreativeVideoEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentCreativeVideoResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.video.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
     * Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
     * @param ExecAntcloudMarketingagentCreativeImageeditRequest $request
     * @return ExecAntcloudMarketingagentCreativeImageeditResponse
     */
    public function execAntcloudMarketingagentCreativeImageedit($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentCreativeImageeditEx($request, $headers, $runtime);
    }

    /**
     * Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
     * Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
     * @param ExecAntcloudMarketingagentCreativeImageeditRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentCreativeImageeditResponse
     */
    public function execAntcloudMarketingagentCreativeImageeditEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentCreativeImageeditResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.imageedit.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
     * Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
     * @param QueryAntcloudMarketingagentCreativeImageeditRequest $request
     * @return QueryAntcloudMarketingagentCreativeImageeditResponse
     */
    public function queryAntcloudMarketingagentCreativeImageedit($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentCreativeImageeditEx($request, $headers, $runtime);
    }

    /**
     * Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
     * Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
     * @param QueryAntcloudMarketingagentCreativeImageeditRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentCreativeImageeditResponse
     */
    public function queryAntcloudMarketingagentCreativeImageeditEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentCreativeImageeditResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.imageedit.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
     * Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
     * @param ExecAntcloudMarketingagentFileUploadRequest $request
     * @return ExecAntcloudMarketingagentFileUploadResponse
     */
    public function execAntcloudMarketingagentFileUpload($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentFileUploadEx($request, $headers, $runtime);
    }

    /**
     * Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
     * Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
     * @param ExecAntcloudMarketingagentFileUploadRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentFileUploadResponse
     */
    public function execAntcloudMarketingagentFileUploadEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.marketingagent.file.upload.exec",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $execAntcloudMarketingagentFileUploadResponse = new ExecAntcloudMarketingagentFileUploadResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $execAntcloudMarketingagentFileUploadResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentFileUploadResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.file.upload.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
     * Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
     * @param ExecAntcloudMarketingagentCreativeScriptRequest $request
     * @return ExecAntcloudMarketingagentCreativeScriptResponse
     */
    public function execAntcloudMarketingagentCreativeScript($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentCreativeScriptEx($request, $headers, $runtime);
    }

    /**
     * Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
     * Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
     * @param ExecAntcloudMarketingagentCreativeScriptRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentCreativeScriptResponse
     */
    public function execAntcloudMarketingagentCreativeScriptEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentCreativeScriptResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.script.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
     * Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
     * @param QueryAntcloudMarketingagentCreativeScriptRequest $request
     * @return QueryAntcloudMarketingagentCreativeScriptResponse
     */
    public function queryAntcloudMarketingagentCreativeScript($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentCreativeScriptEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
     * Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
     * @param QueryAntcloudMarketingagentCreativeScriptRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentCreativeScriptResponse
     */
    public function queryAntcloudMarketingagentCreativeScriptEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentCreativeScriptResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.script.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
     * Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
     * @param ExecAntcloudMarketingagentCreativeScriptexpandRequest $request
     * @return ExecAntcloudMarketingagentCreativeScriptexpandResponse
     */
    public function execAntcloudMarketingagentCreativeScriptexpand($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentCreativeScriptexpandEx($request, $headers, $runtime);
    }

    /**
     * Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
     * Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
     * @param ExecAntcloudMarketingagentCreativeScriptexpandRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentCreativeScriptexpandResponse
     */
    public function execAntcloudMarketingagentCreativeScriptexpandEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentCreativeScriptexpandResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.scriptexpand.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
     * Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
     * @param QueryAntcloudMarketingagentCreativeScriptexpandRequest $request
     * @return QueryAntcloudMarketingagentCreativeScriptexpandResponse
     */
    public function queryAntcloudMarketingagentCreativeScriptexpand($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentCreativeScriptexpandEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
     * Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
     * @param QueryAntcloudMarketingagentCreativeScriptexpandRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentCreativeScriptexpandResponse
     */
    public function queryAntcloudMarketingagentCreativeScriptexpandEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentCreativeScriptexpandResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.scriptexpand.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
     * Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
     * @param QueryAntcloudMarketingagentCreativeTemplateRequest $request
     * @return QueryAntcloudMarketingagentCreativeTemplateResponse
     */
    public function queryAntcloudMarketingagentCreativeTemplate($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentCreativeTemplateEx($request, $headers, $runtime);
    }

    /**
     * Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
     * Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
     * @param QueryAntcloudMarketingagentCreativeTemplateRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentCreativeTemplateResponse
     */
    public function queryAntcloudMarketingagentCreativeTemplateEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentCreativeTemplateResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.template.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 传入视频和修改图片以及要求返回拆解任务id
     * Summary: 传入视频和修改图片以及要求返回拆解任务id
     * @param ExecAntcloudMarketingagentCreativeStoryboardRequest $request
     * @return ExecAntcloudMarketingagentCreativeStoryboardResponse
     */
    public function execAntcloudMarketingagentCreativeStoryboard($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentCreativeStoryboardEx($request, $headers, $runtime);
    }

    /**
     * Description: 传入视频和修改图片以及要求返回拆解任务id
     * Summary: 传入视频和修改图片以及要求返回拆解任务id
     * @param ExecAntcloudMarketingagentCreativeStoryboardRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentCreativeStoryboardResponse
     */
    public function execAntcloudMarketingagentCreativeStoryboardEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.marketingagent.creative.storyboard.exec",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $execAntcloudMarketingagentCreativeStoryboardResponse = new ExecAntcloudMarketingagentCreativeStoryboardResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $execAntcloudMarketingagentCreativeStoryboardResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentCreativeStoryboardResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.storyboard.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询拆解任务结果
     * Summary: 查询拆解任务结果
     * @param QueryAntcloudMarketingagentCreativeStoryboardRequest $request
     * @return QueryAntcloudMarketingagentCreativeStoryboardResponse
     */
    public function queryAntcloudMarketingagentCreativeStoryboard($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentCreativeStoryboardEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询拆解任务结果
     * Summary: 查询拆解任务结果
     * @param QueryAntcloudMarketingagentCreativeStoryboardRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentCreativeStoryboardResponse
     */
    public function queryAntcloudMarketingagentCreativeStoryboardEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.marketingagent.creative.storyboard.query",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $queryAntcloudMarketingagentCreativeStoryboardResponse = new QueryAntcloudMarketingagentCreativeStoryboardResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $queryAntcloudMarketingagentCreativeStoryboardResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentCreativeStoryboardResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.storyboard.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 根据拆解结果和新分镜生成视频
     * Summary: 根据拆解结果和新分镜生成视频
     * @param ExecAntcloudMarketingagentCreativeRemakeRequest $request
     * @return ExecAntcloudMarketingagentCreativeRemakeResponse
     */
    public function execAntcloudMarketingagentCreativeRemake($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentCreativeRemakeEx($request, $headers, $runtime);
    }

    /**
     * Description: 根据拆解结果和新分镜生成视频
     * Summary: 根据拆解结果和新分镜生成视频
     * @param ExecAntcloudMarketingagentCreativeRemakeRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentCreativeRemakeResponse
     */
    public function execAntcloudMarketingagentCreativeRemakeEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.marketingagent.creative.remake.exec",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $execAntcloudMarketingagentCreativeRemakeResponse = new ExecAntcloudMarketingagentCreativeRemakeResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $execAntcloudMarketingagentCreativeRemakeResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentCreativeRemakeResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.remake.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询复刻视频生成结果
     * Summary: 查询复刻视频生成结果
     * @param QueryAntcloudMarketingagentCreativeRemakeRequest $request
     * @return QueryAntcloudMarketingagentCreativeRemakeResponse
     */
    public function queryAntcloudMarketingagentCreativeRemake($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentCreativeRemakeEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询复刻视频生成结果
     * Summary: 查询复刻视频生成结果
     * @param QueryAntcloudMarketingagentCreativeRemakeRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentCreativeRemakeResponse
     */
    public function queryAntcloudMarketingagentCreativeRemakeEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.marketingagent.creative.remake.query",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $queryAntcloudMarketingagentCreativeRemakeResponse = new QueryAntcloudMarketingagentCreativeRemakeResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $queryAntcloudMarketingagentCreativeRemakeResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentCreativeRemakeResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.remake.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 素材上传接口
     * Summary: 素材上传接口
     * @param PushAntcloudMarketingagentCreativeMaterialRequest $request
     * @return PushAntcloudMarketingagentCreativeMaterialResponse
     */
    public function pushAntcloudMarketingagentCreativeMaterial($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->pushAntcloudMarketingagentCreativeMaterialEx($request, $headers, $runtime);
    }

    /**
     * Description: 素材上传接口
     * Summary: 素材上传接口
     * @param PushAntcloudMarketingagentCreativeMaterialRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return PushAntcloudMarketingagentCreativeMaterialResponse
     */
    public function pushAntcloudMarketingagentCreativeMaterialEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.marketingagent.creative.material.push",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $pushAntcloudMarketingagentCreativeMaterialResponse = new PushAntcloudMarketingagentCreativeMaterialResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $pushAntcloudMarketingagentCreativeMaterialResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return PushAntcloudMarketingagentCreativeMaterialResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.material.push", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 视频解析
     * Summary: 视频解析
     * @param ExecAntcloudMarketingagentTemplateAnalysisRequest $request
     * @return ExecAntcloudMarketingagentTemplateAnalysisResponse
     */
    public function execAntcloudMarketingagentTemplateAnalysis($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentTemplateAnalysisEx($request, $headers, $runtime);
    }

    /**
     * Description: 视频解析
     * Summary: 视频解析
     * @param ExecAntcloudMarketingagentTemplateAnalysisRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentTemplateAnalysisResponse
     */
    public function execAntcloudMarketingagentTemplateAnalysisEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.marketingagent.template.analysis.exec",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $execAntcloudMarketingagentTemplateAnalysisResponse = new ExecAntcloudMarketingagentTemplateAnalysisResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $execAntcloudMarketingagentTemplateAnalysisResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentTemplateAnalysisResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.template.analysis.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 视频拆解查询
     * Summary: 视频拆解查询
     * @param QueryAntcloudMarketingagentTemplateAnalysisRequest $request
     * @return QueryAntcloudMarketingagentTemplateAnalysisResponse
     */
    public function queryAntcloudMarketingagentTemplateAnalysis($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentTemplateAnalysisEx($request, $headers, $runtime);
    }

    /**
     * Description: 视频拆解查询
     * Summary: 视频拆解查询
     * @param QueryAntcloudMarketingagentTemplateAnalysisRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentTemplateAnalysisResponse
     */
    public function queryAntcloudMarketingagentTemplateAnalysisEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.marketingagent.template.analysis.query",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $queryAntcloudMarketingagentTemplateAnalysisResponse = new QueryAntcloudMarketingagentTemplateAnalysisResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $queryAntcloudMarketingagentTemplateAnalysisResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentTemplateAnalysisResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.template.analysis.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 传入视频和修改图片以及要求返回拆解任务id
     * Summary: 传入视频和修改图片以及要求返回拆解任务id
     * @param ExecAntcloudMarketingagentVideoStoryboardRequest $request
     * @return ExecAntcloudMarketingagentVideoStoryboardResponse
     */
    public function execAntcloudMarketingagentVideoStoryboard($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentVideoStoryboardEx($request, $headers, $runtime);
    }

    /**
     * Description: 传入视频和修改图片以及要求返回拆解任务id
     * Summary: 传入视频和修改图片以及要求返回拆解任务id
     * @param ExecAntcloudMarketingagentVideoStoryboardRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentVideoStoryboardResponse
     */
    public function execAntcloudMarketingagentVideoStoryboardEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentVideoStoryboardResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.video.storyboard.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询拆解任务结果
     * Summary: 查询拆解任务结果
     * @param QueryAntcloudMarketingagentVideoStoryboardRequest $request
     * @return QueryAntcloudMarketingagentVideoStoryboardResponse
     */
    public function queryAntcloudMarketingagentVideoStoryboard($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentVideoStoryboardEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询拆解任务结果
     * Summary: 查询拆解任务结果
     * @param QueryAntcloudMarketingagentVideoStoryboardRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentVideoStoryboardResponse
     */
    public function queryAntcloudMarketingagentVideoStoryboardEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentVideoStoryboardResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.video.storyboard.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询复刻视频生成结果
     * Summary: 查询复刻视频生成结果
     * @param QueryAntcloudMarketingagentVideoRemakeRequest $request
     * @return QueryAntcloudMarketingagentVideoRemakeResponse
     */
    public function queryAntcloudMarketingagentVideoRemake($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentVideoRemakeEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询复刻视频生成结果
     * Summary: 查询复刻视频生成结果
     * @param QueryAntcloudMarketingagentVideoRemakeRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentVideoRemakeResponse
     */
    public function queryAntcloudMarketingagentVideoRemakeEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentVideoRemakeResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.video.remake.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 根据拆解结果和新分镜生成视频
     * Summary: 根据拆解结果和新分镜生成视频
     * @param ExecAntcloudMarketingagentVideoRemakeRequest $request
     * @return ExecAntcloudMarketingagentVideoRemakeResponse
     */
    public function execAntcloudMarketingagentVideoRemake($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentVideoRemakeEx($request, $headers, $runtime);
    }

    /**
     * Description: 根据拆解结果和新分镜生成视频
     * Summary: 根据拆解结果和新分镜生成视频
     * @param ExecAntcloudMarketingagentVideoRemakeRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentVideoRemakeResponse
     */
    public function execAntcloudMarketingagentVideoRemakeEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentVideoRemakeResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.video.remake.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: AI视频解析
     * Summary: AI视频解析
     * @param ExecAntcloudMarketingagentVideotemplateAnalysisRequest $request
     * @return ExecAntcloudMarketingagentVideotemplateAnalysisResponse
     */
    public function execAntcloudMarketingagentVideotemplateAnalysis($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentVideotemplateAnalysisEx($request, $headers, $runtime);
    }

    /**
     * Description: AI视频解析
     * Summary: AI视频解析
     * @param ExecAntcloudMarketingagentVideotemplateAnalysisRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentVideotemplateAnalysisResponse
     */
    public function execAntcloudMarketingagentVideotemplateAnalysisEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentVideotemplateAnalysisResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.videotemplate.analysis.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 视频拆解查询结果
     * Summary: 视频拆解查询结果
     * @param QueryAntcloudMarketingagentVideotemplateAnalysisRequest $request
     * @return QueryAntcloudMarketingagentVideotemplateAnalysisResponse
     */
    public function queryAntcloudMarketingagentVideotemplateAnalysis($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentVideotemplateAnalysisEx($request, $headers, $runtime);
    }

    /**
     * Description: 视频拆解查询结果
     * Summary: 视频拆解查询结果
     * @param QueryAntcloudMarketingagentVideotemplateAnalysisRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentVideotemplateAnalysisResponse
     */
    public function queryAntcloudMarketingagentVideotemplateAnalysisEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentVideotemplateAnalysisResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.videotemplate.analysis.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
     * Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
     * @param PushAntcloudMarketingagentCreativeMaterialtemplateRequest $request
     * @return PushAntcloudMarketingagentCreativeMaterialtemplateResponse
     */
    public function pushAntcloudMarketingagentCreativeMaterialtemplate($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->pushAntcloudMarketingagentCreativeMaterialtemplateEx($request, $headers, $runtime);
    }

    /**
     * Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
     * Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
     * @param PushAntcloudMarketingagentCreativeMaterialtemplateRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return PushAntcloudMarketingagentCreativeMaterialtemplateResponse
     */
    public function pushAntcloudMarketingagentCreativeMaterialtemplateEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.marketingagent.creative.materialtemplate.push",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $pushAntcloudMarketingagentCreativeMaterialtemplateResponse = new PushAntcloudMarketingagentCreativeMaterialtemplateResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $pushAntcloudMarketingagentCreativeMaterialtemplateResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return PushAntcloudMarketingagentCreativeMaterialtemplateResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.materialtemplate.push", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
     * Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
     * @param QueryAntcloudMarketingagentCreativeMaterialtemplateRequest $request
     * @return QueryAntcloudMarketingagentCreativeMaterialtemplateResponse
     */
    public function queryAntcloudMarketingagentCreativeMaterialtemplate($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentCreativeMaterialtemplateEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
     * Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
     * @param QueryAntcloudMarketingagentCreativeMaterialtemplateRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentCreativeMaterialtemplateResponse
     */
    public function queryAntcloudMarketingagentCreativeMaterialtemplateEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentCreativeMaterialtemplateResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.materialtemplate.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
     * Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
     * @param ExecAntcloudMarketingagentMixScriptRequest $request
     * @return ExecAntcloudMarketingagentMixScriptResponse
     */
    public function execAntcloudMarketingagentMixScript($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentMixScriptEx($request, $headers, $runtime);
    }

    /**
     * Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
     * Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
     * @param ExecAntcloudMarketingagentMixScriptRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentMixScriptResponse
     */
    public function execAntcloudMarketingagentMixScriptEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentMixScriptResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.mix.script.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
     * Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
     * @param QueryAntcloudMarketingagentMixScriptRequest $request
     * @return QueryAntcloudMarketingagentMixScriptResponse
     */
    public function queryAntcloudMarketingagentMixScript($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentMixScriptEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
     * Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
     * @param QueryAntcloudMarketingagentMixScriptRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentMixScriptResponse
     */
    public function queryAntcloudMarketingagentMixScriptEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentMixScriptResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.mix.script.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
     * Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
     * @param ExecAntcloudMarketingagentMixRegenerateRequest $request
     * @return ExecAntcloudMarketingagentMixRegenerateResponse
     */
    public function execAntcloudMarketingagentMixRegenerate($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentMixRegenerateEx($request, $headers, $runtime);
    }

    /**
     * Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
     * Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
     * @param ExecAntcloudMarketingagentMixRegenerateRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentMixRegenerateResponse
     */
    public function execAntcloudMarketingagentMixRegenerateEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentMixRegenerateResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.mix.regenerate.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
     * Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
     * @param ExecAntcloudMarketingagentMixRenderRequest $request
     * @return ExecAntcloudMarketingagentMixRenderResponse
     */
    public function execAntcloudMarketingagentMixRender($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->execAntcloudMarketingagentMixRenderEx($request, $headers, $runtime);
    }

    /**
     * Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
     * Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
     * @param ExecAntcloudMarketingagentMixRenderRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ExecAntcloudMarketingagentMixRenderResponse
     */
    public function execAntcloudMarketingagentMixRenderEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ExecAntcloudMarketingagentMixRenderResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.mix.render.exec", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
     * Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
     * @param QueryAntcloudMarketingagentMixRenderRequest $request
     * @return QueryAntcloudMarketingagentMixRenderResponse
     */
    public function queryAntcloudMarketingagentMixRender($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAntcloudMarketingagentMixRenderEx($request, $headers, $runtime);
    }

    /**
     * Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
     * Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
     * @param QueryAntcloudMarketingagentMixRenderRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAntcloudMarketingagentMixRenderResponse
     */
    public function queryAntcloudMarketingagentMixRenderEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAntcloudMarketingagentMixRenderResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.mix.render.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: OSS Multipart 分片上传：初始化上传会话
     * Summary: OSS Multipart 分片上传：初始化上传会话
     * @param InitAntcloudMarketingagentCreativeChunkRequest $request
     * @return InitAntcloudMarketingagentCreativeChunkResponse
     */
    public function initAntcloudMarketingagentCreativeChunk($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->initAntcloudMarketingagentCreativeChunkEx($request, $headers, $runtime);
    }

    /**
     * Description: OSS Multipart 分片上传：初始化上传会话
     * Summary: OSS Multipart 分片上传：初始化上传会话
     * @param InitAntcloudMarketingagentCreativeChunkRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return InitAntcloudMarketingagentCreativeChunkResponse
     */
    public function initAntcloudMarketingagentCreativeChunkEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return InitAntcloudMarketingagentCreativeChunkResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.chunk.init", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: OSS Multipart 分片上传：提交单个分片
     * Summary: OSS Multipart 分片上传：提交单个分片
     * @param PushAntcloudMarketingagentCreativeChunkRequest $request
     * @return PushAntcloudMarketingagentCreativeChunkResponse
     */
    public function pushAntcloudMarketingagentCreativeChunk($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->pushAntcloudMarketingagentCreativeChunkEx($request, $headers, $runtime);
    }

    /**
     * Description: OSS Multipart 分片上传：提交单个分片
     * Summary: OSS Multipart 分片上传：提交单个分片
     * @param PushAntcloudMarketingagentCreativeChunkRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return PushAntcloudMarketingagentCreativeChunkResponse
     */
    public function pushAntcloudMarketingagentCreativeChunkEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.marketingagent.creative.chunk.push",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $pushAntcloudMarketingagentCreativeChunkResponse = new PushAntcloudMarketingagentCreativeChunkResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $pushAntcloudMarketingagentCreativeChunkResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return PushAntcloudMarketingagentCreativeChunkResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.chunk.push", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: OSS Multipart 分片上传：合并并确认完成
     * Summary: OSS Multipart 分片上传：合并并确认完成
     * @param SaveAntcloudMarketingagentCreativeChunkRequest $request
     * @return SaveAntcloudMarketingagentCreativeChunkResponse
     */
    public function saveAntcloudMarketingagentCreativeChunk($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->saveAntcloudMarketingagentCreativeChunkEx($request, $headers, $runtime);
    }

    /**
     * Description: OSS Multipart 分片上传：合并并确认完成
     * Summary: OSS Multipart 分片上传：合并并确认完成
     * @param SaveAntcloudMarketingagentCreativeChunkRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return SaveAntcloudMarketingagentCreativeChunkResponse
     */
    public function saveAntcloudMarketingagentCreativeChunkEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return SaveAntcloudMarketingagentCreativeChunkResponse::fromMap($this->doRequest("1.0", "antcloud.marketingagent.creative.chunk.save", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 创建HTTP PUT提交的文件上传
     * Summary: 文件上传创建
     * @param CreateAntcloudGatewayxFileUploadRequest $request
     * @return CreateAntcloudGatewayxFileUploadResponse
     */
    public function createAntcloudGatewayxFileUpload($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->createAntcloudGatewayxFileUploadEx($request, $headers, $runtime);
    }

    /**
     * Description: 创建HTTP PUT提交的文件上传
     * Summary: 文件上传创建
     * @param CreateAntcloudGatewayxFileUploadRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CreateAntcloudGatewayxFileUploadResponse
     */
    public function createAntcloudGatewayxFileUploadEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CreateAntcloudGatewayxFileUploadResponse::fromMap($this->doRequest("1.0", "antcloud.gatewayx.file.upload.create", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }
}
