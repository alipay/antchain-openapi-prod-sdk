<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\INSURANCE_SAAS;

use AlibabaCloud\Tea\Utils\Utils;
use AlibabaCloud\Tea\Exception\TeaError;
use \Exception;
use AlibabaCloud\Tea\Exception\TeaUnableRetryError;
use AlibabaCloud\Tea\Tea;
use AlibabaCloud\Tea\Request;
use AntChain\Util\UtilClient;
use AlibabaCloud\Tea\RpcUtils\RpcUtils;

use AlibabaCloud\Tea\Utils\Utils\RuntimeOptions;
use AntChain\INSURANCE_SAAS\Models\QueryAasButleragentSessionRequest;
use AntChain\INSURANCE_SAAS\Models\QueryAasButleragentSessionResponse;
use AntChain\INSURANCE_SAAS\Models\GetAasButleragentPlanurlRequest;
use AntChain\INSURANCE_SAAS\Models\GetAasButleragentPlanurlResponse;
use AntChain\INSURANCE_SAAS\Models\GetAasButleragentChaturlRequest;
use AntChain\INSURANCE_SAAS\Models\GetAasButleragentChaturlResponse;
use AntChain\INSURANCE_SAAS\Models\CallbackMktLiveeffectRequest;
use AntChain\INSURANCE_SAAS\Models\CallbackMktLiveeffectResponse;
use AntChain\INSURANCE_SAAS\Models\ApplyMktRealtimemktRequest;
use AntChain\INSURANCE_SAAS\Models\ApplyMktRealtimemktResponse;
use AntChain\INSURANCE_SAAS\Models\CallbackMktMonitordataRequest;
use AntChain\INSURANCE_SAAS\Models\CallbackMktMonitordataResponse;
use AntChain\INSURANCE_SAAS\Models\NotifyEmbedoemautoinsuranceEventRequest;
use AntChain\INSURANCE_SAAS\Models\NotifyEmbedoemautoinsuranceEventResponse;
use AntChain\INSURANCE_SAAS\Models\CallbackMktMediastatisticaldataRequest;
use AntChain\INSURANCE_SAAS\Models\CallbackMktMediastatisticaldataResponse;
use AntChain\INSURANCE_SAAS\Models\CallbackMktEffectsimpleRequest;
use AntChain\INSURANCE_SAAS\Models\CallbackMktEffectsimpleResponse;
use AntChain\INSURANCE_SAAS\Models\ApplyMktserviceproviderAudiencecircleRequest;
use AntChain\INSURANCE_SAAS\Models\ApplyMktserviceproviderAudiencecircleResponse;
use AntChain\INSURANCE_SAAS\Models\QueryAasBankcardLivenessRequest;
use AntChain\INSURANCE_SAAS\Models\QueryAasBankcardLivenessResponse;
use AntChain\INSURANCE_SAAS\Models\CallbackAasBankcardLivenessRequest;
use AntChain\INSURANCE_SAAS\Models\CallbackAasBankcardLivenessResponse;
use AntChain\INSURANCE_SAAS\Models\QueryAasDataBankcardlivenessRequest;
use AntChain\INSURANCE_SAAS\Models\QueryAasDataBankcardlivenessResponse;
use AntChain\INSURANCE_SAAS\Models\CallbackAasDataBankcardlivenessRequest;
use AntChain\INSURANCE_SAAS\Models\CallbackAasDataBankcardlivenessResponse;
use AntChain\INSURANCE_SAAS\Models\V2AasDataBankcardlivenessCallbackRequest;
use AntChain\INSURANCE_SAAS\Models\V2AasDataBankcardlivenessCallbackResponse;
use AntChain\INSURANCE_SAAS\Models\GetMktExtresulturlRequest;
use AntChain\INSURANCE_SAAS\Models\GetMktExtresulturlResponse;
use AntChain\INSURANCE_SAAS\Models\ReceiveLeadOpportunitiesRequest;
use AntChain\INSURANCE_SAAS\Models\ReceiveLeadOpportunitiesResponse;
use AntChain\INSURANCE_SAAS\Models\CreateAntcloudGatewayxFileUploadRequest;
use AntChain\INSURANCE_SAAS\Models\PostbackLeadReceiveRequest;
use AntChain\INSURANCE_SAAS\Models\PostbackLeadReceiveResponse;
use AntChain\INSURANCE_SAAS\Models\CallbackMktLifeeffectRequest;
use AntChain\INSURANCE_SAAS\Models\CallbackMktLifeeffectResponse;
use AntChain\INSURANCE_SAAS\Models\NotifyMktLifeleadRequest;
use AntChain\INSURANCE_SAAS\Models\NotifyMktLifeleadResponse;
use AntChain\INSURANCE_SAAS\Models\ReceiptMktLifeleadRequest;
use AntChain\INSURANCE_SAAS\Models\ReceiptMktLifeleadResponse;
use AntChain\INSURANCE_SAAS\Models\RegisterMktLifeleadRequest;
use AntChain\INSURANCE_SAAS\Models\RegisterMktLifeleadResponse;
use AntChain\INSURANCE_SAAS\Models\QueryInquiryRequest;
use AntChain\INSURANCE_SAAS\Models\QueryInquiryResponse;
use AntChain\INSURANCE_SAAS\Models\SubmitInquiryRequest;
use AntChain\INSURANCE_SAAS\Models\SubmitInquiryResponse;
use AntChain\INSURANCE_SAAS\Models\QueryDataDisasterRequest;
use AntChain\INSURANCE_SAAS\Models\QueryDataDisasterResponse;
use AntChain\INSURANCE_SAAS\Models\QueryDataWeatherRequest;
use AntChain\INSURANCE_SAAS\Models\QueryDataWeatherResponse;
use AntChain\INSURANCE_SAAS\Models\SyncQuoteRequest;
use AntChain\INSURANCE_SAAS\Models\SyncQuoteResponse;
use AntChain\INSURANCE_SAAS\Models\ApplyUnderwritingRequest;
use AntChain\INSURANCE_SAAS\Models\ApplyUnderwritingResponse;
use AntChain\INSURANCE_SAAS\Models\QueryUnderwritingRequest;
use AntChain\INSURANCE_SAAS\Models\QueryUnderwritingResponse;
use AntChain\INSURANCE_SAAS\Models\QueryPolicyFileRequest;
use AntChain\INSURANCE_SAAS\Models\QueryPolicyFileResponse;
use AntChain\INSURANCE_SAAS\Models\ApplyInsureRequest;
use AntChain\INSURANCE_SAAS\Models\ApplyInsureResponse;
use AntChain\INSURANCE_SAAS\Models\NotifyPolicyResultRequest;
use AntChain\INSURANCE_SAAS\Models\NotifyPolicyResultResponse;
use AntChain\INSURANCE_SAAS\Models\ApplyClaimRequest;
use AntChain\INSURANCE_SAAS\Models\ApplyClaimResponse;
use AntChain\INSURANCE_SAAS\Models\CancelClaimRequest;
use AntChain\INSURANCE_SAAS\Models\CancelClaimResponse;
use AntChain\INSURANCE_SAAS\Models\UpdateClaimMaterialRequest;
use AntChain\INSURANCE_SAAS\Models\UpdateClaimMaterialResponse;
use AntChain\INSURANCE_SAAS\Models\ConfirmClaimSettleRequest;
use AntChain\INSURANCE_SAAS\Models\ConfirmClaimSettleResponse;
use AntChain\INSURANCE_SAAS\Models\FinishClaimSettleRequest;
use AntChain\INSURANCE_SAAS\Models\FinishClaimSettleResponse;
use AntChain\INSURANCE_SAAS\Models\ApplyEndorsementStrategyRequest;
use AntChain\INSURANCE_SAAS\Models\ApplyEndorsementStrategyResponse;
use AntChain\INSURANCE_SAAS\Models\SyncPolicyResultRequest;
use AntChain\INSURANCE_SAAS\Models\SyncPolicyResultResponse;
use AntChain\INSURANCE_SAAS\Models\QueryInsureResultRequest;
use AntChain\INSURANCE_SAAS\Models\QueryInsureResultResponse;
use AntChain\INSURANCE_SAAS\Models\ApplyInsureTestRequest;
use AntChain\INSURANCE_SAAS\Models\ApplyInsureTestResponse;
use AntChain\INSURANCE_SAAS\Models\SubmitInvestigateCaseRequest;
use AntChain\INSURANCE_SAAS\Models\SubmitInvestigateCaseResponse;
use AntChain\INSURANCE_SAAS\Models\QueryReverseCommissionRequest;
use AntChain\INSURANCE_SAAS\Models\QueryReverseCommissionResponse;
use AntChain\INSURANCE_SAAS\Models\GetEmbedcardUrlRequest;
use AntChain\INSURANCE_SAAS\Models\GetEmbedcardUrlResponse;
use AntChain\INSURANCE_SAAS\Models\IssueEmbedcardPaysucRequest;
use AntChain\INSURANCE_SAAS\Models\IssueEmbedcardPaysucResponse;
use AntChain\INSURANCE_SAAS\Models\GetEmbedoemautoinsuranceUrlRequest;
use AntChain\INSURANCE_SAAS\Models\GetEmbedoemautoinsuranceUrlResponse;
use AntChain\INSURANCE_SAAS\Models\GetRightplatformUrlRequest;
use AntChain\INSURANCE_SAAS\Models\GetRightplatformUrlResponse;
use AntChain\INSURANCE_SAAS\Models\UpdateRightplatformApplyinfoRequest;
use AntChain\INSURANCE_SAAS\Models\UpdateRightplatformApplyinfoResponse;
use AntChain\INSURANCE_SAAS\Models\NotifyInterestScenesubjectRequest;
use AntChain\INSURANCE_SAAS\Models\NotifyInterestScenesubjectResponse;
use AntChain\INSURANCE_SAAS\Models\QueryInterestSuppliersubjectRequest;
use AntChain\INSURANCE_SAAS\Models\QueryInterestSuppliersubjectResponse;
use AntChain\INSURANCE_SAAS\Models\NotifyInterestSupplierpolicyRequest;
use AntChain\INSURANCE_SAAS\Models\NotifyInterestSupplierpolicyResponse;
use AntChain\INSURANCE_SAAS\Models\GetInterestUrlRequest;
use AntChain\INSURANCE_SAAS\Models\GetInterestUrlResponse;
use AntChain\INSURANCE_SAAS\Models\QueryInterestSceneorderRequest;
use AntChain\INSURANCE_SAAS\Models\QueryInterestSceneorderResponse;
use AntChain\INSURANCE_SAAS\Models\NotifyInterestSupplierorderRequest;
use AntChain\INSURANCE_SAAS\Models\NotifyInterestSupplierorderResponse;
use AntChain\INSURANCE_SAAS\Models\ReceiveLeadMarketRequest;
use AntChain\INSURANCE_SAAS\Models\ReceiveLeadMarketResponse;
use AntChain\INSURANCE_SAAS\Models\GetMarketingInsureurlRequest;
use AntChain\INSURANCE_SAAS\Models\GetMarketingInsureurlResponse;
use AntChain\INSURANCE_SAAS\Models\CallbackMarketingEventRequest;
use AntChain\INSURANCE_SAAS\Models\CallbackMarketingEventResponse;
use AntChain\INSURANCE_SAAS\Models\CallbackMarketingPolicycancelRequest;
use AntChain\INSURANCE_SAAS\Models\CallbackMarketingPolicycancelResponse;
use AntChain\INSURANCE_SAAS\Models\QueryLeadMarketRequest;
use AntChain\INSURANCE_SAAS\Models\QueryLeadMarketResponse;
use AntChain\INSURANCE_SAAS\Models\NotifyAutoinsuranceEventRequest;
use AntChain\INSURANCE_SAAS\Models\NotifyAutoinsuranceEventResponse;
use AntChain\INSURANCE_SAAS\Models\UploadMktFileRequest;
use AntChain\INSURANCE_SAAS\Models\UploadMktFileResponse;
use AntChain\INSURANCE_SAAS\Models\CallbackMktEffectRequest;
use AntChain\INSURANCE_SAAS\Models\CallbackMktEffectResponse;
use AntChain\INSURANCE_SAAS\Models\ReceiveBusinessOpportunitiesRequest;
use AntChain\INSURANCE_SAAS\Models\ReceiveBusinessOpportunitiesResponse;
use AntChain\INSURANCE_SAAS\Models\CreateAntcloudGatewayxFileUploadResponse;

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
            // 转化数据条目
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
                    "sdk_version" => "1.13.9",
                    "_prod_code" => "INSURANCE_SAAS",
                    "_prod_channel" => "undefined"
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
     * Description: 客户查询会话记录
     * Summary: 客户查询会话记录
     * @param QueryAasButleragentSessionRequest $request
     * @return QueryAasButleragentSessionResponse
     */
    public function queryAasButleragentSession($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAasButleragentSessionEx($request, $headers, $runtime);
    }

    /**
     * Description: 客户查询会话记录
     * Summary: 客户查询会话记录
     * @param QueryAasButleragentSessionRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAasButleragentSessionResponse
     */
    public function queryAasButleragentSessionEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAasButleragentSessionResponse::fromMap($this->doRequest("1.0", "antcloud.insurancesaas.butleragent.session.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 智能保顾完整方案url获取
     * Summary: 智能保顾完整方案url获取
     * @param GetAasButleragentPlanurlRequest $request
     * @return GetAasButleragentPlanurlResponse
     */
    public function getAasButleragentPlanurl($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->getAasButleragentPlanurlEx($request, $headers, $runtime);
    }

    /**
     * Description: 智能保顾完整方案url获取
     * Summary: 智能保顾完整方案url获取
     * @param GetAasButleragentPlanurlRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return GetAasButleragentPlanurlResponse
     */
    public function getAasButleragentPlanurlEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return GetAasButleragentPlanurlResponse::fromMap($this->doRequest("1.0", "antcloud.insurancesaas.butleragent.planurl.get", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 获取智能保顾会话聊天url
     * Summary: 获取智能保顾会话聊天url
     * @param GetAasButleragentChaturlRequest $request
     * @return GetAasButleragentChaturlResponse
     */
    public function getAasButleragentChaturl($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->getAasButleragentChaturlEx($request, $headers, $runtime);
    }

    /**
     * Description: 获取智能保顾会话聊天url
     * Summary: 获取智能保顾会话聊天url
     * @param GetAasButleragentChaturlRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return GetAasButleragentChaturlResponse
     */
    public function getAasButleragentChaturlEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return GetAasButleragentChaturlResponse::fromMap($this->doRequest("1.0", "antcloud.insurancesaas.butleragent.chaturl.get", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 保险营销效果回传接口——媒体
     * Summary: 保险营销效果回传接口——媒体
     * @param CallbackMktLiveeffectRequest $request
     * @return CallbackMktLiveeffectResponse
     */
    public function callbackMktLiveeffect($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackMktLiveeffectEx($request, $headers, $runtime);
    }

    /**
     * Description: 保险营销效果回传接口——媒体
     * Summary: 保险营销效果回传接口——媒体
     * @param CallbackMktLiveeffectRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackMktLiveeffectResponse
     */
    public function callbackMktLiveeffectEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackMktLiveeffectResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mkt.liveeffect.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 保险实时营销提交
     * Summary: 保险实时营销提交
     * @param ApplyMktRealtimemktRequest $request
     * @return ApplyMktRealtimemktResponse
     */
    public function applyMktRealtimemkt($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->applyMktRealtimemktEx($request, $headers, $runtime);
    }

    /**
     * Description: 保险实时营销提交
     * Summary: 保险实时营销提交
     * @param ApplyMktRealtimemktRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApplyMktRealtimemktResponse
     */
    public function applyMktRealtimemktEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ApplyMktRealtimemktResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mkt.realtimemkt.apply", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 保司营销监测数据回传
     * Summary: 保司营销监测数据回传
     * @param CallbackMktMonitordataRequest $request
     * @return CallbackMktMonitordataResponse
     */
    public function callbackMktMonitordata($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackMktMonitordataEx($request, $headers, $runtime);
    }

    /**
     * Description: 保司营销监测数据回传
     * Summary: 保司营销监测数据回传
     * @param CallbackMktMonitordataRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackMktMonitordataResponse
     */
    public function callbackMktMonitordataEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackMktMonitordataResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mkt.monitordata.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 理想蚂蚁保项目
     * Summary: 理想蚂蚁保项目
     * @param NotifyEmbedoemautoinsuranceEventRequest $request
     * @return NotifyEmbedoemautoinsuranceEventResponse
     */
    public function notifyEmbedoemautoinsuranceEvent($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->notifyEmbedoemautoinsuranceEventEx($request, $headers, $runtime);
    }

    /**
     * Description: 理想蚂蚁保项目
     * Summary: 理想蚂蚁保项目
     * @param NotifyEmbedoemautoinsuranceEventRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return NotifyEmbedoemautoinsuranceEventResponse
     */
    public function notifyEmbedoemautoinsuranceEventEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return NotifyEmbedoemautoinsuranceEventResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.embedoemautoinsurance.event.notify", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 媒体点击统计数据回传
     * Summary: 媒体点击统计数据回传
     * @param CallbackMktMediastatisticaldataRequest $request
     * @return CallbackMktMediastatisticaldataResponse
     */
    public function callbackMktMediastatisticaldata($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackMktMediastatisticaldataEx($request, $headers, $runtime);
    }

    /**
     * Description: 媒体点击统计数据回传
     * Summary: 媒体点击统计数据回传
     * @param CallbackMktMediastatisticaldataRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackMktMediastatisticaldataResponse
     */
    public function callbackMktMediastatisticaldataEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackMktMediastatisticaldataResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mkt.mediastatisticaldata.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 营销效果节点数据（简版）
     * Summary: 营销效果节点数据（简版）
     * @param CallbackMktEffectsimpleRequest $request
     * @return CallbackMktEffectsimpleResponse
     */
    public function callbackMktEffectsimple($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackMktEffectsimpleEx($request, $headers, $runtime);
    }

    /**
     * Description: 营销效果节点数据（简版）
     * Summary: 营销效果节点数据（简版）
     * @param CallbackMktEffectsimpleRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackMktEffectsimpleResponse
     */
    public function callbackMktEffectsimpleEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackMktEffectsimpleResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mkt.effectsimple.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 保险营销服务商人群圈选
     * Summary: 保险营销服务商人群圈选
     * @param ApplyMktserviceproviderAudiencecircleRequest $request
     * @return ApplyMktserviceproviderAudiencecircleResponse
     */
    public function applyMktserviceproviderAudiencecircle($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->applyMktserviceproviderAudiencecircleEx($request, $headers, $runtime);
    }

    /**
     * Description: 保险营销服务商人群圈选
     * Summary: 保险营销服务商人群圈选
     * @param ApplyMktserviceproviderAudiencecircleRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApplyMktserviceproviderAudiencecircleResponse
     */
    public function applyMktserviceproviderAudiencecircleEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ApplyMktserviceproviderAudiencecircleResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mktserviceprovider.audiencecircle.apply", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 银行卡活跃度查询
     * Summary: 银行卡活跃度查询
     * @param QueryAasBankcardLivenessRequest $request
     * @return QueryAasBankcardLivenessResponse
     */
    public function queryAasBankcardLiveness($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAasBankcardLivenessEx($request, $headers, $runtime);
    }

    /**
     * Description: 银行卡活跃度查询
     * Summary: 银行卡活跃度查询
     * @param QueryAasBankcardLivenessRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAasBankcardLivenessResponse
     */
    public function queryAasBankcardLivenessEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAasBankcardLivenessResponse::fromMap($this->doRequest("1.0", "antcloud.insurancesaas.bankcard.liveness.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 付款后数据回传
     * Summary: 付款后数据回传
     * @param CallbackAasBankcardLivenessRequest $request
     * @return CallbackAasBankcardLivenessResponse
     */
    public function callbackAasBankcardLiveness($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackAasBankcardLivenessEx($request, $headers, $runtime);
    }

    /**
     * Description: 付款后数据回传
     * Summary: 付款后数据回传
     * @param CallbackAasBankcardLivenessRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackAasBankcardLivenessResponse
     */
    public function callbackAasBankcardLivenessEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackAasBankcardLivenessResponse::fromMap($this->doRequest("1.0", "antcloud.insurancesaas.bankcard.liveness.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 银行卡活跃度查询
     * Summary: 银行卡活跃度查询
     * @param QueryAasDataBankcardlivenessRequest $request
     * @return QueryAasDataBankcardlivenessResponse
     */
    public function queryAasDataBankcardliveness($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAasDataBankcardlivenessEx($request, $headers, $runtime);
    }

    /**
     * Description: 银行卡活跃度查询
     * Summary: 银行卡活跃度查询
     * @param QueryAasDataBankcardlivenessRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAasDataBankcardlivenessResponse
     */
    public function queryAasDataBankcardlivenessEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAasDataBankcardlivenessResponse::fromMap($this->doRequest("1.0", "antcloud.insurancesaas.data.bankcardliveness.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 付款后数据回传
     * Summary: 付款后数据回传
     * @param CallbackAasDataBankcardlivenessRequest $request
     * @return CallbackAasDataBankcardlivenessResponse
     */
    public function callbackAasDataBankcardliveness($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackAasDataBankcardlivenessEx($request, $headers, $runtime);
    }

    /**
     * Description: 付款后数据回传
     * Summary: 付款后数据回传
     * @param CallbackAasDataBankcardlivenessRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackAasDataBankcardlivenessResponse
     */
    public function callbackAasDataBankcardlivenessEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackAasDataBankcardlivenessResponse::fromMap($this->doRequest("1.0", "antcloud.insurancesaas.data.bankcardliveness.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 付款后数据回传v2-含第四期至第十三期扣款字段
     * Summary: 付款后数据回传v2-含第四期至第十三期扣款字段
     * @param V2AasDataBankcardlivenessCallbackRequest $request
     * @return V2AasDataBankcardlivenessCallbackResponse
     */
    public function v2AasDataBankcardlivenessCallback($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->v2AasDataBankcardlivenessCallbackEx($request, $headers, $runtime);
    }

    /**
     * Description: 付款后数据回传v2-含第四期至第十三期扣款字段
     * Summary: 付款后数据回传v2-含第四期至第十三期扣款字段
     * @param V2AasDataBankcardlivenessCallbackRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return V2AasDataBankcardlivenessCallbackResponse
     */
    public function v2AasDataBankcardlivenessCallbackEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return V2AasDataBankcardlivenessCallbackResponse::fromMap($this->doRequest("1.0", "antcloud.insurancesaas.data.bankcardliveness.callback.v2", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 营销人群底包析出结果查询
     * Summary: 营销人群底包析出结果查询
     * @param GetMktExtresulturlRequest $request
     * @return GetMktExtresulturlResponse
     */
    public function getMktExtresulturl($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->getMktExtresulturlEx($request, $headers, $runtime);
    }

    /**
     * Description: 营销人群底包析出结果查询
     * Summary: 营销人群底包析出结果查询
     * @param GetMktExtresulturlRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return GetMktExtresulturlResponse
     */
    public function getMktExtresulturlEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return GetMktExtresulturlResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mkt.extresulturl.get", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 商机接收-既往症人群评分-对客
     * Summary: 商机接收-既往症人群评分-对客
     * @param ReceiveLeadOpportunitiesRequest $request
     * @return ReceiveLeadOpportunitiesResponse
     */
    public function receiveLeadOpportunities($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->receiveLeadOpportunitiesEx($request, $headers, $runtime);
    }

    /**
     * Description: 商机接收-既往症人群评分-对客
     * Summary: 商机接收-既往症人群评分-对客
     * @param ReceiveLeadOpportunitiesRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ReceiveLeadOpportunitiesResponse
     */
    public function receiveLeadOpportunitiesEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.insurance.lead.opportunities.receive",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $receiveLeadOpportunitiesResponse = new ReceiveLeadOpportunitiesResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $receiveLeadOpportunitiesResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return ReceiveLeadOpportunitiesResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.lead.opportunities.receive", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 既往症线索供给方评分结果文件回传
     * Summary: 既往症线索供给方评分结果文件回传
     * @param PostbackLeadReceiveRequest $request
     * @return PostbackLeadReceiveResponse
     */
    public function postbackLeadReceive($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->postbackLeadReceiveEx($request, $headers, $runtime);
    }

    /**
     * Description: 既往症线索供给方评分结果文件回传
     * Summary: 既往症线索供给方评分结果文件回传
     * @param PostbackLeadReceiveRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return PostbackLeadReceiveResponse
     */
    public function postbackLeadReceiveEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.insurance.lead.receive.postback",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $postbackLeadReceiveResponse = new PostbackLeadReceiveResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $postbackLeadReceiveResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return PostbackLeadReceiveResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.lead.receive.postback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 寿险-营销效果回传
     * Summary: 寿险-营销效果回传
     * @param CallbackMktLifeeffectRequest $request
     * @return CallbackMktLifeeffectResponse
     */
    public function callbackMktLifeeffect($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackMktLifeeffectEx($request, $headers, $runtime);
    }

    /**
     * Description: 寿险-营销效果回传
     * Summary: 寿险-营销效果回传
     * @param CallbackMktLifeeffectRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackMktLifeeffectResponse
     */
    public function callbackMktLifeeffectEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackMktLifeeffectResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mkt.lifeeffect.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 寿险营销线索登记
     * Summary: 寿险营销线索登记
     * @param NotifyMktLifeleadRequest $request
     * @return NotifyMktLifeleadResponse
     */
    public function notifyMktLifelead($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->notifyMktLifeleadEx($request, $headers, $runtime);
    }

    /**
     * Description: 寿险营销线索登记
     * Summary: 寿险营销线索登记
     * @param NotifyMktLifeleadRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return NotifyMktLifeleadResponse
     */
    public function notifyMktLifeleadEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return NotifyMktLifeleadResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mkt.lifelead.notify", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 接收外部服务商外呼回执
     * Summary: 接收外部服务商外呼回执
     * @param ReceiptMktLifeleadRequest $request
     * @return ReceiptMktLifeleadResponse
     */
    public function receiptMktLifelead($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->receiptMktLifeleadEx($request, $headers, $runtime);
    }

    /**
     * Description: 接收外部服务商外呼回执
     * Summary: 接收外部服务商外呼回执
     * @param ReceiptMktLifeleadRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ReceiptMktLifeleadResponse
     */
    public function receiptMktLifeleadEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ReceiptMktLifeleadResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mkt.lifelead.receipt", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 寿险营销线索登记
     * Summary: 寿险营销线索登记
     * @param RegisterMktLifeleadRequest $request
     * @return RegisterMktLifeleadResponse
     */
    public function registerMktLifelead($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->registerMktLifeleadEx($request, $headers, $runtime);
    }

    /**
     * Description: 寿险营销线索登记
     * Summary: 寿险营销线索登记
     * @param RegisterMktLifeleadRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return RegisterMktLifeleadResponse
     */
    public function registerMktLifeleadEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return RegisterMktLifeleadResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mkt.lifelead.register", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 保险询报价结果查询
     * Summary: 保险询报价结果查询
     * @param QueryInquiryRequest $request
     * @return QueryInquiryResponse
     */
    public function queryInquiry($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryInquiryEx($request, $headers, $runtime);
    }

    /**
     * Description: 保险询报价结果查询
     * Summary: 保险询报价结果查询
     * @param QueryInquiryRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryInquiryResponse
     */
    public function queryInquiryEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryInquiryResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.inquiry.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 保险产品询价
     * Summary: 保险产品询价
     * @param SubmitInquiryRequest $request
     * @return SubmitInquiryResponse
     */
    public function submitInquiry($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->submitInquiryEx($request, $headers, $runtime);
    }

    /**
     * Description: 保险产品询价
     * Summary: 保险产品询价
     * @param SubmitInquiryRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return SubmitInquiryResponse
     */
    public function submitInquiryEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return SubmitInquiryResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.inquiry.submit", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 历史灾害查询
     * Summary: 历史灾害数据查询
     * @param QueryDataDisasterRequest $request
     * @return QueryDataDisasterResponse
     */
    public function queryDataDisaster($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryDataDisasterEx($request, $headers, $runtime);
    }

    /**
     * Description: 历史灾害查询
     * Summary: 历史灾害数据查询
     * @param QueryDataDisasterRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryDataDisasterResponse
     */
    public function queryDataDisasterEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryDataDisasterResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.data.disaster.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 实时天气预警
     * Summary: 实时天气预警
     * @param QueryDataWeatherRequest $request
     * @return QueryDataWeatherResponse
     */
    public function queryDataWeather($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryDataWeatherEx($request, $headers, $runtime);
    }

    /**
     * Description: 实时天气预警
     * Summary: 实时天气预警
     * @param QueryDataWeatherRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryDataWeatherResponse
     */
    public function queryDataWeatherEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryDataWeatherResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.data.weather.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 报价接口同步接口
     * Summary: 报价接口同步接口
     * @param SyncQuoteRequest $request
     * @return SyncQuoteResponse
     */
    public function syncQuote($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->syncQuoteEx($request, $headers, $runtime);
    }

    /**
     * Description: 报价接口同步接口
     * Summary: 报价接口同步接口
     * @param SyncQuoteRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return SyncQuoteResponse
     */
    public function syncQuoteEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return SyncQuoteResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.quote.sync", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 承保自核申请接口
     * Summary: 承保自核申请接口
     * @param ApplyUnderwritingRequest $request
     * @return ApplyUnderwritingResponse
     */
    public function applyUnderwriting($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->applyUnderwritingEx($request, $headers, $runtime);
    }

    /**
     * Description: 承保自核申请接口
     * Summary: 承保自核申请接口
     * @param ApplyUnderwritingRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApplyUnderwritingResponse
     */
    public function applyUnderwritingEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ApplyUnderwritingResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.underwriting.apply", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 承保自核结果查询接口
     * Summary: 承保自核结果查询接口
     * @param QueryUnderwritingRequest $request
     * @return QueryUnderwritingResponse
     */
    public function queryUnderwriting($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryUnderwritingEx($request, $headers, $runtime);
    }

    /**
     * Description: 承保自核结果查询接口
     * Summary: 承保自核结果查询接口
     * @param QueryUnderwritingRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryUnderwritingResponse
     */
    public function queryUnderwritingEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryUnderwritingResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.underwriting.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 根据保单号查询保单附件，并返回一个有效期为7天的ossurl
     * Summary: 保险科技保单附件查询接口
     * @param QueryPolicyFileRequest $request
     * @return QueryPolicyFileResponse
     */
    public function queryPolicyFile($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryPolicyFileEx($request, $headers, $runtime);
    }

    /**
     * Description: 根据保单号查询保单附件，并返回一个有效期为7天的ossurl
     * Summary: 保险科技保单附件查询接口
     * @param QueryPolicyFileRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryPolicyFileResponse
     */
    public function queryPolicyFileEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryPolicyFileResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.policy.file.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 保险SaaS投保申请接口
     * Summary: 投保申请接口
     * @param ApplyInsureRequest $request
     * @return ApplyInsureResponse
     */
    public function applyInsure($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->applyInsureEx($request, $headers, $runtime);
    }

    /**
     * Description: 保险SaaS投保申请接口
     * Summary: 投保申请接口
     * @param ApplyInsureRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApplyInsureResponse
     */
    public function applyInsureEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ApplyInsureResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.insure.apply", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 保单结果同步，注意：基于投保信息的保单结果同步。
     * Summary: 保单结果同步（依赖投保申请）
     * @param NotifyPolicyResultRequest $request
     * @return NotifyPolicyResultResponse
     */
    public function notifyPolicyResult($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->notifyPolicyResultEx($request, $headers, $runtime);
    }

    /**
     * Description: 保单结果同步，注意：基于投保信息的保单结果同步。
     * Summary: 保单结果同步（依赖投保申请）
     * @param NotifyPolicyResultRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return NotifyPolicyResultResponse
     */
    public function notifyPolicyResultEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return NotifyPolicyResultResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.policy.result.notify", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 报案接口
     * Summary: 保险科技 报案接口
     * @param ApplyClaimRequest $request
     * @return ApplyClaimResponse
     */
    public function applyClaim($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->applyClaimEx($request, $headers, $runtime);
    }

    /**
     * Description: 报案接口
     * Summary: 保险科技 报案接口
     * @param ApplyClaimRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApplyClaimResponse
     */
    public function applyClaimEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ApplyClaimResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.claim.apply", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 报案撤销（场景端）
     * Summary: 报案撤销（场景端）
     * @param CancelClaimRequest $request
     * @return CancelClaimResponse
     */
    public function cancelClaim($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->cancelClaimEx($request, $headers, $runtime);
    }

    /**
     * Description: 报案撤销（场景端）
     * Summary: 报案撤销（场景端）
     * @param CancelClaimRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CancelClaimResponse
     */
    public function cancelClaimEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CancelClaimResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.claim.cancel", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 报案材料更新（场景端）
     * Summary: 报案材料更新（场景端）
     * @param UpdateClaimMaterialRequest $request
     * @return UpdateClaimMaterialResponse
     */
    public function updateClaimMaterial($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->updateClaimMaterialEx($request, $headers, $runtime);
    }

    /**
     * Description: 报案材料更新（场景端）
     * Summary: 报案材料更新（场景端）
     * @param UpdateClaimMaterialRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return UpdateClaimMaterialResponse
     */
    public function updateClaimMaterialEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return UpdateClaimMaterialResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.claim.material.update", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 理赔结果确认（场景端）
     * Summary: 理赔结果确认（场景端）
     * @param ConfirmClaimSettleRequest $request
     * @return ConfirmClaimSettleResponse
     */
    public function confirmClaimSettle($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->confirmClaimSettleEx($request, $headers, $runtime);
    }

    /**
     * Description: 理赔结果确认（场景端）
     * Summary: 理赔结果确认（场景端）
     * @param ConfirmClaimSettleRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ConfirmClaimSettleResponse
     */
    public function confirmClaimSettleEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ConfirmClaimSettleResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.claim.settle.confirm", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 理赔结案通知（保司端）
     * Summary: 理赔结案通知（保司端）
     * @param FinishClaimSettleRequest $request
     * @return FinishClaimSettleResponse
     */
    public function finishClaimSettle($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->finishClaimSettleEx($request, $headers, $runtime);
    }

    /**
     * Description: 理赔结案通知（保司端）
     * Summary: 理赔结案通知（保司端）
     * @param FinishClaimSettleRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return FinishClaimSettleResponse
     */
    public function finishClaimSettleEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return FinishClaimSettleResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.claim.settle.finish", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 保险批改自核接口
     * Summary: 保险批改自核接口
     * @param ApplyEndorsementStrategyRequest $request
     * @return ApplyEndorsementStrategyResponse
     */
    public function applyEndorsementStrategy($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->applyEndorsementStrategyEx($request, $headers, $runtime);
    }

    /**
     * Description: 保险批改自核接口
     * Summary: 保险批改自核接口
     * @param ApplyEndorsementStrategyRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApplyEndorsementStrategyResponse
     */
    public function applyEndorsementStrategyEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ApplyEndorsementStrategyResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.endorsement.strategy.apply", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 保单信息离线同步
     * Summary: 保单信息离线同步
     * @param SyncPolicyResultRequest $request
     * @return SyncPolicyResultResponse
     */
    public function syncPolicyResult($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->syncPolicyResultEx($request, $headers, $runtime);
    }

    /**
     * Description: 保单信息离线同步
     * Summary: 保单信息离线同步
     * @param SyncPolicyResultRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return SyncPolicyResultResponse
     */
    public function syncPolicyResultEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return SyncPolicyResultResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.policy.result.sync", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 基于通知单号查询保险投保结果
     * Summary: 保险投保结果查询
     * @param QueryInsureResultRequest $request
     * @return QueryInsureResultResponse
     */
    public function queryInsureResult($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryInsureResultEx($request, $headers, $runtime);
    }

    /**
     * Description: 基于通知单号查询保险投保结果
     * Summary: 保险投保结果查询
     * @param QueryInsureResultRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryInsureResultResponse
     */
    public function queryInsureResultEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryInsureResultResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.insure.result.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 投保测试接口
     * Summary: 投保测试接口
     * @param ApplyInsureTestRequest $request
     * @return ApplyInsureTestResponse
     */
    public function applyInsureTest($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->applyInsureTestEx($request, $headers, $runtime);
    }

    /**
     * Description: 投保测试接口
     * Summary: 投保测试接口
     * @param ApplyInsureTestRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApplyInsureTestResponse
     */
    public function applyInsureTestEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ApplyInsureTestResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.insure.test.apply", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 本接口用于调查报案数据的提交
     * Summary: 调查报案提交接口
     * @param SubmitInvestigateCaseRequest $request
     * @return SubmitInvestigateCaseResponse
     */
    public function submitInvestigateCase($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->submitInvestigateCaseEx($request, $headers, $runtime);
    }

    /**
     * Description: 本接口用于调查报案数据的提交
     * Summary: 调查报案提交接口
     * @param SubmitInvestigateCaseRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return SubmitInvestigateCaseResponse
     */
    public function submitInvestigateCaseEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return SubmitInvestigateCaseResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.investigate.case.submit", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 回销结果查询接口
     * Summary: 回销结果查询接口
     * @param QueryReverseCommissionRequest $request
     * @return QueryReverseCommissionResponse
     */
    public function queryReverseCommission($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryReverseCommissionEx($request, $headers, $runtime);
    }

    /**
     * Description: 回销结果查询接口
     * Summary: 回销结果查询接口
     * @param QueryReverseCommissionRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryReverseCommissionResponse
     */
    public function queryReverseCommissionEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryReverseCommissionResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.reverse.commission.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 嵌入式保险服务卡片url链接获取
     * Summary: 嵌入式保险服务卡片url链接获取
     * @param GetEmbedcardUrlRequest $request
     * @return GetEmbedcardUrlResponse
     */
    public function getEmbedcardUrl($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->getEmbedcardUrlEx($request, $headers, $runtime);
    }

    /**
     * Description: 嵌入式保险服务卡片url链接获取
     * Summary: 嵌入式保险服务卡片url链接获取
     * @param GetEmbedcardUrlRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return GetEmbedcardUrlResponse
     */
    public function getEmbedcardUrlEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return GetEmbedcardUrlResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.embedcard.url.get", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 嵌入式保险服务打款成功出单接口
     * Summary: 嵌入式保险服务打款成功出单接口
     * @param IssueEmbedcardPaysucRequest $request
     * @return IssueEmbedcardPaysucResponse
     */
    public function issueEmbedcardPaysuc($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->issueEmbedcardPaysucEx($request, $headers, $runtime);
    }

    /**
     * Description: 嵌入式保险服务打款成功出单接口
     * Summary: 嵌入式保险服务打款成功出单接口
     * @param IssueEmbedcardPaysucRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return IssueEmbedcardPaysucResponse
     */
    public function issueEmbedcardPaysucEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return IssueEmbedcardPaysucResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.embedcard.paysuc.issue", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 嵌入式主机厂车险url链接获取
     * Summary: 嵌入式主机厂车险url链接获取
     * @param GetEmbedoemautoinsuranceUrlRequest $request
     * @return GetEmbedoemautoinsuranceUrlResponse
     */
    public function getEmbedoemautoinsuranceUrl($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->getEmbedoemautoinsuranceUrlEx($request, $headers, $runtime);
    }

    /**
     * Description: 嵌入式主机厂车险url链接获取
     * Summary: 嵌入式主机厂车险url链接获取
     * @param GetEmbedoemautoinsuranceUrlRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return GetEmbedoemautoinsuranceUrlResponse
     */
    public function getEmbedoemautoinsuranceUrlEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return GetEmbedoemautoinsuranceUrlResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.embedoemautoinsurance.url.get", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 场景方获取权益链接 
     * Summary: 场景方获取权益链接
     * @param GetRightplatformUrlRequest $request
     * @return GetRightplatformUrlResponse
     */
    public function getRightplatformUrl($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->getRightplatformUrlEx($request, $headers, $runtime);
    }

    /**
     * Description: 场景方获取权益链接 
     * Summary: 场景方获取权益链接
     * @param GetRightplatformUrlRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return GetRightplatformUrlResponse
     */
    public function getRightplatformUrlEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return GetRightplatformUrlResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.rightplatform.url.get", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 更新申请额度状态&投保人信息
     * Summary: 更新申请额度状态&投保人信息
     * @param UpdateRightplatformApplyinfoRequest $request
     * @return UpdateRightplatformApplyinfoResponse
     */
    public function updateRightplatformApplyinfo($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->updateRightplatformApplyinfoEx($request, $headers, $runtime);
    }

    /**
     * Description: 更新申请额度状态&投保人信息
     * Summary: 更新申请额度状态&投保人信息
     * @param UpdateRightplatformApplyinfoRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return UpdateRightplatformApplyinfoResponse
     */
    public function updateRightplatformApplyinfoEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return UpdateRightplatformApplyinfoResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.rightplatform.applyinfo.update", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 场景方标的信息通知
     * Summary: 场景方标的信息通知
     * @param NotifyInterestScenesubjectRequest $request
     * @return NotifyInterestScenesubjectResponse
     */
    public function notifyInterestScenesubject($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->notifyInterestScenesubjectEx($request, $headers, $runtime);
    }

    /**
     * Description: 场景方标的信息通知
     * Summary: 场景方标的信息通知
     * @param NotifyInterestScenesubjectRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return NotifyInterestScenesubjectResponse
     */
    public function notifyInterestScenesubjectEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return NotifyInterestScenesubjectResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.interest.scenesubject.notify", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 权益服务商标的信息查询
     * Summary: 权益服务商标的信息查询
     * @param QueryInterestSuppliersubjectRequest $request
     * @return QueryInterestSuppliersubjectResponse
     */
    public function queryInterestSuppliersubject($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryInterestSuppliersubjectEx($request, $headers, $runtime);
    }

    /**
     * Description: 权益服务商标的信息查询
     * Summary: 权益服务商标的信息查询
     * @param QueryInterestSuppliersubjectRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryInterestSuppliersubjectResponse
     */
    public function queryInterestSuppliersubjectEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryInterestSuppliersubjectResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.interest.suppliersubject.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 权益服务商投保后通知保单信息
     * Summary: 权益服务商投保后通知保单信息
     * @param NotifyInterestSupplierpolicyRequest $request
     * @return NotifyInterestSupplierpolicyResponse
     */
    public function notifyInterestSupplierpolicy($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->notifyInterestSupplierpolicyEx($request, $headers, $runtime);
    }

    /**
     * Description: 权益服务商投保后通知保单信息
     * Summary: 权益服务商投保后通知保单信息
     * @param NotifyInterestSupplierpolicyRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return NotifyInterestSupplierpolicyResponse
     */
    public function notifyInterestSupplierpolicyEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return NotifyInterestSupplierpolicyResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.interest.supplierpolicy.notify", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 场景方获取权益链接
     * Summary: 场景方获取权益链接
     * @param GetInterestUrlRequest $request
     * @return GetInterestUrlResponse
     */
    public function getInterestUrl($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->getInterestUrlEx($request, $headers, $runtime);
    }

    /**
     * Description: 场景方获取权益链接
     * Summary: 场景方获取权益链接
     * @param GetInterestUrlRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return GetInterestUrlResponse
     */
    public function getInterestUrlEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return GetInterestUrlResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.interest.url.get", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 场景方订单信息查询
     * Summary: 场景方订单信息查询
     * @param QueryInterestSceneorderRequest $request
     * @return QueryInterestSceneorderResponse
     */
    public function queryInterestSceneorder($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryInterestSceneorderEx($request, $headers, $runtime);
    }

    /**
     * Description: 场景方订单信息查询
     * Summary: 场景方订单信息查询
     * @param QueryInterestSceneorderRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryInterestSceneorderResponse
     */
    public function queryInterestSceneorderEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryInterestSceneorderResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.interest.sceneorder.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 权益服务商订单状态通知
     * Summary: 权益服务商订单状态通知
     * @param NotifyInterestSupplierorderRequest $request
     * @return NotifyInterestSupplierorderResponse
     */
    public function notifyInterestSupplierorder($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->notifyInterestSupplierorderEx($request, $headers, $runtime);
    }

    /**
     * Description: 权益服务商订单状态通知
     * Summary: 权益服务商订单状态通知
     * @param NotifyInterestSupplierorderRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return NotifyInterestSupplierorderResponse
     */
    public function notifyInterestSupplierorderEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return NotifyInterestSupplierorderResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.interest.supplierorder.notify", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 车险线索营销结果接收
     * Summary: 车险线索营销结果接收
     * @param ReceiveLeadMarketRequest $request
     * @return ReceiveLeadMarketResponse
     */
    public function receiveLeadMarket($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->receiveLeadMarketEx($request, $headers, $runtime);
    }

    /**
     * Description: 车险线索营销结果接收
     * Summary: 车险线索营销结果接收
     * @param ReceiveLeadMarketRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ReceiveLeadMarketResponse
     */
    public function receiveLeadMarketEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ReceiveLeadMarketResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.lead.market.receive", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 营销投保短链获取
     * Summary: 营销投保短链获取
     * @param GetMarketingInsureurlRequest $request
     * @return GetMarketingInsureurlResponse
     */
    public function getMarketingInsureurl($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->getMarketingInsureurlEx($request, $headers, $runtime);
    }

    /**
     * Description: 营销投保短链获取
     * Summary: 营销投保短链获取
     * @param GetMarketingInsureurlRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return GetMarketingInsureurlResponse
     */
    public function getMarketingInsureurlEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return GetMarketingInsureurlResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.marketing.insureurl.get", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 营销保单出单信息事件回传
     * Summary: 营销保单出单信息事件回传
     * @param CallbackMarketingEventRequest $request
     * @return CallbackMarketingEventResponse
     */
    public function callbackMarketingEvent($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackMarketingEventEx($request, $headers, $runtime);
    }

    /**
     * Description: 营销保单出单信息事件回传
     * Summary: 营销保单出单信息事件回传
     * @param CallbackMarketingEventRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackMarketingEventResponse
     */
    public function callbackMarketingEventEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackMarketingEventResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.marketing.event.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 营销退保信息回传
     * Summary: 营销退保事件回传
     * @param CallbackMarketingPolicycancelRequest $request
     * @return CallbackMarketingPolicycancelResponse
     */
    public function callbackMarketingPolicycancel($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackMarketingPolicycancelEx($request, $headers, $runtime);
    }

    /**
     * Description: 营销退保信息回传
     * Summary: 营销退保事件回传
     * @param CallbackMarketingPolicycancelRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackMarketingPolicycancelResponse
     */
    public function callbackMarketingPolicycancelEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackMarketingPolicycancelResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.marketing.policycancel.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 车险线索查询
     * Summary: 车险线索查询
     * @param QueryLeadMarketRequest $request
     * @return QueryLeadMarketResponse
     */
    public function queryLeadMarket($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryLeadMarketEx($request, $headers, $runtime);
    }

    /**
     * Description: 车险线索查询
     * Summary: 车险线索查询
     * @param QueryLeadMarketRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryLeadMarketResponse
     */
    public function queryLeadMarketEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryLeadMarketResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.lead.market.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 理想车险事件通知
     * Summary: 理想车险事件通知
     * @param NotifyAutoinsuranceEventRequest $request
     * @return NotifyAutoinsuranceEventResponse
     */
    public function notifyAutoinsuranceEvent($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->notifyAutoinsuranceEventEx($request, $headers, $runtime);
    }

    /**
     * Description: 理想车险事件通知
     * Summary: 理想车险事件通知
     * @param NotifyAutoinsuranceEventRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return NotifyAutoinsuranceEventResponse
     */
    public function notifyAutoinsuranceEventEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return NotifyAutoinsuranceEventResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.autoinsurance.event.notify", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分
     * Summary: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分
     * @param UploadMktFileRequest $request
     * @return UploadMktFileResponse
     */
    public function uploadMktFile($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->uploadMktFileEx($request, $headers, $runtime);
    }

    /**
     * Description: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分
     * Summary: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分
     * @param UploadMktFileRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return UploadMktFileResponse
     */
    public function uploadMktFileEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antcloud.insurance.mkt.file.upload",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $uploadMktFileResponse = new UploadMktFileResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $uploadMktFileResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return UploadMktFileResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mkt.file.upload", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 保险营销效果回传
     * Summary: 保险营销效果回传
     * @param CallbackMktEffectRequest $request
     * @return CallbackMktEffectResponse
     */
    public function callbackMktEffect($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->callbackMktEffectEx($request, $headers, $runtime);
    }

    /**
     * Description: 保险营销效果回传
     * Summary: 保险营销效果回传
     * @param CallbackMktEffectRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CallbackMktEffectResponse
     */
    public function callbackMktEffectEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CallbackMktEffectResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.mkt.effect.callback", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 商机数量推送接口
     * Summary: 商机数量接收
     * @param ReceiveBusinessOpportunitiesRequest $request
     * @return ReceiveBusinessOpportunitiesResponse
     */
    public function receiveBusinessOpportunities($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->receiveBusinessOpportunitiesEx($request, $headers, $runtime);
    }

    /**
     * Description: 商机数量推送接口
     * Summary: 商机数量接收
     * @param ReceiveBusinessOpportunitiesRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ReceiveBusinessOpportunitiesResponse
     */
    public function receiveBusinessOpportunitiesEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ReceiveBusinessOpportunitiesResponse::fromMap($this->doRequest("1.0", "antcloud.insurance.business.opportunities.receive", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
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
