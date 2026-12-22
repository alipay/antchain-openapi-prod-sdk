// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender;

import com.aliyun.tea.*;
import com.aliyun.tea.interceptor.InterceptorChain;
import com.aliyun.tea.interceptor.RuntimeOptionsInterceptor;
import com.aliyun.tea.interceptor.RequestInterceptor;
import com.aliyun.tea.interceptor.ResponseInterceptor;
import com.antgroup.antchain.openapi.creativerender.models.*;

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
                    new TeaPair("sdk_version", "2.2.16"),
                    new TeaPair("_prod_code", "CREATIVERENDER"),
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
     * <p>Description: 创意素材中心chat生图接口
     * Summary: 创意素材中心chat生图接口</p>
     */
    public ExecAntcloudMarketingagentChatCreativeResponse execAntcloudMarketingagentChatCreative(ExecAntcloudMarketingagentChatCreativeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentChatCreativeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创意素材中心chat生图接口
     * Summary: 创意素材中心chat生图接口</p>
     */
    public ExecAntcloudMarketingagentChatCreativeResponse execAntcloudMarketingagentChatCreativeEx(ExecAntcloudMarketingagentChatCreativeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.chat.creative.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentChatCreativeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创意素材chat接口
     * Summary: 创意素材chat接口</p>
     */
    public ExecAntcloudMarketingagentCreativeChatResponse execAntcloudMarketingagentCreativeChat(ExecAntcloudMarketingagentCreativeChatRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentCreativeChatEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创意素材chat接口
     * Summary: 创意素材chat接口</p>
     */
    public ExecAntcloudMarketingagentCreativeChatResponse execAntcloudMarketingagentCreativeChatEx(ExecAntcloudMarketingagentCreativeChatRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.chat.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentCreativeChatResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: chat结果查询接口
     * Summary: chat结果查询接口</p>
     */
    public QueryAntcloudMarketingagentCreativeResultResponse queryAntcloudMarketingagentCreativeResult(QueryAntcloudMarketingagentCreativeResultRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentCreativeResultEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: chat结果查询接口
     * Summary: chat结果查询接口</p>
     */
    public QueryAntcloudMarketingagentCreativeResultResponse queryAntcloudMarketingagentCreativeResultEx(QueryAntcloudMarketingagentCreativeResultRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.result.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentCreativeResultResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: credit查询
     * Summary: credit查询</p>
     */
    public QueryAntcloudMarketingagentTaskCreditResponse queryAntcloudMarketingagentTaskCredit(QueryAntcloudMarketingagentTaskCreditRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentTaskCreditEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: credit查询
     * Summary: credit查询</p>
     */
    public QueryAntcloudMarketingagentTaskCreditResponse queryAntcloudMarketingagentTaskCreditEx(QueryAntcloudMarketingagentTaskCreditRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.task.credit.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentTaskCreditResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 素材查询接口
     * Summary: 素材查询接口</p>
     */
    public QueryAntcloudMarketingagentCreativeMaterialResponse queryAntcloudMarketingagentCreativeMaterial(QueryAntcloudMarketingagentCreativeMaterialRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentCreativeMaterialEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 素材查询接口
     * Summary: 素材查询接口</p>
     */
    public QueryAntcloudMarketingagentCreativeMaterialResponse queryAntcloudMarketingagentCreativeMaterialEx(QueryAntcloudMarketingagentCreativeMaterialRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.material.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentCreativeMaterialResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: AI视频生成接口
     * Summary: AI视频生成接口</p>
     */
    public ExecAntcloudMarketingagentCreativeVideoResponse execAntcloudMarketingagentCreativeVideo(ExecAntcloudMarketingagentCreativeVideoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentCreativeVideoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: AI视频生成接口
     * Summary: AI视频生成接口</p>
     */
    public ExecAntcloudMarketingagentCreativeVideoResponse execAntcloudMarketingagentCreativeVideoEx(ExecAntcloudMarketingagentCreativeVideoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.video.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentCreativeVideoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 视频任务查询接口
     * Summary: 视频任务查询接口</p>
     */
    public QueryAntcloudMarketingagentCreativeVideoResponse queryAntcloudMarketingagentCreativeVideo(QueryAntcloudMarketingagentCreativeVideoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentCreativeVideoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 视频任务查询接口
     * Summary: 视频任务查询接口</p>
     */
    public QueryAntcloudMarketingagentCreativeVideoResponse queryAntcloudMarketingagentCreativeVideoEx(QueryAntcloudMarketingagentCreativeVideoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.video.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentCreativeVideoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
     * Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。</p>
     */
    public ExecAntcloudMarketingagentCreativeImageeditResponse execAntcloudMarketingagentCreativeImageedit(ExecAntcloudMarketingagentCreativeImageeditRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentCreativeImageeditEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
     * Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。</p>
     */
    public ExecAntcloudMarketingagentCreativeImageeditResponse execAntcloudMarketingagentCreativeImageeditEx(ExecAntcloudMarketingagentCreativeImageeditRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.imageedit.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentCreativeImageeditResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
     * Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。</p>
     */
    public QueryAntcloudMarketingagentCreativeImageeditResponse queryAntcloudMarketingagentCreativeImageedit(QueryAntcloudMarketingagentCreativeImageeditRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentCreativeImageeditEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
     * Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。</p>
     */
    public QueryAntcloudMarketingagentCreativeImageeditResponse queryAntcloudMarketingagentCreativeImageeditEx(QueryAntcloudMarketingagentCreativeImageeditRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.imageedit.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentCreativeImageeditResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
     * Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。</p>
     */
    public ExecAntcloudMarketingagentFileUploadResponse execAntcloudMarketingagentFileUpload(ExecAntcloudMarketingagentFileUploadRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentFileUploadEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
     * Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。</p>
     */
    public ExecAntcloudMarketingagentFileUploadResponse execAntcloudMarketingagentFileUploadEx(ExecAntcloudMarketingagentFileUploadRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antcloud.marketingagent.file.upload.exec"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                ExecAntcloudMarketingagentFileUploadResponse execAntcloudMarketingagentFileUploadResponse = ExecAntcloudMarketingagentFileUploadResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return execAntcloudMarketingagentFileUploadResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.file.upload.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentFileUploadResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
     * Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。</p>
     */
    public ExecAntcloudMarketingagentCreativeScriptResponse execAntcloudMarketingagentCreativeScript(ExecAntcloudMarketingagentCreativeScriptRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentCreativeScriptEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
     * Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。</p>
     */
    public ExecAntcloudMarketingagentCreativeScriptResponse execAntcloudMarketingagentCreativeScriptEx(ExecAntcloudMarketingagentCreativeScriptRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.script.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentCreativeScriptResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
     * Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。</p>
     */
    public QueryAntcloudMarketingagentCreativeScriptResponse queryAntcloudMarketingagentCreativeScript(QueryAntcloudMarketingagentCreativeScriptRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentCreativeScriptEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
     * Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。</p>
     */
    public QueryAntcloudMarketingagentCreativeScriptResponse queryAntcloudMarketingagentCreativeScriptEx(QueryAntcloudMarketingagentCreativeScriptRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.script.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentCreativeScriptResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
     * Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。</p>
     */
    public ExecAntcloudMarketingagentCreativeScriptexpandResponse execAntcloudMarketingagentCreativeScriptexpand(ExecAntcloudMarketingagentCreativeScriptexpandRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentCreativeScriptexpandEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
     * Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。</p>
     */
    public ExecAntcloudMarketingagentCreativeScriptexpandResponse execAntcloudMarketingagentCreativeScriptexpandEx(ExecAntcloudMarketingagentCreativeScriptexpandRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.scriptexpand.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentCreativeScriptexpandResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
     * Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。</p>
     */
    public QueryAntcloudMarketingagentCreativeScriptexpandResponse queryAntcloudMarketingagentCreativeScriptexpand(QueryAntcloudMarketingagentCreativeScriptexpandRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentCreativeScriptexpandEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
     * Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。</p>
     */
    public QueryAntcloudMarketingagentCreativeScriptexpandResponse queryAntcloudMarketingagentCreativeScriptexpandEx(QueryAntcloudMarketingagentCreativeScriptexpandRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.scriptexpand.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentCreativeScriptexpandResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
     * Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。</p>
     */
    public QueryAntcloudMarketingagentCreativeTemplateResponse queryAntcloudMarketingagentCreativeTemplate(QueryAntcloudMarketingagentCreativeTemplateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentCreativeTemplateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
     * Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。</p>
     */
    public QueryAntcloudMarketingagentCreativeTemplateResponse queryAntcloudMarketingagentCreativeTemplateEx(QueryAntcloudMarketingagentCreativeTemplateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.template.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentCreativeTemplateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 传入视频和修改图片以及要求返回拆解任务id
     * Summary: 传入视频和修改图片以及要求返回拆解任务id</p>
     */
    public ExecAntcloudMarketingagentCreativeStoryboardResponse execAntcloudMarketingagentCreativeStoryboard(ExecAntcloudMarketingagentCreativeStoryboardRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentCreativeStoryboardEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 传入视频和修改图片以及要求返回拆解任务id
     * Summary: 传入视频和修改图片以及要求返回拆解任务id</p>
     */
    public ExecAntcloudMarketingagentCreativeStoryboardResponse execAntcloudMarketingagentCreativeStoryboardEx(ExecAntcloudMarketingagentCreativeStoryboardRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antcloud.marketingagent.creative.storyboard.exec"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                ExecAntcloudMarketingagentCreativeStoryboardResponse execAntcloudMarketingagentCreativeStoryboardResponse = ExecAntcloudMarketingagentCreativeStoryboardResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return execAntcloudMarketingagentCreativeStoryboardResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.storyboard.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentCreativeStoryboardResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询拆解任务结果
     * Summary: 查询拆解任务结果</p>
     */
    public QueryAntcloudMarketingagentCreativeStoryboardResponse queryAntcloudMarketingagentCreativeStoryboard(QueryAntcloudMarketingagentCreativeStoryboardRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentCreativeStoryboardEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询拆解任务结果
     * Summary: 查询拆解任务结果</p>
     */
    public QueryAntcloudMarketingagentCreativeStoryboardResponse queryAntcloudMarketingagentCreativeStoryboardEx(QueryAntcloudMarketingagentCreativeStoryboardRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antcloud.marketingagent.creative.storyboard.query"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                QueryAntcloudMarketingagentCreativeStoryboardResponse queryAntcloudMarketingagentCreativeStoryboardResponse = QueryAntcloudMarketingagentCreativeStoryboardResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return queryAntcloudMarketingagentCreativeStoryboardResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.storyboard.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentCreativeStoryboardResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据拆解结果和新分镜生成视频
     * Summary: 根据拆解结果和新分镜生成视频</p>
     */
    public ExecAntcloudMarketingagentCreativeRemakeResponse execAntcloudMarketingagentCreativeRemake(ExecAntcloudMarketingagentCreativeRemakeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentCreativeRemakeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据拆解结果和新分镜生成视频
     * Summary: 根据拆解结果和新分镜生成视频</p>
     */
    public ExecAntcloudMarketingagentCreativeRemakeResponse execAntcloudMarketingagentCreativeRemakeEx(ExecAntcloudMarketingagentCreativeRemakeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antcloud.marketingagent.creative.remake.exec"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                ExecAntcloudMarketingagentCreativeRemakeResponse execAntcloudMarketingagentCreativeRemakeResponse = ExecAntcloudMarketingagentCreativeRemakeResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return execAntcloudMarketingagentCreativeRemakeResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.remake.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentCreativeRemakeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询复刻视频生成结果
     * Summary: 查询复刻视频生成结果</p>
     */
    public QueryAntcloudMarketingagentCreativeRemakeResponse queryAntcloudMarketingagentCreativeRemake(QueryAntcloudMarketingagentCreativeRemakeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentCreativeRemakeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询复刻视频生成结果
     * Summary: 查询复刻视频生成结果</p>
     */
    public QueryAntcloudMarketingagentCreativeRemakeResponse queryAntcloudMarketingagentCreativeRemakeEx(QueryAntcloudMarketingagentCreativeRemakeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antcloud.marketingagent.creative.remake.query"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                QueryAntcloudMarketingagentCreativeRemakeResponse queryAntcloudMarketingagentCreativeRemakeResponse = QueryAntcloudMarketingagentCreativeRemakeResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return queryAntcloudMarketingagentCreativeRemakeResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.remake.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentCreativeRemakeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 素材上传接口
     * Summary: 素材上传接口</p>
     */
    public PushAntcloudMarketingagentCreativeMaterialResponse pushAntcloudMarketingagentCreativeMaterial(PushAntcloudMarketingagentCreativeMaterialRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushAntcloudMarketingagentCreativeMaterialEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 素材上传接口
     * Summary: 素材上传接口</p>
     */
    public PushAntcloudMarketingagentCreativeMaterialResponse pushAntcloudMarketingagentCreativeMaterialEx(PushAntcloudMarketingagentCreativeMaterialRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antcloud.marketingagent.creative.material.push"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                PushAntcloudMarketingagentCreativeMaterialResponse pushAntcloudMarketingagentCreativeMaterialResponse = PushAntcloudMarketingagentCreativeMaterialResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return pushAntcloudMarketingagentCreativeMaterialResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.material.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushAntcloudMarketingagentCreativeMaterialResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 视频解析
     * Summary: 视频解析</p>
     */
    public ExecAntcloudMarketingagentTemplateAnalysisResponse execAntcloudMarketingagentTemplateAnalysis(ExecAntcloudMarketingagentTemplateAnalysisRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentTemplateAnalysisEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 视频解析
     * Summary: 视频解析</p>
     */
    public ExecAntcloudMarketingagentTemplateAnalysisResponse execAntcloudMarketingagentTemplateAnalysisEx(ExecAntcloudMarketingagentTemplateAnalysisRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antcloud.marketingagent.template.analysis.exec"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                ExecAntcloudMarketingagentTemplateAnalysisResponse execAntcloudMarketingagentTemplateAnalysisResponse = ExecAntcloudMarketingagentTemplateAnalysisResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return execAntcloudMarketingagentTemplateAnalysisResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.template.analysis.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentTemplateAnalysisResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 视频拆解查询
     * Summary: 视频拆解查询</p>
     */
    public QueryAntcloudMarketingagentTemplateAnalysisResponse queryAntcloudMarketingagentTemplateAnalysis(QueryAntcloudMarketingagentTemplateAnalysisRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentTemplateAnalysisEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 视频拆解查询
     * Summary: 视频拆解查询</p>
     */
    public QueryAntcloudMarketingagentTemplateAnalysisResponse queryAntcloudMarketingagentTemplateAnalysisEx(QueryAntcloudMarketingagentTemplateAnalysisRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antcloud.marketingagent.template.analysis.query"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                QueryAntcloudMarketingagentTemplateAnalysisResponse queryAntcloudMarketingagentTemplateAnalysisResponse = QueryAntcloudMarketingagentTemplateAnalysisResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return queryAntcloudMarketingagentTemplateAnalysisResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.template.analysis.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentTemplateAnalysisResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 传入视频和修改图片以及要求返回拆解任务id
     * Summary: 传入视频和修改图片以及要求返回拆解任务id</p>
     */
    public ExecAntcloudMarketingagentVideoStoryboardResponse execAntcloudMarketingagentVideoStoryboard(ExecAntcloudMarketingagentVideoStoryboardRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentVideoStoryboardEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 传入视频和修改图片以及要求返回拆解任务id
     * Summary: 传入视频和修改图片以及要求返回拆解任务id</p>
     */
    public ExecAntcloudMarketingagentVideoStoryboardResponse execAntcloudMarketingagentVideoStoryboardEx(ExecAntcloudMarketingagentVideoStoryboardRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.video.storyboard.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentVideoStoryboardResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询拆解任务结果
     * Summary: 查询拆解任务结果</p>
     */
    public QueryAntcloudMarketingagentVideoStoryboardResponse queryAntcloudMarketingagentVideoStoryboard(QueryAntcloudMarketingagentVideoStoryboardRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentVideoStoryboardEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询拆解任务结果
     * Summary: 查询拆解任务结果</p>
     */
    public QueryAntcloudMarketingagentVideoStoryboardResponse queryAntcloudMarketingagentVideoStoryboardEx(QueryAntcloudMarketingagentVideoStoryboardRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.video.storyboard.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentVideoStoryboardResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询复刻视频生成结果
     * Summary: 查询复刻视频生成结果</p>
     */
    public QueryAntcloudMarketingagentVideoRemakeResponse queryAntcloudMarketingagentVideoRemake(QueryAntcloudMarketingagentVideoRemakeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentVideoRemakeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询复刻视频生成结果
     * Summary: 查询复刻视频生成结果</p>
     */
    public QueryAntcloudMarketingagentVideoRemakeResponse queryAntcloudMarketingagentVideoRemakeEx(QueryAntcloudMarketingagentVideoRemakeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.video.remake.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentVideoRemakeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据拆解结果和新分镜生成视频
     * Summary: 根据拆解结果和新分镜生成视频</p>
     */
    public ExecAntcloudMarketingagentVideoRemakeResponse execAntcloudMarketingagentVideoRemake(ExecAntcloudMarketingagentVideoRemakeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentVideoRemakeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据拆解结果和新分镜生成视频
     * Summary: 根据拆解结果和新分镜生成视频</p>
     */
    public ExecAntcloudMarketingagentVideoRemakeResponse execAntcloudMarketingagentVideoRemakeEx(ExecAntcloudMarketingagentVideoRemakeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.video.remake.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentVideoRemakeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: AI视频解析
     * Summary: AI视频解析</p>
     */
    public ExecAntcloudMarketingagentVideotemplateAnalysisResponse execAntcloudMarketingagentVideotemplateAnalysis(ExecAntcloudMarketingagentVideotemplateAnalysisRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentVideotemplateAnalysisEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: AI视频解析
     * Summary: AI视频解析</p>
     */
    public ExecAntcloudMarketingagentVideotemplateAnalysisResponse execAntcloudMarketingagentVideotemplateAnalysisEx(ExecAntcloudMarketingagentVideotemplateAnalysisRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.videotemplate.analysis.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentVideotemplateAnalysisResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 视频拆解查询结果
     * Summary: 视频拆解查询结果</p>
     */
    public QueryAntcloudMarketingagentVideotemplateAnalysisResponse queryAntcloudMarketingagentVideotemplateAnalysis(QueryAntcloudMarketingagentVideotemplateAnalysisRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentVideotemplateAnalysisEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 视频拆解查询结果
     * Summary: 视频拆解查询结果</p>
     */
    public QueryAntcloudMarketingagentVideotemplateAnalysisResponse queryAntcloudMarketingagentVideotemplateAnalysisEx(QueryAntcloudMarketingagentVideotemplateAnalysisRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.videotemplate.analysis.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentVideotemplateAnalysisResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
     * Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。</p>
     */
    public PushAntcloudMarketingagentCreativeMaterialtemplateResponse pushAntcloudMarketingagentCreativeMaterialtemplate(PushAntcloudMarketingagentCreativeMaterialtemplateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushAntcloudMarketingagentCreativeMaterialtemplateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
     * Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。</p>
     */
    public PushAntcloudMarketingagentCreativeMaterialtemplateResponse pushAntcloudMarketingagentCreativeMaterialtemplateEx(PushAntcloudMarketingagentCreativeMaterialtemplateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antcloud.marketingagent.creative.materialtemplate.push"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                PushAntcloudMarketingagentCreativeMaterialtemplateResponse pushAntcloudMarketingagentCreativeMaterialtemplateResponse = PushAntcloudMarketingagentCreativeMaterialtemplateResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return pushAntcloudMarketingagentCreativeMaterialtemplateResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.materialtemplate.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushAntcloudMarketingagentCreativeMaterialtemplateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
     * Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。</p>
     */
    public QueryAntcloudMarketingagentCreativeMaterialtemplateResponse queryAntcloudMarketingagentCreativeMaterialtemplate(QueryAntcloudMarketingagentCreativeMaterialtemplateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentCreativeMaterialtemplateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
     * Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。</p>
     */
    public QueryAntcloudMarketingagentCreativeMaterialtemplateResponse queryAntcloudMarketingagentCreativeMaterialtemplateEx(QueryAntcloudMarketingagentCreativeMaterialtemplateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.materialtemplate.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentCreativeMaterialtemplateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
     * Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。</p>
     */
    public ExecAntcloudMarketingagentMixScriptResponse execAntcloudMarketingagentMixScript(ExecAntcloudMarketingagentMixScriptRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentMixScriptEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
     * Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。</p>
     */
    public ExecAntcloudMarketingagentMixScriptResponse execAntcloudMarketingagentMixScriptEx(ExecAntcloudMarketingagentMixScriptRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.mix.script.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentMixScriptResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
     * Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。</p>
     */
    public QueryAntcloudMarketingagentMixScriptResponse queryAntcloudMarketingagentMixScript(QueryAntcloudMarketingagentMixScriptRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentMixScriptEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
     * Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。</p>
     */
    public QueryAntcloudMarketingagentMixScriptResponse queryAntcloudMarketingagentMixScriptEx(QueryAntcloudMarketingagentMixScriptRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.mix.script.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentMixScriptResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
     * Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。</p>
     */
    public ExecAntcloudMarketingagentMixRegenerateResponse execAntcloudMarketingagentMixRegenerate(ExecAntcloudMarketingagentMixRegenerateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentMixRegenerateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
     * Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。</p>
     */
    public ExecAntcloudMarketingagentMixRegenerateResponse execAntcloudMarketingagentMixRegenerateEx(ExecAntcloudMarketingagentMixRegenerateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.mix.regenerate.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentMixRegenerateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
     * Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。</p>
     */
    public ExecAntcloudMarketingagentMixRenderResponse execAntcloudMarketingagentMixRender(ExecAntcloudMarketingagentMixRenderRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAntcloudMarketingagentMixRenderEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
     * Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。</p>
     */
    public ExecAntcloudMarketingagentMixRenderResponse execAntcloudMarketingagentMixRenderEx(ExecAntcloudMarketingagentMixRenderRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.mix.render.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAntcloudMarketingagentMixRenderResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
     * Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。</p>
     */
    public QueryAntcloudMarketingagentMixRenderResponse queryAntcloudMarketingagentMixRender(QueryAntcloudMarketingagentMixRenderRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAntcloudMarketingagentMixRenderEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
     * Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。</p>
     */
    public QueryAntcloudMarketingagentMixRenderResponse queryAntcloudMarketingagentMixRenderEx(QueryAntcloudMarketingagentMixRenderRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.mix.render.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAntcloudMarketingagentMixRenderResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: OSS Multipart 分片上传：初始化上传会话
     * Summary: OSS Multipart 分片上传：初始化上传会话</p>
     */
    public InitAntcloudMarketingagentCreativeChunkResponse initAntcloudMarketingagentCreativeChunk(InitAntcloudMarketingagentCreativeChunkRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.initAntcloudMarketingagentCreativeChunkEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: OSS Multipart 分片上传：初始化上传会话
     * Summary: OSS Multipart 分片上传：初始化上传会话</p>
     */
    public InitAntcloudMarketingagentCreativeChunkResponse initAntcloudMarketingagentCreativeChunkEx(InitAntcloudMarketingagentCreativeChunkRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.chunk.init", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new InitAntcloudMarketingagentCreativeChunkResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: OSS Multipart 分片上传：提交单个分片
     * Summary: OSS Multipart 分片上传：提交单个分片</p>
     */
    public PushAntcloudMarketingagentCreativeChunkResponse pushAntcloudMarketingagentCreativeChunk(PushAntcloudMarketingagentCreativeChunkRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushAntcloudMarketingagentCreativeChunkEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: OSS Multipart 分片上传：提交单个分片
     * Summary: OSS Multipart 分片上传：提交单个分片</p>
     */
    public PushAntcloudMarketingagentCreativeChunkResponse pushAntcloudMarketingagentCreativeChunkEx(PushAntcloudMarketingagentCreativeChunkRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antcloud.marketingagent.creative.chunk.push"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                PushAntcloudMarketingagentCreativeChunkResponse pushAntcloudMarketingagentCreativeChunkResponse = PushAntcloudMarketingagentCreativeChunkResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return pushAntcloudMarketingagentCreativeChunkResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.chunk.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushAntcloudMarketingagentCreativeChunkResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: OSS Multipart 分片上传：合并并确认完成
     * Summary: OSS Multipart 分片上传：合并并确认完成</p>
     */
    public SaveAntcloudMarketingagentCreativeChunkResponse saveAntcloudMarketingagentCreativeChunk(SaveAntcloudMarketingagentCreativeChunkRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.saveAntcloudMarketingagentCreativeChunkEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: OSS Multipart 分片上传：合并并确认完成
     * Summary: OSS Multipart 分片上传：合并并确认完成</p>
     */
    public SaveAntcloudMarketingagentCreativeChunkResponse saveAntcloudMarketingagentCreativeChunkEx(SaveAntcloudMarketingagentCreativeChunkRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.marketingagent.creative.chunk.save", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SaveAntcloudMarketingagentCreativeChunkResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建HTTP PUT提交的文件上传
     * Summary: 文件上传创建</p>
     */
    public CreateAntcloudGatewayxFileUploadResponse createAntcloudGatewayxFileUpload(CreateAntcloudGatewayxFileUploadRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createAntcloudGatewayxFileUploadEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建HTTP PUT提交的文件上传
     * Summary: 文件上传创建</p>
     */
    public CreateAntcloudGatewayxFileUploadResponse createAntcloudGatewayxFileUploadEx(CreateAntcloudGatewayxFileUploadRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.gatewayx.file.upload.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateAntcloudGatewayxFileUploadResponse());
    }
}
