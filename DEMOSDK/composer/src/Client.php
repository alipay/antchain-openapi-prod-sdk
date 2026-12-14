<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\DEMOSDK;

use AlibabaCloud\Tea\Utils\Utils;
use AlibabaCloud\Tea\Exception\TeaError;
use \Exception;
use AlibabaCloud\Tea\Exception\TeaUnableRetryError;
use AlibabaCloud\Tea\Tea;
use AlibabaCloud\Tea\Request;
use AntChain\Util\UtilClient;
use AlibabaCloud\Tea\RpcUtils\RpcUtils;

use AlibabaCloud\Tea\Utils\Utils\RuntimeOptions;
use AntChain\DEMOSDK\Models\QueryAlltestApiRequest;
use AntChain\DEMOSDK\Models\QueryAlltestApiResponse;
use AntChain\DEMOSDK\Models\TypeMcpResponseRequest;
use AntChain\DEMOSDK\Models\TypeMcpResponseResponse;
use AntChain\DEMOSDK\Models\DfffAxxxDdccRequest;
use AntChain\DEMOSDK\Models\DfffAxxxDdccResponse;
use AntChain\DEMOSDK\Models\ApiaPluginCreateRequest;
use AntChain\DEMOSDK\Models\ApiaPluginCreateResponse;
use AntChain\DEMOSDK\Models\ApibPluginCreateRequest;
use AntChain\DEMOSDK\Models\ApibPluginCreateResponse;
use AntChain\DEMOSDK\Models\CreateAntcloudGatewayxFileUploadRequest;
use AntChain\DEMOSDK\Models\ApicPluginCreateRequest;
use AntChain\DEMOSDK\Models\ApicPluginCreateResponse;
use AntChain\DEMOSDK\Models\AsdAsdwDdfRequest;
use AntChain\DEMOSDK\Models\AsdAsdwDdfResponse;
use AntChain\DEMOSDK\Models\BusinessDeployedEditRequest;
use AntChain\DEMOSDK\Models\BusinessDeployedEditResponse;
use AntChain\DEMOSDK\Models\SsdAaaSsdfRequest;
use AntChain\DEMOSDK\Models\SsdAaaSsdfResponse;
use AntChain\DEMOSDK\Models\CodingEidtBusinessRequest;
use AntChain\DEMOSDK\Models\CodingEidtBusinessResponse;
use AntChain\DEMOSDK\Models\TestStructOnlineRequest;
use AntChain\DEMOSDK\Models\TestStructOnlineResponse;
use AntChain\DEMOSDK\Models\TestaStructCreateRequest;
use AntChain\DEMOSDK\Models\TestaStructCreateResponse;
use AntChain\DEMOSDK\Models\QueryAaaSdkRequest;
use AntChain\DEMOSDK\Models\QueryAaaSdkResponse;
use AntChain\DEMOSDK\Models\QueryMultiCciuRequest;
use AntChain\DEMOSDK\Models\QueryMultiCciuResponse;
use AntChain\DEMOSDK\Models\QueryIamTestRequest;
use AntChain\DEMOSDK\Models\QueryIamTestResponse;
use AntChain\DEMOSDK\Models\TestIamSynchronousRequest;
use AntChain\DEMOSDK\Models\TestIamSynchronousResponse;
use AntChain\DEMOSDK\Models\IamIamIamRequest;
use AntChain\DEMOSDK\Models\IamIamIamResponse;
use AntChain\DEMOSDK\Models\TestIamPushRequest;
use AntChain\DEMOSDK\Models\TestIamPushResponse;
use AntChain\DEMOSDK\Models\QueryIamPushRequest;
use AntChain\DEMOSDK\Models\QueryIamPushResponse;
use AntChain\DEMOSDK\Models\IamApipushForRequest;
use AntChain\DEMOSDK\Models\IamApipushForResponse;
use AntChain\DEMOSDK\Models\ConfigQueryApiRequest;
use AntChain\DEMOSDK\Models\ConfigQueryApiResponse;
use AntChain\DEMOSDK\Models\SsssQaadsWwwdRequest;
use AntChain\DEMOSDK\Models\SsssQaadsWwwdResponse;
use AntChain\DEMOSDK\Models\ApiaCliAutocreateRequest;
use AntChain\DEMOSDK\Models\ApiaCliAutocreateResponse;
use AntChain\DEMOSDK\Models\ApiaAciCreateRequest;
use AntChain\DEMOSDK\Models\ApiaAciCreateResponse;
use AntChain\DEMOSDK\Models\BindAaaBbbCccRequest;
use AntChain\DEMOSDK\Models\BindAaaBbbCccResponse;
use AntChain\DEMOSDK\Models\QueryAaaCcdRequest;
use AntChain\DEMOSDK\Models\QueryAaaCcdResponse;
use AntChain\DEMOSDK\Models\BindXxxRequest;
use AntChain\DEMOSDK\Models\BindXxxResponse;
use AntChain\DEMOSDK\Models\QueryTxtRequest;
use AntChain\DEMOSDK\Models\QueryTxtResponse;
use AntChain\DEMOSDK\Models\ListTxtRequest;
use AntChain\DEMOSDK\Models\ListTxtResponse;
use AntChain\DEMOSDK\Models\QueryWorkbenchTestRequest;
use AntChain\DEMOSDK\Models\QueryWorkbenchTestResponse;
use AntChain\DEMOSDK\Models\ImportAbcdOneRequest;
use AntChain\DEMOSDK\Models\ImportAbcdOneResponse;
use AntChain\DEMOSDK\Models\PublishWorkbenchOneRequest;
use AntChain\DEMOSDK\Models\PublishWorkbenchOneResponse;
use AntChain\DEMOSDK\Models\PublishWorkbenchTwoRequest;
use AntChain\DEMOSDK\Models\PublishWorkbenchTwoResponse;
use AntChain\DEMOSDK\Models\PublishTwiceOneRequest;
use AntChain\DEMOSDK\Models\PublishTwiceOneResponse;
use AntChain\DEMOSDK\Models\ImportTwiceThreeRequest;
use AntChain\DEMOSDK\Models\ImportTwiceThreeResponse;
use AntChain\DEMOSDK\Models\PublishWorkbenchThreeRequest;
use AntChain\DEMOSDK\Models\PublishWorkbenchThreeResponse;
use AntChain\DEMOSDK\Models\PublishWorkbenchFourRequest;
use AntChain\DEMOSDK\Models\PublishWorkbenchFourResponse;
use AntChain\DEMOSDK\Models\QueryAaaQqqRequest;
use AntChain\DEMOSDK\Models\QueryAaaQqqResponse;
use AntChain\DEMOSDK\Models\CABRequest;
use AntChain\DEMOSDK\Models\CABResponse;
use AntChain\DEMOSDK\Models\AAARequest;
use AntChain\DEMOSDK\Models\AAAResponse;
use AntChain\DEMOSDK\Models\ApiAutotestCreateRequest;
use AntChain\DEMOSDK\Models\ApiAutotestCreateResponse;
use AntChain\DEMOSDK\Models\ZhongyipretestbZhongyipretestbZhongyipretestbRequest;
use AntChain\DEMOSDK\Models\ZhongyipretestbZhongyipretestbZhongyipretestbResponse;
use AntChain\DEMOSDK\Models\CreateAntcloudGatewayxFileUploadResponse;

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
            // test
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
                    "sdk_version" => "1.3.77",
                    "_prod_code" => "DEMOSDK",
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
     * Description: a
     * Summary: a
     * @param QueryAlltestApiRequest $request
     * @return QueryAlltestApiResponse
     */
    public function queryAlltestApi($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAlltestApiEx($request, $headers, $runtime);
    }

    /**
     * Description: a
     * Summary: a
     * @param QueryAlltestApiRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAlltestApiResponse
     */
    public function queryAlltestApiEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAlltestApiResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.alltest.api.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: mcp入参类型验证
     * Summary: mcp入参类型验证
     * @param TypeMcpResponseRequest $request
     * @return TypeMcpResponseResponse
     */
    public function typeMcpResponse($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->typeMcpResponseEx($request, $headers, $runtime);
    }

    /**
     * Description: mcp入参类型验证
     * Summary: mcp入参类型验证
     * @param TypeMcpResponseRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return TypeMcpResponseResponse
     */
    public function typeMcpResponseEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return TypeMcpResponseResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.mcp.response.type", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 未发布的接口订正L4
     * Summary: 未发布的接口订正L4
     * @param DfffAxxxDdccRequest $request
     * @return DfffAxxxDdccResponse
     */
    public function dfffAxxxDdcc($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->dfffAxxxDdccEx($request, $headers, $runtime);
    }

    /**
     * Description: 未发布的接口订正L4
     * Summary: 未发布的接口订正L4
     * @param DfffAxxxDdccRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return DfffAxxxDdccResponse
     */
    public function dfffAxxxDdccEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return DfffAxxxDdccResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.axxx.ddcc.dfff", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 这是plugin创建的接口A
     * Summary: 这是plugin创建的接口A
     * @param ApiaPluginCreateRequest $request
     * @return ApiaPluginCreateResponse
     */
    public function apiaPluginCreate($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->apiaPluginCreateEx($request, $headers, $runtime);
    }

    /**
     * Description: 这是plugin创建的接口A
     * Summary: 这是plugin创建的接口A
     * @param ApiaPluginCreateRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApiaPluginCreateResponse
     */
    public function apiaPluginCreateEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ApiaPluginCreateResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.plugin.create.apia", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 这是plugin创建的接口B
     * Summary: 这是plugin创建的接口B
     * @param ApibPluginCreateRequest $request
     * @return ApibPluginCreateResponse
     */
    public function apibPluginCreate($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->apibPluginCreateEx($request, $headers, $runtime);
    }

    /**
     * Description: 这是plugin创建的接口B
     * Summary: 这是plugin创建的接口B
     * @param ApibPluginCreateRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApibPluginCreateResponse
     */
    public function apibPluginCreateEx($request, $headers, $runtime){
        if (!Utils::isUnset($request->fileObject)) {
            $uploadReq = new CreateAntcloudGatewayxFileUploadRequest([
                "authToken" => $request->authToken,
                "apiCode" => "antchain.demosdk.plugin.create.apib",
                "fileName" => $request->fileObjectName
            ]);
            $uploadResp = $this->createAntcloudGatewayxFileUploadEx($uploadReq, $headers, $runtime);
            if (!UtilClient::isSuccess($uploadResp->resultCode, "ok")) {
                $apibPluginCreateResponse = new ApibPluginCreateResponse([
                    "reqMsgId" => $uploadResp->reqMsgId,
                    "resultCode" => $uploadResp->resultCode,
                    "resultMsg" => $uploadResp->resultMsg
                ]);
                return $apibPluginCreateResponse;
            }
            $uploadHeaders = UtilClient::parseUploadHeaders($uploadResp->uploadHeaders);
            UtilClient::putObject($request->fileObject, $uploadHeaders, $uploadResp->uploadUrl);
            $request->fileId = $uploadResp->fileId;
            $request->fileObject = null;
        }
        Utils::validateModel($request);
        return ApibPluginCreateResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.plugin.create.apib", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: plugin创建接口C
     * Summary: plugin创建接口C
     * @param ApicPluginCreateRequest $request
     * @return ApicPluginCreateResponse
     */
    public function apicPluginCreate($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->apicPluginCreateEx($request, $headers, $runtime);
    }

    /**
     * Description: plugin创建接口C
     * Summary: plugin创建接口C
     * @param ApicPluginCreateRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApicPluginCreateResponse
     */
    public function apicPluginCreateEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ApicPluginCreateResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.plugin.create.apic", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: aaa
     * Summary: aaa
     * @param AsdAsdwDdfRequest $request
     * @return AsdAsdwDdfResponse
     */
    public function asdAsdwDdf($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->asdAsdwDdfEx($request, $headers, $runtime);
    }

    /**
     * Description: aaa
     * Summary: aaa
     * @param AsdAsdwDdfRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return AsdAsdwDdfResponse
     */
    public function asdAsdwDdfEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return AsdAsdwDdfResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.asdw.ddf.asd", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 已部署的接口订正L4
     * Summary: 已部署的接口订正L4
     * @param BusinessDeployedEditRequest $request
     * @return BusinessDeployedEditResponse
     */
    public function businessDeployedEdit($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->businessDeployedEditEx($request, $headers, $runtime);
    }

    /**
     * Description: 已部署的接口订正L4
     * Summary: 已部署的接口订正L4
     * @param BusinessDeployedEditRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return BusinessDeployedEditResponse
     */
    public function businessDeployedEditEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return BusinessDeployedEditResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.deployed.edit.business", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: aaa
     * Summary: aaa
     * @param SsdAaaSsdfRequest $request
     * @return SsdAaaSsdfResponse
     */
    public function ssdAaaSsdf($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->ssdAaaSsdfEx($request, $headers, $runtime);
    }

    /**
     * Description: aaa
     * Summary: aaa
     * @param SsdAaaSsdfRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return SsdAaaSsdfResponse
     */
    public function ssdAaaSsdfEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return SsdAaaSsdfResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.aaa.ssdf.ssd", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 未部署的接口订正L4
     * Summary: 未部署的接口订正L4
     * @param CodingEidtBusinessRequest $request
     * @return CodingEidtBusinessResponse
     */
    public function codingEidtBusiness($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->codingEidtBusinessEx($request, $headers, $runtime);
    }

    /**
     * Description: 未部署的接口订正L4
     * Summary: 未部署的接口订正L4
     * @param CodingEidtBusinessRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CodingEidtBusinessResponse
     */
    public function codingEidtBusinessEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CodingEidtBusinessResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.eidt.business.coding", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 用于结构体上线测试
     * Summary: 用于结构体上线测试
     * @param TestStructOnlineRequest $request
     * @return TestStructOnlineResponse
     */
    public function testStructOnline($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->testStructOnlineEx($request, $headers, $runtime);
    }

    /**
     * Description: 用于结构体上线测试
     * Summary: 用于结构体上线测试
     * @param TestStructOnlineRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return TestStructOnlineResponse
     */
    public function testStructOnlineEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return TestStructOnlineResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.struct.online.test", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 结构体测试·edit for test18
     * Summary: 结构体测试·edit for test18
     * @param TestaStructCreateRequest $request
     * @return TestaStructCreateResponse
     */
    public function testaStructCreate($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->testaStructCreateEx($request, $headers, $runtime);
    }

    /**
     * Description: 结构体测试·edit for test18
     * Summary: 结构体测试·edit for test18
     * @param TestaStructCreateRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return TestaStructCreateResponse
     */
    public function testaStructCreateEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return TestaStructCreateResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.struct.create.testa", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 这是测试的
     * Summary: 这是测试的
     * @param QueryAaaSdkRequest $request
     * @return QueryAaaSdkResponse
     */
    public function queryAaaSdk($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAaaSdkEx($request, $headers, $runtime);
    }

    /**
     * Description: 这是测试的
     * Summary: 这是测试的
     * @param QueryAaaSdkRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAaaSdkResponse
     */
    public function queryAaaSdkEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAaaSdkResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.aaa.sdk.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 已发布的接口订正L4
     * Summary: 已发布的接口订正L4
     * @param QueryMultiCciuRequest $request
     * @return QueryMultiCciuResponse
     */
    public function queryMultiCciu($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryMultiCciuEx($request, $headers, $runtime);
    }

    /**
     * Description: 已发布的接口订正L4
     * Summary: 已发布的接口订正L4
     * @param QueryMultiCciuRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryMultiCciuResponse
     */
    public function queryMultiCciuEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryMultiCciuResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.multi.cciu.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: a
     * Summary: a
     * @param QueryIamTestRequest $request
     * @return QueryIamTestResponse
     */
    public function queryIamTest($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryIamTestEx($request, $headers, $runtime);
    }

    /**
     * Description: a
     * Summary: a
     * @param QueryIamTestRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryIamTestResponse
     */
    public function queryIamTestEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryIamTestResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.iam.test.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: iam同步测试
     * Summary: iam同步测试
     * @param TestIamSynchronousRequest $request
     * @return TestIamSynchronousResponse
     */
    public function testIamSynchronous($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->testIamSynchronousEx($request, $headers, $runtime);
    }

    /**
     * Description: iam同步测试
     * Summary: iam同步测试
     * @param TestIamSynchronousRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return TestIamSynchronousResponse
     */
    public function testIamSynchronousEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return TestIamSynchronousResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.iam.synchronous.test", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: iam同步测试
     * Summary: iam同步测试
     * @param IamIamIamRequest $request
     * @return IamIamIamResponse
     */
    public function iamIamIam($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->iamIamIamEx($request, $headers, $runtime);
    }

    /**
     * Description: iam同步测试
     * Summary: iam同步测试
     * @param IamIamIamRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return IamIamIamResponse
     */
    public function iamIamIamEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return IamIamIamResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.iam.iam.iam", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: iam推送测试
     * Summary: iam推送测试
     * @param TestIamPushRequest $request
     * @return TestIamPushResponse
     */
    public function testIamPush($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->testIamPushEx($request, $headers, $runtime);
    }

    /**
     * Description: iam推送测试
     * Summary: iam推送测试
     * @param TestIamPushRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return TestIamPushResponse
     */
    public function testIamPushEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return TestIamPushResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.iam.push.test", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: test
     * Summary: test
     * @param QueryIamPushRequest $request
     * @return QueryIamPushResponse
     */
    public function queryIamPush($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryIamPushEx($request, $headers, $runtime);
    }

    /**
     * Description: test
     * Summary: test
     * @param QueryIamPushRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryIamPushResponse
     */
    public function queryIamPushEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryIamPushResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.iam.push.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: test
     * Summary: test
     * @param IamApipushForRequest $request
     * @return IamApipushForResponse
     */
    public function iamApipushFor($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->iamApipushForEx($request, $headers, $runtime);
    }

    /**
     * Description: test
     * Summary: test
     * @param IamApipushForRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return IamApipushForResponse
     */
    public function iamApipushForEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return IamApipushForResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.apipush.for.iam", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: queryApiConfig接口优化
     * Summary: queryApiConfig接口优化
     * @param ConfigQueryApiRequest $request
     * @return ConfigQueryApiResponse
     */
    public function configQueryApi($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->configQueryApiEx($request, $headers, $runtime);
    }

    /**
     * Description: queryApiConfig接口优化
     * Summary: queryApiConfig接口优化
     * @param ConfigQueryApiRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ConfigQueryApiResponse
     */
    public function configQueryApiEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ConfigQueryApiResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.query.api.config", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: test
     * Summary: test
     * @param SsssQaadsWwwdRequest $request
     * @return SsssQaadsWwwdResponse
     */
    public function ssssQaadsWwwd($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->ssssQaadsWwwdEx($request, $headers, $runtime);
    }

    /**
     * Description: test
     * Summary: test
     * @param SsssQaadsWwwdRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return SsssQaadsWwwdResponse
     */
    public function ssssQaadsWwwdEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return SsssQaadsWwwdResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.qaads.wwwd.ssss", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 这是cli自动创建的接口
     * Summary: 这是cli自动创建的接口
     * @param ApiaCliAutocreateRequest $request
     * @return ApiaCliAutocreateResponse
     */
    public function apiaCliAutocreate($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->apiaCliAutocreateEx($request, $headers, $runtime);
    }

    /**
     * Description: 这是cli自动创建的接口
     * Summary: 这是cli自动创建的接口
     * @param ApiaCliAutocreateRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApiaCliAutocreateResponse
     */
    public function apiaCliAutocreateEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ApiaCliAutocreateResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.cli.autocreate.apia", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 自动化创建接口a
     * Summary: 自动化创建接口a
     * @param ApiaAciCreateRequest $request
     * @return ApiaAciCreateResponse
     */
    public function apiaAciCreate($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->apiaAciCreateEx($request, $headers, $runtime);
    }

    /**
     * Description: 自动化创建接口a
     * Summary: 自动化创建接口a
     * @param ApiaAciCreateRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApiaAciCreateResponse
     */
    public function apiaAciCreateEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ApiaAciCreateResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.aci.create.apia", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 自动化测试创建test，请勿修改、删除
     * Summary: 自动化测试创建test，请勿修改、删除
     * @param BindAaaBbbCccRequest $request
     * @return BindAaaBbbCccResponse
     */
    public function bindAaaBbbCcc($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->bindAaaBbbCccEx($request, $headers, $runtime);
    }

    /**
     * Description: 自动化测试创建test，请勿修改、删除
     * Summary: 自动化测试创建test，请勿修改、删除
     * @param BindAaaBbbCccRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return BindAaaBbbCccResponse
     */
    public function bindAaaBbbCccEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return BindAaaBbbCccResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.aaa.bbb.ccc.bind", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 自动化测试创建test，请勿修改、删除
     * Summary: 自动化测试创建test，请勿修改、删除
     * @param QueryAaaCcdRequest $request
     * @return QueryAaaCcdResponse
     */
    public function queryAaaCcd($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAaaCcdEx($request, $headers, $runtime);
    }

    /**
     * Description: 自动化测试创建test，请勿修改、删除
     * Summary: 自动化测试创建test，请勿修改、删除
     * @param QueryAaaCcdRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAaaCcdResponse
     */
    public function queryAaaCcdEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAaaCcdResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.aaa.ccd.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 自动化测试创建test，请勿修改、删除
     * Summary: 自动化测试创建test，请勿修改、删除
     * @param BindXxxRequest $request
     * @return BindXxxResponse
     */
    public function bindXxx($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->bindXxxEx($request, $headers, $runtime);
    }

    /**
     * Description: 自动化测试创建test，请勿修改、删除
     * Summary: 自动化测试创建test，请勿修改、删除
     * @param BindXxxRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return BindXxxResponse
     */
    public function bindXxxEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return BindXxxResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.xxx.bind", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 测试api流程
     * Summary: 测试api流程
     * @param QueryTxtRequest $request
     * @return QueryTxtResponse
     */
    public function queryTxt($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryTxtEx($request, $headers, $runtime);
    }

    /**
     * Description: 测试api流程
     * Summary: 测试api流程
     * @param QueryTxtRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryTxtResponse
     */
    public function queryTxtEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryTxtResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.txt.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: desc
     * Summary: desc
     * @param ListTxtRequest $request
     * @return ListTxtResponse
     */
    public function listTxt($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->listTxtEx($request, $headers, $runtime);
    }

    /**
     * Description: desc
     * Summary: desc
     * @param ListTxtRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ListTxtResponse
     */
    public function listTxtEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ListTxtResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.txt.list", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 用于个人工作台二期测试使用测试test
     * Summary: 用于个人工作台二期测试使用测试test
     * @param QueryWorkbenchTestRequest $request
     * @return QueryWorkbenchTestResponse
     */
    public function queryWorkbenchTest($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryWorkbenchTestEx($request, $headers, $runtime);
    }

    /**
     * Description: 用于个人工作台二期测试使用测试test
     * Summary: 用于个人工作台二期测试使用测试test
     * @param QueryWorkbenchTestRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryWorkbenchTestResponse
     */
    public function queryWorkbenchTestEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryWorkbenchTestResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.workbench.test.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 个人工作台二期测试接口
     * Summary: 个人工作台二期测试接口
     * @param ImportAbcdOneRequest $request
     * @return ImportAbcdOneResponse
     */
    public function importAbcdOne($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->importAbcdOneEx($request, $headers, $runtime);
    }

    /**
     * Description: 个人工作台二期测试接口
     * Summary: 个人工作台二期测试接口
     * @param ImportAbcdOneRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ImportAbcdOneResponse
     */
    public function importAbcdOneEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ImportAbcdOneResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.abcd.one.import", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 个人工作台测试使用
     * Summary: 个人工作台测试使用
     * @param PublishWorkbenchOneRequest $request
     * @return PublishWorkbenchOneResponse
     */
    public function publishWorkbenchOne($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->publishWorkbenchOneEx($request, $headers, $runtime);
    }

    /**
     * Description: 个人工作台测试使用
     * Summary: 个人工作台测试使用
     * @param PublishWorkbenchOneRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return PublishWorkbenchOneResponse
     */
    public function publishWorkbenchOneEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return PublishWorkbenchOneResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.workbench.one.publish", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 个人工作台测试
     * Summary: 个人工作台测试
     * @param PublishWorkbenchTwoRequest $request
     * @return PublishWorkbenchTwoResponse
     */
    public function publishWorkbenchTwo($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->publishWorkbenchTwoEx($request, $headers, $runtime);
    }

    /**
     * Description: 个人工作台测试
     * Summary: 个人工作台测试
     * @param PublishWorkbenchTwoRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return PublishWorkbenchTwoResponse
     */
    public function publishWorkbenchTwoEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return PublishWorkbenchTwoResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.workbench.two.publish", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 个人工作台二期预发测试1
     * Summary: 个人工作台二期预发测试1
     * @param PublishTwiceOneRequest $request
     * @return PublishTwiceOneResponse
     */
    public function publishTwiceOne($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->publishTwiceOneEx($request, $headers, $runtime);
    }

    /**
     * Description: 个人工作台二期预发测试1
     * Summary: 个人工作台二期预发测试1
     * @param PublishTwiceOneRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return PublishTwiceOneResponse
     */
    public function publishTwiceOneEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return PublishTwiceOneResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.twice.one.publish", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 个人工作台二期预发测试
     * Summary: 个人工作台二期预发测试
     * @param ImportTwiceThreeRequest $request
     * @return ImportTwiceThreeResponse
     */
    public function importTwiceThree($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->importTwiceThreeEx($request, $headers, $runtime);
    }

    /**
     * Description: 个人工作台二期预发测试
     * Summary: 个人工作台二期预发测试
     * @param ImportTwiceThreeRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ImportTwiceThreeResponse
     */
    public function importTwiceThreeEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ImportTwiceThreeResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.twice.three.import", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 个人工作台测试使用
     * Summary: 个人工作台测试使用
     * @param PublishWorkbenchThreeRequest $request
     * @return PublishWorkbenchThreeResponse
     */
    public function publishWorkbenchThree($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->publishWorkbenchThreeEx($request, $headers, $runtime);
    }

    /**
     * Description: 个人工作台测试使用
     * Summary: 个人工作台测试使用
     * @param PublishWorkbenchThreeRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return PublishWorkbenchThreeResponse
     */
    public function publishWorkbenchThreeEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return PublishWorkbenchThreeResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.workbench.three.publish", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 个人工作台测试使用
     * Summary: 个人工作台测试使用
     * @param PublishWorkbenchFourRequest $request
     * @return PublishWorkbenchFourResponse
     */
    public function publishWorkbenchFour($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->publishWorkbenchFourEx($request, $headers, $runtime);
    }

    /**
     * Description: 个人工作台测试使用
     * Summary: 个人工作台测试使用
     * @param PublishWorkbenchFourRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return PublishWorkbenchFourResponse
     */
    public function publishWorkbenchFourEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return PublishWorkbenchFourResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.workbench.four.publish", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: AAAA
     * Summary: AAAA
     * @param QueryAaaQqqRequest $request
     * @return QueryAaaQqqResponse
     */
    public function queryAaaQqq($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->queryAaaQqqEx($request, $headers, $runtime);
    }

    /**
     * Description: AAAA
     * Summary: AAAA
     * @param QueryAaaQqqRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return QueryAaaQqqResponse
     */
    public function queryAaaQqqEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return QueryAaaQqqResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.aaa.qqq.query", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: a
     * Summary: a
     * @param CABRequest $request
     * @return CABResponse
     */
    public function cAB($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->cABEx($request, $headers, $runtime);
    }

    /**
     * Description: a
     * Summary: a
     * @param CABRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return CABResponse
     */
    public function cABEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return CABResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.a.b.c", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 测试
     * Summary: 测试
     * @param AAARequest $request
     * @return AAAResponse
     */
    public function aAA($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->aAAEx($request, $headers, $runtime);
    }

    /**
     * Description: 测试
     * Summary: 测试
     * @param AAARequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return AAAResponse
     */
    public function aAAEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return AAAResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.a.a.a", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 自动化测试使用
     * Summary: 自动化测试使用
     * @param ApiAutotestCreateRequest $request
     * @return ApiAutotestCreateResponse
     */
    public function apiAutotestCreate($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->apiAutotestCreateEx($request, $headers, $runtime);
    }

    /**
     * Description: 自动化测试使用
     * Summary: 自动化测试使用
     * @param ApiAutotestCreateRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ApiAutotestCreateResponse
     */
    public function apiAutotestCreateEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ApiAutotestCreateResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.autotest.create.api", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
    }

    /**
     * Description: 这是编辑后的描述
     * Summary: 这是编辑后的描述
     * @param ZhongyipretestbZhongyipretestbZhongyipretestbRequest $request
     * @return ZhongyipretestbZhongyipretestbZhongyipretestbResponse
     */
    public function zhongyipretestbZhongyipretestbZhongyipretestb($request){
        $runtime = new RuntimeOptions([]);
        $headers = [];
        return $this->zhongyipretestbZhongyipretestbZhongyipretestbEx($request, $headers, $runtime);
    }

    /**
     * Description: 这是编辑后的描述
     * Summary: 这是编辑后的描述
     * @param ZhongyipretestbZhongyipretestbZhongyipretestbRequest $request
     * @param string[] $headers
     * @param RuntimeOptions $runtime
     * @return ZhongyipretestbZhongyipretestbZhongyipretestbResponse
     */
    public function zhongyipretestbZhongyipretestbZhongyipretestbEx($request, $headers, $runtime){
        Utils::validateModel($request);
        return ZhongyipretestbZhongyipretestbZhongyipretestbResponse::fromMap($this->doRequest("1.0", "antchain.demosdk.zhongyipretestb.zhongyipretestb.zhongyipretestb", "HTTPS", "POST", "/gateway.do", Tea::merge($request), $headers, $runtime));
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
