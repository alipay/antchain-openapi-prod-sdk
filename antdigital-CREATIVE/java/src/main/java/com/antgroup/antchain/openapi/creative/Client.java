// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creative;

import com.aliyun.tea.*;
import com.aliyun.tea.interceptor.InterceptorChain;
import com.aliyun.tea.interceptor.RuntimeOptionsInterceptor;
import com.aliyun.tea.interceptor.RequestInterceptor;
import com.aliyun.tea.interceptor.ResponseInterceptor;
import com.antgroup.antchain.openapi.creative.models.*;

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
                    new TeaPair("sdk_version", "1.2.10"),
                    new TeaPair("_prod_code", "CREATIVE"),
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
     * <p>Description: 内容创作平台-视频生成-推送
     * Summary: 内容创作平台-视频生成-推送</p>
     */
    public PushVideogenerationResponse pushVideogeneration(PushVideogenerationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushVideogenerationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 内容创作平台-视频生成-推送
     * Summary: 内容创作平台-视频生成-推送</p>
     */
    public PushVideogenerationResponse pushVideogenerationEx(PushVideogenerationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.videogeneration.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushVideogenerationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 视频创作接口查询
     * Summary: 视频创作接口查询</p>
     */
    public QueryVideogenerationResponse queryVideogeneration(QueryVideogenerationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryVideogenerationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 视频创作接口查询
     * Summary: 视频创作接口查询</p>
     */
    public QueryVideogenerationResponse queryVideogenerationEx(QueryVideogenerationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.videogeneration.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryVideogenerationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 资产上传接口
     * Summary: 资产上传接口</p>
     */
    public UploadAssetResponse uploadAsset(UploadAssetRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadAssetEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 资产上传接口
     * Summary: 资产上传接口</p>
     */
    public UploadAssetResponse uploadAssetEx(UploadAssetRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.asset.upload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadAssetResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 资产查询接口
     * Summary: 资产查询接口</p>
     */
    public QueryAssetResponse queryAsset(QueryAssetRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAssetEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 资产查询接口
     * Summary: 资产查询接口</p>
     */
    public QueryAssetResponse queryAssetEx(QueryAssetRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.asset.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAssetResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传资产
     * Summary: 上传资产</p>
     */
    public UploadMaasAssetResponse uploadMaasAsset(UploadMaasAssetRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadMaasAssetEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传资产
     * Summary: 上传资产</p>
     */
    public UploadMaasAssetResponse uploadMaasAssetEx(UploadMaasAssetRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.maas.asset.upload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadMaasAssetResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询资产
     * Summary: 查询资产</p>
     */
    public QueryMaasAssetResponse queryMaasAsset(QueryMaasAssetRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryMaasAssetEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询资产
     * Summary: 查询资产</p>
     */
    public QueryMaasAssetResponse queryMaasAssetEx(QueryMaasAssetRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.maas.asset.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryMaasAssetResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建视频任务
     * Summary: 创建视频任务</p>
     */
    public PushMaasVideoResponse pushMaasVideo(PushMaasVideoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushMaasVideoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建视频任务
     * Summary: 创建视频任务</p>
     */
    public PushMaasVideoResponse pushMaasVideoEx(PushMaasVideoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.maas.video.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushMaasVideoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询视频任务
     * Summary: 查询视频任务</p>
     */
    public QueryMaasVideoResponse queryMaasVideo(QueryMaasVideoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryMaasVideoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询视频任务
     * Summary: 查询视频任务</p>
     */
    public QueryMaasVideoResponse queryMaasVideoEx(QueryMaasVideoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.maas.video.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryMaasVideoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 生成图片
     * Summary: 生成图片</p>
     */
    public PushMaasImageResponse pushMaasImage(PushMaasImageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushMaasImageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 生成图片
     * Summary: 生成图片</p>
     */
    public PushMaasImageResponse pushMaasImageEx(PushMaasImageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.maas.image.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushMaasImageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询图片任务
     * Summary: 查询图片任务</p>
     */
    public QueryMaasImageResponse queryMaasImage(QueryMaasImageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryMaasImageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询图片任务
     * Summary: 查询图片任务</p>
     */
    public QueryMaasImageResponse queryMaasImageEx(QueryMaasImageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.maas.image.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryMaasImageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建音频任务
     * Summary: 创建音频任务</p>
     */
    public PushMaasAudioResponse pushMaasAudio(PushMaasAudioRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushMaasAudioEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建音频任务
     * Summary: 创建音频任务</p>
     */
    public PushMaasAudioResponse pushMaasAudioEx(PushMaasAudioRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.maas.audio.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushMaasAudioResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询音频任务
     * Summary: 查询音频任务</p>
     */
    public QueryMaasAudioResponse queryMaasAudio(QueryMaasAudioRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryMaasAudioEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询音频任务
     * Summary: 查询音频任务</p>
     */
    public QueryMaasAudioResponse queryMaasAudioEx(QueryMaasAudioRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.maas.audio.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryMaasAudioResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 文本同步调用
     * Summary: 文本同步调用</p>
     */
    public ExecMaasChatsyncResponse execMaasChatsync(ExecMaasChatsyncRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execMaasChatsyncEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 文本同步调用
     * Summary: 文本同步调用</p>
     */
    public ExecMaasChatsyncResponse execMaasChatsyncEx(ExecMaasChatsyncRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.maas.chatsync.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecMaasChatsyncResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 价格试算
     * Summary: 价格试算</p>
     */
    public ExecMaasPriceResponse execMaasPrice(ExecMaasPriceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execMaasPriceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 价格试算
     * Summary: 价格试算</p>
     */
    public ExecMaasPriceResponse execMaasPriceEx(ExecMaasPriceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.maas.price.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecMaasPriceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 文本流式调用
     * Summary: 文本流式调用</p>
     */
    public ExecMaasChatstreamResponse execMaasChatstream(ExecMaasChatstreamRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execMaasChatstreamEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 文本流式调用
     * Summary: 文本流式调用</p>
     */
    public ExecMaasChatstreamResponse execMaasChatstreamEx(ExecMaasChatstreamRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.maas.chatstream.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecMaasChatstreamResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建素材资产
     * Summary: 创建素材资产</p>
     */
    public PushArkassetResponse pushArkasset(PushArkassetRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushArkassetEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建素材资产
     * Summary: 创建素材资产</p>
     */
    public PushArkassetResponse pushArkassetEx(PushArkassetRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkasset.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushArkassetResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询素材资产信息
     * Summary: 查询素材资产信息</p>
     */
    public QueryArkassetResponse queryArkasset(QueryArkassetRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryArkassetEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询素材资产信息
     * Summary: 查询素材资产信息</p>
     */
    public QueryArkassetResponse queryArkassetEx(QueryArkassetRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkasset.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryArkassetResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询素材资产列表
     * Summary: 查询素材资产列表</p>
     */
    public QueryArkassetListResponse queryArkassetList(QueryArkassetListRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryArkassetListEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询素材资产列表
     * Summary: 查询素材资产列表</p>
     */
    public QueryArkassetListResponse queryArkassetListEx(QueryArkassetListRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkasset.list.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryArkassetListResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新素材资产信息
     * Summary: 更新素材资产信息</p>
     */
    public ResetArkassetResponse resetArkasset(ResetArkassetRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.resetArkassetEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新素材资产信息
     * Summary: 更新素材资产信息</p>
     */
    public ResetArkassetResponse resetArkassetEx(ResetArkassetRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkasset.reset", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ResetArkassetResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 删除素材资产
     * Summary: 删除素材资产</p>
     */
    public DeleteArkassetResponse deleteArkasset(DeleteArkassetRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteArkassetEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 删除素材资产
     * Summary: 删除素材资产</p>
     */
    public DeleteArkassetResponse deleteArkassetEx(DeleteArkassetRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkasset.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteArkassetResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建素材资产组合
     * Summary: 创建素材资产组合</p>
     */
    public PushArkassetgroupResponse pushArkassetgroup(PushArkassetgroupRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushArkassetgroupEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建素材资产组合
     * Summary: 创建素材资产组合</p>
     */
    public PushArkassetgroupResponse pushArkassetgroupEx(PushArkassetgroupRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkassetgroup.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushArkassetgroupResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询素材资产组合信息
     * Summary: 查询素材资产组合信息</p>
     */
    public QueryArkassetgroupResponse queryArkassetgroup(QueryArkassetgroupRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryArkassetgroupEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询素材资产组合信息
     * Summary: 查询素材资产组合信息</p>
     */
    public QueryArkassetgroupResponse queryArkassetgroupEx(QueryArkassetgroupRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkassetgroup.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryArkassetgroupResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询素材资产组合列表
     * Summary: 查询素材资产组合列表</p>
     */
    public QueryArkassetgroupListResponse queryArkassetgroupList(QueryArkassetgroupListRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryArkassetgroupListEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询素材资产组合列表
     * Summary: 查询素材资产组合列表</p>
     */
    public QueryArkassetgroupListResponse queryArkassetgroupListEx(QueryArkassetgroupListRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkassetgroup.list.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryArkassetgroupListResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新素材资产组合信息
     * Summary: 更新素材资产组合信息</p>
     */
    public ResetArkassetgroupResponse resetArkassetgroup(ResetArkassetgroupRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.resetArkassetgroupEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新素材资产组合信息
     * Summary: 更新素材资产组合信息</p>
     */
    public ResetArkassetgroupResponse resetArkassetgroupEx(ResetArkassetgroupRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkassetgroup.reset", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ResetArkassetgroupResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 删除素材资产组
     * Summary: 删除素材资产组</p>
     */
    public DeleteArkassetgroupResponse deleteArkassetgroup(DeleteArkassetgroupRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteArkassetgroupEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 删除素材资产组
     * Summary: 删除素材资产组</p>
     */
    public DeleteArkassetgroupResponse deleteArkassetgroupEx(DeleteArkassetgroupRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkassetgroup.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteArkassetgroupResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建真人人像素材组
     * Summary: 创建真人人像素材组</p>
     */
    public PushArkassetvisualResponse pushArkassetvisual(PushArkassetvisualRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushArkassetvisualEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建真人人像素材组
     * Summary: 创建真人人像素材组</p>
     */
    public PushArkassetvisualResponse pushArkassetvisualEx(PushArkassetvisualRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkassetvisual.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushArkassetvisualResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取真人 Asset Group ID
     * Summary: 获取真人 Asset Group ID</p>
     */
    public QueryArkassetvisualResponse queryArkassetvisual(QueryArkassetvisualRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryArkassetvisualEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取真人 Asset Group ID
     * Summary: 获取真人 Asset Group ID</p>
     */
    public QueryArkassetvisualResponse queryArkassetvisualEx(QueryArkassetvisualRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkassetvisual.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryArkassetvisualResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 新增视频生成任务查询接口
     * Summary: 新增视频生成任务查询接口</p>
     */
    public QueryVideogenerationTaskResponse queryVideogenerationTask(QueryVideogenerationTaskRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryVideogenerationTaskEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 新增视频生成任务查询接口
     * Summary: 新增视频生成任务查询接口</p>
     */
    public QueryVideogenerationTaskResponse queryVideogenerationTaskEx(QueryVideogenerationTaskRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.videogeneration.task.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryVideogenerationTaskResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 视频任务取消接口
     * Summary: 视频任务取消接口</p>
     */
    public DeleteVideogenerationResponse deleteVideogeneration(DeleteVideogenerationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteVideogenerationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 视频任务取消接口
     * Summary: 视频任务取消接口</p>
     */
    public DeleteVideogenerationResponse deleteVideogenerationEx(DeleteVideogenerationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.videogeneration.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteVideogenerationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 直连火山 GetModerationResult — 获取审核结果（拦截原因）
     * Summary: 直连火山 GetModerationResult — 获取审核结果（拦截原因）</p>
     */
    public QueryArkdirectModerationresultResponse queryArkdirectModerationresult(QueryArkdirectModerationresultRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryArkdirectModerationresultEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 直连火山 GetModerationResult — 获取审核结果（拦截原因）
     * Summary: 直连火山 GetModerationResult — 获取审核结果（拦截原因）</p>
     */
    public QueryArkdirectModerationresultResponse queryArkdirectModerationresultEx(QueryArkdirectModerationresultRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antdigital.creative.arkdirect.moderationresult.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryArkdirectModerationresultResponse());
    }
}
