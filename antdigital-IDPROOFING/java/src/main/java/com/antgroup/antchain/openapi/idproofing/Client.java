// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.idproofing;

import com.aliyun.tea.*;
import com.aliyun.tea.interceptor.InterceptorChain;
import com.aliyun.tea.interceptor.RuntimeOptionsInterceptor;
import com.aliyun.tea.interceptor.RequestInterceptor;
import com.aliyun.tea.interceptor.ResponseInterceptor;
import com.antgroup.antchain.openapi.idproofing.models.*;

public class Client {

    private final static InterceptorChain interceptorChain = InterceptorChain.create();

    public String _endpoint;
    public String _regionId;
    public String _accessKeyId;
    public String _accessKeySecret;
    public String _protocol;
    public String _userAgent;
    public Number _readTimeout;
    public Number _connectTimeout;
    public String _httpProxy;
    public String _httpsProxy;
    public String _socks5Proxy;
    public String _socks5NetWork;
    public String _noProxy;
    public Number _maxIdleConns;
    public String _securityToken;
    public Number _maxIdleTimeMillis;
    public Number _keepAliveDurationMillis;
    public Number _maxRequests;
    public Number _maxRequestsPerHost;
    /**
     * <b>description</b> :
     * <p>Init client with Config</p>
     * 
     * @param config config contains the necessary information to create a client
     */
    public Client(Config config) throws Exception {
        if (com.aliyun.teautil.Common.isUnset(config)) {
            throw new TeaException(TeaConverter.buildMap(
                new TeaPair("code", "ParameterMissing"),
                new TeaPair("message", "'config' can not be unset")
            ));
        }

        this._accessKeyId = config.accessKeyId;
        this._accessKeySecret = config.accessKeySecret;
        this._securityToken = config.securityToken;
        this._endpoint = config.endpoint;
        this._protocol = config.protocol;
        this._userAgent = config.userAgent;
        this._readTimeout = com.aliyun.teautil.Common.defaultNumber(config.readTimeout, 20000);
        this._connectTimeout = com.aliyun.teautil.Common.defaultNumber(config.connectTimeout, 20000);
        this._httpProxy = config.httpProxy;
        this._httpsProxy = config.httpsProxy;
        this._noProxy = config.noProxy;
        this._socks5Proxy = config.socks5Proxy;
        this._socks5NetWork = config.socks5NetWork;
        this._maxIdleConns = com.aliyun.teautil.Common.defaultNumber(config.maxIdleConns, 60000);
        this._maxIdleTimeMillis = com.aliyun.teautil.Common.defaultNumber(config.maxIdleTimeMillis, 5);
        this._keepAliveDurationMillis = com.aliyun.teautil.Common.defaultNumber(config.keepAliveDurationMillis, 5000);
        this._maxRequests = com.aliyun.teautil.Common.defaultNumber(config.maxRequests, 100);
        this._maxRequestsPerHost = com.aliyun.teautil.Common.defaultNumber(config.maxRequestsPerHost, 100);
    }

    /**
     * <b>description</b> :
     * <p>Encapsulate the request and invoke the network</p>
     * 
     * @param action api name
     * @param protocol http or https
     * @param method e.g. GET
     * @param pathname pathname of every api
     * @param request which contains request params
     * @param runtime which controls some details of call api, such as retry times
     * @return the response
     */
    public java.util.Map<String, ?> doRequest(String version, String action, String protocol, String method, String pathname, java.util.Map<String, ?> request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        java.util.Map<String, Object> runtime_ = TeaConverter.buildMap(
            new TeaPair("timeouted", "retry"),
            new TeaPair("readTimeout", com.aliyun.teautil.Common.defaultNumber(runtime.readTimeout, _readTimeout)),
            new TeaPair("connectTimeout", com.aliyun.teautil.Common.defaultNumber(runtime.connectTimeout, _connectTimeout)),
            new TeaPair("httpProxy", com.aliyun.teautil.Common.defaultString(runtime.httpProxy, _httpProxy)),
            new TeaPair("httpsProxy", com.aliyun.teautil.Common.defaultString(runtime.httpsProxy, _httpsProxy)),
            new TeaPair("noProxy", com.aliyun.teautil.Common.defaultString(runtime.noProxy, _noProxy)),
            new TeaPair("maxIdleConns", com.aliyun.teautil.Common.defaultNumber(runtime.maxIdleConns, _maxIdleConns)),
            new TeaPair("maxIdleTimeMillis", _maxIdleTimeMillis),
            new TeaPair("keepAliveDuration", _keepAliveDurationMillis),
            new TeaPair("maxRequests", _maxRequests),
            new TeaPair("maxRequestsPerHost", _maxRequestsPerHost),
            new TeaPair("retry", TeaConverter.buildMap(
                new TeaPair("retryable", runtime.autoretry),
                new TeaPair("maxAttempts", com.aliyun.teautil.Common.defaultNumber(runtime.maxAttempts, 3))
            )),
            new TeaPair("backoff", TeaConverter.buildMap(
                new TeaPair("policy", com.aliyun.teautil.Common.defaultString(runtime.backoffPolicy, "no")),
                new TeaPair("period", com.aliyun.teautil.Common.defaultNumber(runtime.backoffPeriod, 1))
            )),
            new TeaPair("ignoreSSL", runtime.ignoreSSL)
        );

        TeaRequest _lastRequest = null;
        Exception _lastException = null;
        long _now = System.currentTimeMillis();
        int _retryTimes = 0;
        while (Tea.allowRetry((java.util.Map<String, Object>) runtime_.get("retry"), _retryTimes, _now)) {
            if (_retryTimes > 0) {
                int backoffTime = Tea.getBackoffTime(runtime_.get("backoff"), _retryTimes);
                if (backoffTime > 0) {
                    Tea.sleep(backoffTime);
                }
            }
            _retryTimes = _retryTimes + 1;
            try {
                TeaRequest request_ = new TeaRequest();
                request_.protocol = com.aliyun.teautil.Common.defaultString(_protocol, protocol);
                request_.method = method;
                request_.pathname = pathname;
                request_.query = TeaConverter.buildMap(
                    new TeaPair("method", action),
                    new TeaPair("version", version),
                    new TeaPair("sign_type", "HmacSHA1"),
                    new TeaPair("req_time", com.antgroup.antchain.openapi.antchain.util.AntchainUtils.getTimestamp()),
                    new TeaPair("req_msg_id", com.antgroup.antchain.openapi.antchain.util.AntchainUtils.getNonce()),
                    new TeaPair("access_key", _accessKeyId),
                    new TeaPair("base_sdk_version", "TeaSDK-2.0"),
                    new TeaPair("sdk_version", "1.1.22"),
                    new TeaPair("_prod_code", "IDPROOFING"),
                    new TeaPair("_prod_channel", "default")
                );
                if (!com.aliyun.teautil.Common.empty(_securityToken)) {
                    request_.query.put("security_token", _securityToken);
                }

                request_.headers = TeaConverter.merge(String.class,
                    TeaConverter.buildMap(
                        new TeaPair("host", com.aliyun.teautil.Common.defaultString(_endpoint, "openapi.antchain.antgroup.com")),
                        new TeaPair("user-agent", com.aliyun.teautil.Common.getUserAgent(_userAgent))
                    ),
                    headers
                );
                java.util.Map<String, Object> tmp = com.aliyun.teautil.Common.anyifyMapValue(com.aliyun.common.Common.query(request));
                request_.body = Tea.toReadable(com.aliyun.teautil.Common.toFormString(tmp));
                request_.headers.put("content-type", "application/x-www-form-urlencoded");
                java.util.Map<String, String> signedParam = TeaConverter.merge(String.class,
                    request_.query,
                    com.aliyun.common.Common.query(request)
                );
                request_.query.put("sign", com.antgroup.antchain.openapi.antchain.util.AntchainUtils.getSignature(signedParam, _accessKeySecret));
                _lastRequest = request_;
                TeaResponse response_ = Tea.doAction(request_, runtime_, interceptorChain);

                String raw = com.aliyun.teautil.Common.readAsString(response_.body);
                Object obj = com.aliyun.teautil.Common.parseJSON(raw);
                java.util.Map<String, Object> res = com.aliyun.teautil.Common.assertAsMap(obj);
                java.util.Map<String, Object> resp = com.aliyun.teautil.Common.assertAsMap(res.get("response"));
                if (com.antgroup.antchain.openapi.antchain.util.AntchainUtils.hasError(raw, _accessKeySecret)) {
                    throw new TeaException(TeaConverter.buildMap(
                        new TeaPair("message", resp.get("result_msg")),
                        new TeaPair("data", resp),
                        new TeaPair("code", resp.get("result_code"))
                    ));
                }

                return resp;
            } catch (Exception e) {
                if (Tea.isRetryable(e)) {
                    _lastException = e;
                    continue;
                }
                throw e;
            }
        }
        throw new TeaUnretryableException(_lastRequest, _lastException);
    }

    public void addRuntimeOptionsInterceptor(RuntimeOptionsInterceptor interceptor) {
        interceptorChain.addRuntimeOptionsInterceptor(interceptor);
    }

    public void addRequestInterceptor(RequestInterceptor interceptor) {
        interceptorChain.addRequestInterceptor(interceptor);
    }

    public void addResponseInterceptor(ResponseInterceptor interceptor) {
        interceptorChain.addResponseInterceptor(interceptor);
    }

    /**
     * <b>description</b> :
     * <p>Description: zoloz-官方库产品-印尼生产环境 新增Tilaka数据源
     * Summary: zoloz-官方库产品-印尼生产环境 新增Tilaka数据源</p>
     */
    public SyncZolozidRaasIdproofingVerifyResponse syncZolozidRaasIdproofingVerify(SyncZolozidRaasIdproofingVerifyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.syncZolozidRaasIdproofingVerifyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: zoloz-官方库产品-印尼生产环境 新增Tilaka数据源
     * Summary: zoloz-官方库产品-印尼生产环境 新增Tilaka数据源</p>
     */
    public SyncZolozidRaasIdproofingVerifyResponse syncZolozidRaasIdproofingVerifyEx(SyncZolozidRaasIdproofingVerifyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozid.raas.idproofing.verify.sync", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SyncZolozidRaasIdproofingVerifyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印度 Aadhaar 官方库核验接口
     * Summary: 印度 Aadhaar 官方库核验接口</p>
     */
    public VerifyZolozidRaasIdentityAadhaarResponse verifyZolozidRaasIdentityAadhaar(VerifyZolozidRaasIdentityAadhaarRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyZolozidRaasIdentityAadhaarEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印度 Aadhaar 官方库核验接口
     * Summary: 印度 Aadhaar 官方库核验接口</p>
     */
    public VerifyZolozidRaasIdentityAadhaarResponse verifyZolozidRaasIdentityAadhaarEx(VerifyZolozidRaasIdentityAadhaarRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozid.raas.identity.aadhaar.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyZolozidRaasIdentityAadhaarResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库v2 webhook回调接口
     * Summary: 印尼官方库v2 webhook回调接口</p>
     */
    public CallbackZolozidRaasIdproofingWebhookResponse callbackZolozidRaasIdproofingWebhook(CallbackZolozidRaasIdproofingWebhookRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.callbackZolozidRaasIdproofingWebhookEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库v2 webhook回调接口
     * Summary: 印尼官方库v2 webhook回调接口</p>
     */
    public CallbackZolozidRaasIdproofingWebhookResponse callbackZolozidRaasIdproofingWebhookEx(CallbackZolozidRaasIdproofingWebhookRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozid.raas.idproofing.webhook.callback", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CallbackZolozidRaasIdproofingWebhookResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库  webhook
     * Summary: 印尼官方库  webhook</p>
     */
    public QueryZolozidRaasIdproofingWebhookResponse queryZolozidRaasIdproofingWebhook(QueryZolozidRaasIdproofingWebhookRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryZolozidRaasIdproofingWebhookEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库  webhook
     * Summary: 印尼官方库  webhook</p>
     */
    public QueryZolozidRaasIdproofingWebhookResponse queryZolozidRaasIdproofingWebhookEx(QueryZolozidRaasIdproofingWebhookRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozid.raas.idproofing.webhook.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryZolozidRaasIdproofingWebhookResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 墨西哥官方库 印尼站点
     * Summary: 墨西哥官方库 印尼站点</p>
     */
    public QueryZolozidRaasMxCurpResponse queryZolozidRaasMxCurp(QueryZolozidRaasMxCurpRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryZolozidRaasMxCurpEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 墨西哥官方库 印尼站点
     * Summary: 墨西哥官方库 印尼站点</p>
     */
    public QueryZolozidRaasMxCurpResponse queryZolozidRaasMxCurpEx(QueryZolozidRaasMxCurpRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozid.raas.mx.curp.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryZolozidRaasMxCurpResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印度 Aadhaar 官方库核验接口
     * Summary: 印度 Aadhaar 官方库核验接口</p>
     */
    public VerifyZolozhkRaasIdentityAadhaarResponse verifyZolozhkRaasIdentityAadhaar(VerifyZolozhkRaasIdentityAadhaarRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyZolozhkRaasIdentityAadhaarEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印度 Aadhaar 官方库核验接口
     * Summary: 印度 Aadhaar 官方库核验接口</p>
     */
    public VerifyZolozhkRaasIdentityAadhaarResponse verifyZolozhkRaasIdentityAadhaarEx(VerifyZolozhkRaasIdentityAadhaarRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozhk.raas.identity.aadhaar.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyZolozhkRaasIdentityAadhaarResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库校验接口
     * Summary: 印尼官方库校验接口</p>
     */
    public QueryZolozhkRaasIdproofingVerifyResponse queryZolozhkRaasIdproofingVerify(QueryZolozhkRaasIdproofingVerifyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryZolozhkRaasIdproofingVerifyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库校验接口
     * Summary: 印尼官方库校验接口</p>
     */
    public QueryZolozhkRaasIdproofingVerifyResponse queryZolozhkRaasIdproofingVerifyEx(QueryZolozhkRaasIdproofingVerifyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozhk.raas.idproofing.verify.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryZolozhkRaasIdproofingVerifyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库接口  HK
     * Summary: 印尼官方库接口  HK</p>
     */
    public VerifyZolozhkRaasIdproofingResponse verifyZolozhkRaasIdproofing(VerifyZolozhkRaasIdproofingRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyZolozhkRaasIdproofingEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库接口  HK
     * Summary: 印尼官方库接口  HK</p>
     */
    public VerifyZolozhkRaasIdproofingResponse verifyZolozhkRaasIdproofingEx(VerifyZolozhkRaasIdproofingRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozhk.raas.idproofing.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyZolozhkRaasIdproofingResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库
     * Summary: 印尼官方库</p>
     */
    public VerifyZolozhkRaasIdproofingVerifyResponse verifyZolozhkRaasIdproofingVerify(VerifyZolozhkRaasIdproofingVerifyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyZolozhkRaasIdproofingVerifyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库
     * Summary: 印尼官方库</p>
     */
    public VerifyZolozhkRaasIdproofingVerifyResponse verifyZolozhkRaasIdproofingVerifyEx(VerifyZolozhkRaasIdproofingVerifyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozhk.raas.idproofing.verify.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyZolozhkRaasIdproofingVerifyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库回调
     * Summary: 印尼官方库回调</p>
     */
    public QueryZolozhkRaasIdproofingWebhookResponse queryZolozhkRaasIdproofingWebhook(QueryZolozhkRaasIdproofingWebhookRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryZolozhkRaasIdproofingWebhookEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库回调
     * Summary: 印尼官方库回调</p>
     */
    public QueryZolozhkRaasIdproofingWebhookResponse queryZolozhkRaasIdproofingWebhookEx(QueryZolozhkRaasIdproofingWebhookRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozhk.raas.idproofing.webhook.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryZolozhkRaasIdproofingWebhookResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 墨西哥官方库 香港站点
     * Summary: 墨西哥官方库 香港站点</p>
     */
    public QueryZolozhkRaasMxCurpResponse queryZolozhkRaasMxCurp(QueryZolozhkRaasMxCurpRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryZolozhkRaasMxCurpEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 墨西哥官方库 香港站点
     * Summary: 墨西哥官方库 香港站点</p>
     */
    public QueryZolozhkRaasMxCurpResponse queryZolozhkRaasMxCurpEx(QueryZolozhkRaasMxCurpRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozhk.raas.mx.curp.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryZolozhkRaasMxCurpResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印度 Aadhaar 官方库核验接口
     * Summary: 印度 Aadhaar 官方库核验接口</p>
     */
    public VerifyZolozsgRaasIdentityAadhaarResponse verifyZolozsgRaasIdentityAadhaar(VerifyZolozsgRaasIdentityAadhaarRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyZolozsgRaasIdentityAadhaarEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印度 Aadhaar 官方库核验接口
     * Summary: 印度 Aadhaar 官方库核验接口</p>
     */
    public VerifyZolozsgRaasIdentityAadhaarResponse verifyZolozsgRaasIdentityAadhaarEx(VerifyZolozsgRaasIdentityAadhaarRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozsg.raas.identity.aadhaar.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyZolozsgRaasIdentityAadhaarResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库接口
     * Summary: 印尼官方库接口</p>
     */
    public QueryZolozsgRaasIdproofingVerifyResponse queryZolozsgRaasIdproofingVerify(QueryZolozsgRaasIdproofingVerifyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryZolozsgRaasIdproofingVerifyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库接口
     * Summary: 印尼官方库接口</p>
     */
    public QueryZolozsgRaasIdproofingVerifyResponse queryZolozsgRaasIdproofingVerifyEx(QueryZolozsgRaasIdproofingVerifyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozsg.raas.idproofing.verify.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryZolozsgRaasIdproofingVerifyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库
     * Summary: 印尼官方库</p>
     */
    public VerifyZolozsgRaasIdproofingVerifyResponse verifyZolozsgRaasIdproofingVerify(VerifyZolozsgRaasIdproofingVerifyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyZolozsgRaasIdproofingVerifyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库
     * Summary: 印尼官方库</p>
     */
    public VerifyZolozsgRaasIdproofingVerifyResponse verifyZolozsgRaasIdproofingVerifyEx(VerifyZolozsgRaasIdproofingVerifyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozsg.raas.idproofing.verify.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyZolozsgRaasIdproofingVerifyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库回调
     * Summary: 印尼官方库回调</p>
     */
    public QueryZolozsgRaasIdproofingWebhookResponse queryZolozsgRaasIdproofingWebhook(QueryZolozsgRaasIdproofingWebhookRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryZolozsgRaasIdproofingWebhookEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库回调
     * Summary: 印尼官方库回调</p>
     */
    public QueryZolozsgRaasIdproofingWebhookResponse queryZolozsgRaasIdproofingWebhookEx(QueryZolozsgRaasIdproofingWebhookRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozsg.raas.idproofing.webhook.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryZolozsgRaasIdproofingWebhookResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 墨西哥官方库产品
     * Summary: 墨西哥官方库产品</p>
     */
    public QueryZolozsgRaasCurpVerifyResponse queryZolozsgRaasCurpVerify(QueryZolozsgRaasCurpVerifyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryZolozsgRaasCurpVerifyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 墨西哥官方库产品
     * Summary: 墨西哥官方库产品</p>
     */
    public QueryZolozsgRaasCurpVerifyResponse queryZolozsgRaasCurpVerifyEx(QueryZolozsgRaasCurpVerifyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozsg.raas.curp.verify.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryZolozsgRaasCurpVerifyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 墨西哥官方库身份验证二要素接口
     * Summary: 墨西哥官方库身份验证二要素接口</p>
     */
    public QueryZolozsgRaasMxCurpResponse queryZolozsgRaasMxCurp(QueryZolozsgRaasMxCurpRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryZolozsgRaasMxCurpEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 墨西哥官方库身份验证二要素接口
     * Summary: 墨西哥官方库身份验证二要素接口</p>
     */
    public QueryZolozsgRaasMxCurpResponse queryZolozsgRaasMxCurpEx(QueryZolozsgRaasMxCurpRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozsg.raas.mx.curp.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryZolozsgRaasMxCurpResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印度 Aadhaar 官方库核验接口
     * Summary: 印度 Aadhaar 官方库核验接口</p>
     */
    public VerifyZolozmyRaasIdentityAadhaarResponse verifyZolozmyRaasIdentityAadhaar(VerifyZolozmyRaasIdentityAadhaarRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyZolozmyRaasIdentityAadhaarEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印度 Aadhaar 官方库核验接口
     * Summary: 印度 Aadhaar 官方库核验接口</p>
     */
    public VerifyZolozmyRaasIdentityAadhaarResponse verifyZolozmyRaasIdentityAadhaarEx(VerifyZolozmyRaasIdentityAadhaarRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozmy.raas.identity.aadhaar.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyZolozmyRaasIdentityAadhaarResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库接口
     * Summary: 印尼官方库接口</p>
     */
    public QueryZolozmyRaasIdproofingVerifyResponse queryZolozmyRaasIdproofingVerify(QueryZolozmyRaasIdproofingVerifyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryZolozmyRaasIdproofingVerifyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库接口
     * Summary: 印尼官方库接口</p>
     */
    public QueryZolozmyRaasIdproofingVerifyResponse queryZolozmyRaasIdproofingVerifyEx(QueryZolozmyRaasIdproofingVerifyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozmy.raas.idproofing.verify.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryZolozmyRaasIdproofingVerifyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库
     * Summary: 印尼官方库</p>
     */
    public VerifyZolozmyRaasIdproofingVerifyResponse verifyZolozmyRaasIdproofingVerify(VerifyZolozmyRaasIdproofingVerifyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyZolozmyRaasIdproofingVerifyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库
     * Summary: 印尼官方库</p>
     */
    public VerifyZolozmyRaasIdproofingVerifyResponse verifyZolozmyRaasIdproofingVerifyEx(VerifyZolozmyRaasIdproofingVerifyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozmy.raas.idproofing.verify.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyZolozmyRaasIdproofingVerifyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库回调
     * Summary: 印尼官方库回调</p>
     */
    public QueryZolozmyRaasIdproofingWebhookResponse queryZolozmyRaasIdproofingWebhook(QueryZolozmyRaasIdproofingWebhookRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryZolozmyRaasIdproofingWebhookEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 印尼官方库回调
     * Summary: 印尼官方库回调</p>
     */
    public QueryZolozmyRaasIdproofingWebhookResponse queryZolozmyRaasIdproofingWebhookEx(QueryZolozmyRaasIdproofingWebhookRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozmy.raas.idproofing.webhook.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryZolozmyRaasIdproofingWebhookResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 墨西哥官方库 马来站点
     * Summary: 墨西哥官方库 马来站点</p>
     */
    public QueryZolozmyRaasMxCurpResponse queryZolozmyRaasMxCurp(QueryZolozmyRaasMxCurpRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryZolozmyRaasMxCurpEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 墨西哥官方库 马来站点
     * Summary: 墨西哥官方库 马来站点</p>
     */
    public QueryZolozmyRaasMxCurpResponse queryZolozmyRaasMxCurpEx(QueryZolozmyRaasMxCurpRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "zolozmy.raas.mx.curp.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryZolozmyRaasMxCurpResponse());
    }
}
