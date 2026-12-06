// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.das;

import com.aliyun.tea.*;
import com.aliyun.tea.interceptor.InterceptorChain;
import com.aliyun.tea.interceptor.RuntimeOptionsInterceptor;
import com.aliyun.tea.interceptor.RequestInterceptor;
import com.aliyun.tea.interceptor.ResponseInterceptor;
import com.antgroup.antchain.openapi.das.models.*;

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
                    new TeaPair("sdk_version", "1.1.136"),
                    new TeaPair("_prod_code", "DAS"),
                    new TeaPair("_prod_channel", "undefined")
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
     * <p>Description: 上传批量查询数据文件
     * Summary: 上传批量查询数据文件</p>
     */
    public UploadApplicationBatchqueryfileResponse uploadApplicationBatchqueryfile(UploadApplicationBatchqueryfileRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadApplicationBatchqueryfileEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传批量查询数据文件
     * Summary: 上传批量查询数据文件</p>
     */
    public UploadApplicationBatchqueryfileResponse uploadApplicationBatchqueryfileEx(UploadApplicationBatchqueryfileRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antchain.das.application.batchqueryfile.upload"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                UploadApplicationBatchqueryfileResponse uploadApplicationBatchqueryfileResponse = UploadApplicationBatchqueryfileResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return uploadApplicationBatchqueryfileResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.batchqueryfile.upload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadApplicationBatchqueryfileResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取查询数据集任务结果
     * Summary: 获取查询数据集任务结果</p>
     */
    public QueryApplicationBatchqueryresultResponse queryApplicationBatchqueryresult(QueryApplicationBatchqueryresultRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryApplicationBatchqueryresultEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取查询数据集任务结果
     * Summary: 获取查询数据集任务结果</p>
     */
    public QueryApplicationBatchqueryresultResponse queryApplicationBatchqueryresultEx(QueryApplicationBatchqueryresultRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.batchqueryresult.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryApplicationBatchqueryresultResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 实时获取数据源数据
     * Summary: 实时查询数据</p>
     */
    public QueryApplicationDataResponse queryApplicationData(QueryApplicationDataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryApplicationDataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 实时获取数据源数据
     * Summary: 实时查询数据</p>
     */
    public QueryApplicationDataResponse queryApplicationDataEx(QueryApplicationDataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.data.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryApplicationDataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 知识产权实时接口
     * Summary: 知识产权实时接口</p>
     */
    public QueryApplicationIpeResponse queryApplicationIpe(QueryApplicationIpeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryApplicationIpeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 知识产权实时接口
     * Summary: 知识产权实时接口</p>
     */
    public QueryApplicationIpeResponse queryApplicationIpeEx(QueryApplicationIpeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.ipe.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryApplicationIpeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询国内商标数据
     * Summary: 查询国内商标数据</p>
     */
    public QueryDomesticTrademarkResponse queryDomesticTrademark(QueryDomesticTrademarkRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDomesticTrademarkEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询国内商标数据
     * Summary: 查询国内商标数据</p>
     */
    public QueryDomesticTrademarkResponse queryDomesticTrademarkEx(QueryDomesticTrademarkRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.domestic.trademark.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDomesticTrademarkResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取国内商标LOGO文件
     * Summary: 获取国内商标LOGO文件</p>
     */
    public GetDomesticTrademarklogoResponse getDomesticTrademarklogo(GetDomesticTrademarklogoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDomesticTrademarklogoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取国内商标LOGO文件
     * Summary: 获取国内商标LOGO文件</p>
     */
    public GetDomesticTrademarklogoResponse getDomesticTrademarklogoEx(GetDomesticTrademarklogoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.domestic.trademarklogo.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDomesticTrademarklogoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询加密的企业工商信息
     * Summary: 查询加密的企业工商信息</p>
     */
    public QueryEncryptEnterpriseinfoResponse queryEncryptEnterpriseinfo(QueryEncryptEnterpriseinfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryEncryptEnterpriseinfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询加密的企业工商信息
     * Summary: 查询加密的企业工商信息</p>
     */
    public QueryEncryptEnterpriseinfoResponse queryEncryptEnterpriseinfoEx(QueryEncryptEnterpriseinfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.encrypt.enterpriseinfo.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryEncryptEnterpriseinfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传授权协议文件
     * Summary: 上传授权协议文件</p>
     */
    public UploadApplicationAuthfileResponse uploadApplicationAuthfile(UploadApplicationAuthfileRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadApplicationAuthfileEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传授权协议文件
     * Summary: 上传授权协议文件</p>
     */
    public UploadApplicationAuthfileResponse uploadApplicationAuthfileEx(UploadApplicationAuthfileRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antchain.das.application.authfile.upload"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                UploadApplicationAuthfileResponse uploadApplicationAuthfileResponse = UploadApplicationAuthfileResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return uploadApplicationAuthfileResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.authfile.upload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadApplicationAuthfileResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 校验用户是否车
     * Summary: 校验用户是否车</p>
     */
    public CheckApplicationHascarResponse checkApplicationHascar(CheckApplicationHascarRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.checkApplicationHascarEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 校验用户是否车
     * Summary: 校验用户是否车</p>
     */
    public CheckApplicationHascarResponse checkApplicationHascarEx(CheckApplicationHascarRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.hascar.check", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CheckApplicationHascarResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询车辆基础信息
     * Summary: 查询车辆基础信息</p>
     */
    public QueryApplicationBasecarinfoResponse queryApplicationBasecarinfo(QueryApplicationBasecarinfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryApplicationBasecarinfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询车辆基础信息
     * Summary: 查询车辆基础信息</p>
     */
    public QueryApplicationBasecarinfoResponse queryApplicationBasecarinfoEx(QueryApplicationBasecarinfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.basecarinfo.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryApplicationBasecarinfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询车辆详细信息
     * Summary: 查询车辆详细信息</p>
     */
    public QueryApplicationDetailcarinfoResponse queryApplicationDetailcarinfo(QueryApplicationDetailcarinfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryApplicationDetailcarinfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询车辆详细信息
     * Summary: 查询车辆详细信息</p>
     */
    public QueryApplicationDetailcarinfoResponse queryApplicationDetailcarinfoEx(QueryApplicationDetailcarinfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.detailcarinfo.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryApplicationDetailcarinfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 授权简历查询服务
     * Summary: 授权简历查询服务</p>
     */
    public SignApplicationResumeResponse signApplicationResume(SignApplicationResumeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.signApplicationResumeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 授权简历查询服务
     * Summary: 授权简历查询服务</p>
     */
    public SignApplicationResumeResponse signApplicationResumeEx(SignApplicationResumeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.resume.sign", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SignApplicationResumeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询简历信息
     * Summary: 查询简历信息</p>
     */
    public QueryApplicationResumeResponse queryApplicationResume(QueryApplicationResumeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryApplicationResumeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询简历信息
     * Summary: 查询简历信息</p>
     */
    public QueryApplicationResumeResponse queryApplicationResumeEx(QueryApplicationResumeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.resume.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryApplicationResumeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 人车核验并查询车辆详细信息
     * Summary: 人车核验并查询车辆详细信息</p>
     */
    public QueryDetailcarinfoPesonandlicResponse queryDetailcarinfoPesonandlic(QueryDetailcarinfoPesonandlicRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDetailcarinfoPesonandlicEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 人车核验并查询车辆详细信息
     * Summary: 人车核验并查询车辆详细信息</p>
     */
    public QueryDetailcarinfoPesonandlicResponse queryDetailcarinfoPesonandlicEx(QueryDetailcarinfoPesonandlicRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.detailcarinfo.pesonandlic.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDetailcarinfoPesonandlicResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 教育标签(姓名身份证)信息查询
     * Summary: 教育标签(姓名身份证)信息查询</p>
     */
    public QueryIdnumberEducationtaginfoResponse queryIdnumberEducationtaginfo(QueryIdnumberEducationtaginfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIdnumberEducationtaginfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 教育标签(姓名身份证)信息查询
     * Summary: 教育标签(姓名身份证)信息查询</p>
     */
    public QueryIdnumberEducationtaginfoResponse queryIdnumberEducationtaginfoEx(QueryIdnumberEducationtaginfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.idnumber.educationtaginfo.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIdnumberEducationtaginfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 教育信息查询（姓名手机号/姓名身份证）
     * Summary: 教育信息查询（姓名手机号/姓名身份证）</p>
     */
    public QueryPhonenumberEducationinfoResponse queryPhonenumberEducationinfo(QueryPhonenumberEducationinfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryPhonenumberEducationinfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 教育信息查询（姓名手机号/姓名身份证）
     * Summary: 教育信息查询（姓名手机号/姓名身份证）</p>
     */
    public QueryPhonenumberEducationinfoResponse queryPhonenumberEducationinfoEx(QueryPhonenumberEducationinfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.phonenumber.educationinfo.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryPhonenumberEducationinfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据应用统一入口
     * Summary: 数据应用统一入口</p>
     */
    public QueryApplicationUnifiedentranceResponse queryApplicationUnifiedentrance(QueryApplicationUnifiedentranceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryApplicationUnifiedentranceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据应用统一入口
     * Summary: 数据应用统一入口</p>
     */
    public QueryApplicationUnifiedentranceResponse queryApplicationUnifiedentranceEx(QueryApplicationUnifiedentranceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.unifiedentrance.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryApplicationUnifiedentranceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据姓名和身份证，返回驾驶证核验信息
     * Summary: 驾驶证核验信息查询</p>
     */
    public QueryApplicationDriverlicensecertResponse queryApplicationDriverlicensecert(QueryApplicationDriverlicensecertRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryApplicationDriverlicensecertEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据姓名和身份证，返回驾驶证核验信息
     * Summary: 驾驶证核验信息查询</p>
     */
    public QueryApplicationDriverlicensecertResponse queryApplicationDriverlicensecertEx(QueryApplicationDriverlicensecertRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.driverlicensecert.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryApplicationDriverlicensecertResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据车牌号所有人等信息，返回行驶证核验结果
     * Summary: 行驶证核验信息查询</p>
     */
    public QueryApplicationVehiclelicensecertResponse queryApplicationVehiclelicensecert(QueryApplicationVehiclelicensecertRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryApplicationVehiclelicensecertEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据车牌号所有人等信息，返回行驶证核验结果
     * Summary: 行驶证核验信息查询</p>
     */
    public QueryApplicationVehiclelicensecertResponse queryApplicationVehiclelicensecertEx(QueryApplicationVehiclelicensecertRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.vehiclelicensecert.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryApplicationVehiclelicensecertResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据姓名身份证信息查询学籍信息
     * Summary: 根据姓名身份证信息查询学籍</p>
     */
    public QueryApplicationEducationstatusResponse queryApplicationEducationstatus(QueryApplicationEducationstatusRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryApplicationEducationstatusEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据姓名身份证信息查询学籍信息
     * Summary: 根据姓名身份证信息查询学籍</p>
     */
    public QueryApplicationEducationstatusResponse queryApplicationEducationstatusEx(QueryApplicationEducationstatusRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.educationstatus.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryApplicationEducationstatusResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据服务授权文件上传
     * Summary: 数据服务授权文件上传</p>
     */
    public UploadServiceAuthfileResponse uploadServiceAuthfile(UploadServiceAuthfileRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadServiceAuthfileEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据服务授权文件上传
     * Summary: 数据服务授权文件上传</p>
     */
    public UploadServiceAuthfileResponse uploadServiceAuthfileEx(UploadServiceAuthfileRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antchain.das.service.authfile.upload"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                UploadServiceAuthfileResponse uploadServiceAuthfileResponse = UploadServiceAuthfileResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return uploadServiceAuthfileResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.service.authfile.upload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadServiceAuthfileResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询国内商标扩展信息
     * Summary: 查询国内商标扩展信息</p>
     */
    public QueryDomestictrademarkExtensioninfoResponse queryDomestictrademarkExtensioninfo(QueryDomestictrademarkExtensioninfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDomestictrademarkExtensioninfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询国内商标扩展信息
     * Summary: 查询国内商标扩展信息</p>
     */
    public QueryDomestictrademarkExtensioninfoResponse queryDomestictrademarkExtensioninfoEx(QueryDomestictrademarkExtensioninfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.domestictrademark.extensioninfo.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDomestictrademarkExtensioninfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 文件类型数据服务统一接口
     * Summary: 文件类型服务统一接口</p>
     */
    public GetApplicationFileentranceResponse getApplicationFileentrance(GetApplicationFileentranceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getApplicationFileentranceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 文件类型数据服务统一接口
     * Summary: 文件类型服务统一接口</p>
     */
    public GetApplicationFileentranceResponse getApplicationFileentranceEx(GetApplicationFileentranceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.fileentrance.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetApplicationFileentranceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 万文
     * Summary: 异步入口--获取流水号</p>
     */
    public InitUnifiedentranceAsyncResponse initUnifiedentranceAsync(InitUnifiedentranceAsyncRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.initUnifiedentranceAsyncEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 万文
     * Summary: 异步入口--获取流水号</p>
     */
    public InitUnifiedentranceAsyncResponse initUnifiedentranceAsyncEx(InitUnifiedentranceAsyncRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.unifiedentrance.async.init", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new InitUnifiedentranceAsyncResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取异步结果
     * Summary: 获取异步结果</p>
     */
    public QueryUnifiedentranceAsyncResponse queryUnifiedentranceAsync(QueryUnifiedentranceAsyncRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryUnifiedentranceAsyncEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取异步结果
     * Summary: 获取异步结果</p>
     */
    public QueryUnifiedentranceAsyncResponse queryUnifiedentranceAsyncEx(QueryUnifiedentranceAsyncRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.unifiedentrance.async.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryUnifiedentranceAsyncResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据应用统一入口，主站调用
     * Summary: 数据应用统一入口，主站调用</p>
     */
    public QueryMainsiteUnifiedentranceResponse queryMainsiteUnifiedentrance(QueryMainsiteUnifiedentranceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryMainsiteUnifiedentranceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据应用统一入口，主站调用
     * Summary: 数据应用统一入口，主站调用</p>
     */
    public QueryMainsiteUnifiedentranceResponse queryMainsiteUnifiedentranceEx(QueryMainsiteUnifiedentranceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.mainsite.unifiedentrance.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryMainsiteUnifiedentranceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 代客签名
     * Summary: 代客签名</p>
     */
    public GetApplicationProxysignResponse getApplicationProxysign(GetApplicationProxysignRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getApplicationProxysignEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 代客签名
     * Summary: 代客签名</p>
     */
    public GetApplicationProxysignResponse getApplicationProxysignEx(GetApplicationProxysignRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.proxysign.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetApplicationProxysignResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据服务内部渠道统一查询入口
     * Summary: 数据服务内部渠道统一查询入口</p>
     */
    public QueryApplicationChannelunifiedentranceResponse queryApplicationChannelunifiedentrance(QueryApplicationChannelunifiedentranceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryApplicationChannelunifiedentranceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据服务内部渠道统一查询入口
     * Summary: 数据服务内部渠道统一查询入口</p>
     */
    public QueryApplicationChannelunifiedentranceResponse queryApplicationChannelunifiedentranceEx(QueryApplicationChannelunifiedentranceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.channelunifiedentrance.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryApplicationChannelunifiedentranceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 渠道调用上传授权协议文件
     * Summary: 渠道调用上传授权协议文件</p>
     */
    public UploadApplicationChannelauthfileResponse uploadApplicationChannelauthfile(UploadApplicationChannelauthfileRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadApplicationChannelauthfileEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 渠道调用上传授权协议文件
     * Summary: 渠道调用上传授权协议文件</p>
     */
    public UploadApplicationChannelauthfileResponse uploadApplicationChannelauthfileEx(UploadApplicationChannelauthfileRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antchain.das.application.channelauthfile.upload"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                UploadApplicationChannelauthfileResponse uploadApplicationChannelauthfileResponse = UploadApplicationChannelauthfileResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return uploadApplicationChannelauthfileResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.channelauthfile.upload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadApplicationChannelauthfileResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 核婚的查询
     * Summary: 核婚的查询</p>
     */
    public QueryApplicationMarriageResponse queryApplicationMarriage(QueryApplicationMarriageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryApplicationMarriageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 核婚的查询
     * Summary: 核婚的查询</p>
     */
    public QueryApplicationMarriageResponse queryApplicationMarriageEx(QueryApplicationMarriageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.application.marriage.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryApplicationMarriageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取授权H5页面链接
     * Summary: 获取授权H5页面链接</p>
     */
    public GetDasLinkResponse getDasLink(GetDasLinkRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDasLinkEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取授权H5页面链接
     * Summary: 获取授权H5页面链接</p>
     */
    public GetDasLinkResponse getDasLinkEx(GetDasLinkRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.link.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDasLinkResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取授权企业VC
     * Summary: 获取授权企业VC</p>
     */
    public GetDasEnterprisevcResponse getDasEnterprisevc(GetDasEnterprisevcRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDasEnterprisevcEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取授权企业VC
     * Summary: 获取授权企业VC</p>
     */
    public GetDasEnterprisevcResponse getDasEnterprisevcEx(GetDasEnterprisevcRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.enterprisevc.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDasEnterprisevcResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取个人VC
     * Summary: 获取个人VC</p>
     */
    public GetDasIndividualvcResponse getDasIndividualvc(GetDasIndividualvcRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDasIndividualvcEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取个人VC
     * Summary: 获取个人VC</p>
     */
    public GetDasIndividualvcResponse getDasIndividualvcEx(GetDasIndividualvcRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.individualvc.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDasIndividualvcResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 发送短信验证码
     * Summary: 发送短信验证码</p>
     */
    public SendDasSmsResponse sendDasSms(SendDasSmsRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.sendDasSmsEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 发送短信验证码
     * Summary: 发送短信验证码</p>
     */
    public SendDasSmsResponse sendDasSmsEx(SendDasSmsRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.sms.send", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SendDasSmsResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过短信验证码授权
     * Summary: 通过短信验证码授权</p>
     */
    public AuthDasSmsResponse authDasSms(AuthDasSmsRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.authDasSmsEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过短信验证码授权
     * Summary: 通过短信验证码授权</p>
     */
    public AuthDasSmsResponse authDasSmsEx(AuthDasSmsRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.sms.auth", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AuthDasSmsResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据VC针对提供的授权企业、被授权企业、授权数据做核验。
     * Summary: 企业信息核验</p>
     */
    public VerifyDasEnterpriseResponse verifyDasEnterprise(VerifyDasEnterpriseRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyDasEnterpriseEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据VC针对提供的授权企业、被授权企业、授权数据做核验。
     * Summary: 企业信息核验</p>
     */
    public VerifyDasEnterpriseResponse verifyDasEnterpriseEx(VerifyDasEnterpriseRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.enterprise.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyDasEnterpriseResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人信息核验
     * Summary: 个人信息核验</p>
     */
    public VerifyDasIndividualResponse verifyDasIndividual(VerifyDasIndividualRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyDasIndividualEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人信息核验
     * Summary: 个人信息核验</p>
     */
    public VerifyDasIndividualResponse verifyDasIndividualEx(VerifyDasIndividualRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.individual.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyDasIndividualResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建数据源
     * Summary: 创建数据源</p>
     */
    public CreateDasDatasourceResponse createDasDatasource(CreateDasDatasourceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDasDatasourceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建数据源
     * Summary: 创建数据源</p>
     */
    public CreateDasDatasourceResponse createDasDatasourceEx(CreateDasDatasourceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.datasource.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDasDatasourceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新数据源
     * Summary: 更新数据源</p>
     */
    public UpdateDasDatasourceResponse updateDasDatasource(UpdateDasDatasourceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateDasDatasourceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新数据源
     * Summary: 更新数据源</p>
     */
    public UpdateDasDatasourceResponse updateDasDatasourceEx(UpdateDasDatasourceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.datasource.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateDasDatasourceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 删除数据源
     * Summary: 删除数据源</p>
     */
    public DeleteDasDatasourceResponse deleteDasDatasource(DeleteDasDatasourceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteDasDatasourceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 删除数据源
     * Summary: 删除数据源</p>
     */
    public DeleteDasDatasourceResponse deleteDasDatasourceEx(DeleteDasDatasourceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.datasource.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteDasDatasourceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询数据源信息
     * Summary: 查询数据源信息</p>
     */
    public QueryDasDatasourceResponse queryDasDatasource(QueryDasDatasourceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDasDatasourceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询数据源信息
     * Summary: 查询数据源信息</p>
     */
    public QueryDasDatasourceResponse queryDasDatasourceEx(QueryDasDatasourceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.datasource.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDasDatasourceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 校验授权结果
     * Summary: 校验授权结果</p>
     */
    public VerifyDasAuthresultResponse verifyDasAuthresult(VerifyDasAuthresultRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyDasAuthresultEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 校验授权结果
     * Summary: 校验授权结果</p>
     */
    public VerifyDasAuthresultResponse verifyDasAuthresultEx(VerifyDasAuthresultRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.authresult.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyDasAuthresultResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据授权三方信息做授权
     * Summary: 根据授权三方信息做授权</p>
     */
    public AuthDasAuthresultResponse authDasAuthresult(AuthDasAuthresultRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.authDasAuthresultEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据授权三方信息做授权
     * Summary: 根据授权三方信息做授权</p>
     */
    public AuthDasAuthresultResponse authDasAuthresultEx(AuthDasAuthresultRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.das.authresult.auth", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AuthDasAuthresultResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 数字hr被调接口
     * Summary: 数字hr被调接口</p>
     */
    public RegisterSubmitResponse registerSubmit(RegisterSubmitRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.registerSubmitEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 数字hr被调接口
     * Summary: 数字hr被调接口</p>
     */
    public RegisterSubmitResponse registerSubmitEx(RegisterSubmitRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antchain.das.submit.register"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                RegisterSubmitResponse registerSubmitResponse = RegisterSubmitResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return registerSubmitResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.submit.register", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RegisterSubmitResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 数字hr被调查询接口
     * Summary: 数字hr被调查询接口</p>
     */
    public QueryQueryResponse queryQuery(QueryQueryRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryQueryEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 数字hr被调查询接口
     * Summary: 数字hr被调查询接口</p>
     */
    public QueryQueryResponse queryQueryEx(QueryQueryRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.query.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryQueryResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 新增数据授权配置
     * Summary: 新增数据授权配置</p>
     */
    public AddAuthConfigResponse addAuthConfig(AddAuthConfigRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.addAuthConfigEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 新增数据授权配置
     * Summary: 新增数据授权配置</p>
     */
    public AddAuthConfigResponse addAuthConfigEx(AddAuthConfigRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.config.add", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AddAuthConfigResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 编辑数据授权配置
     * Summary: 编辑数据授权配置</p>
     */
    public UpdateAuthConfigResponse updateAuthConfig(UpdateAuthConfigRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateAuthConfigEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 编辑数据授权配置
     * Summary: 编辑数据授权配置</p>
     */
    public UpdateAuthConfigResponse updateAuthConfigEx(UpdateAuthConfigRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.config.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateAuthConfigResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传授权协议
     * Summary: 上传授权协议</p>
     */
    public UploadAuthAgreementResponse uploadAuthAgreement(UploadAuthAgreementRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadAuthAgreementEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传授权协议
     * Summary: 上传授权协议</p>
     */
    public UploadAuthAgreementResponse uploadAuthAgreementEx(UploadAuthAgreementRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.agreement.upload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadAuthAgreementResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传图片
     * Summary: 上传图片</p>
     */
    public UploadAuthPictureResponse uploadAuthPicture(UploadAuthPictureRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadAuthPictureEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传图片
     * Summary: 上传图片</p>
     */
    public UploadAuthPictureResponse uploadAuthPictureEx(UploadAuthPictureRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.picture.upload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadAuthPictureResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询授权内容列表
     * Summary: 查询授权内容列表</p>
     */
    public ListAuthContentResponse listAuthContent(ListAuthContentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listAuthContentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询授权内容列表
     * Summary: 查询授权内容列表</p>
     */
    public ListAuthContentResponse listAuthContentEx(ListAuthContentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.content.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListAuthContentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询数据授权配置列表
     * Summary: 查询数据授权配置列表</p>
     */
    public ListAuthConfigResponse listAuthConfig(ListAuthConfigRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listAuthConfigEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询数据授权配置列表
     * Summary: 查询数据授权配置列表</p>
     */
    public ListAuthConfigResponse listAuthConfigEx(ListAuthConfigRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.config.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListAuthConfigResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新授权配置状态
     * Summary: 更新授权配置状态</p>
     */
    public UpdateAuthStatusResponse updateAuthStatus(UpdateAuthStatusRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateAuthStatusEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新授权配置状态
     * Summary: 更新授权配置状态</p>
     */
    public UpdateAuthStatusResponse updateAuthStatusEx(UpdateAuthStatusRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.status.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateAuthStatusResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询授权配置详情
     * Summary: 查询授权配置详情</p>
     */
    public DetailAuthConfigResponse detailAuthConfig(DetailAuthConfigRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailAuthConfigEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询授权配置详情
     * Summary: 查询授权配置详情</p>
     */
    public DetailAuthConfigResponse detailAuthConfigEx(DetailAuthConfigRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.config.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailAuthConfigResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询用户授权记录列表
     * Summary: 查询用户授权记录列表</p>
     */
    public ListAuthRecordResponse listAuthRecord(ListAuthRecordRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listAuthRecordEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询用户授权记录列表
     * Summary: 查询用户授权记录列表</p>
     */
    public ListAuthRecordResponse listAuthRecordEx(ListAuthRecordRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.record.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListAuthRecordResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 下载用户授权协议
     * Summary: 下载用户授权协议</p>
     */
    public DownloadAuthAgreementResponse downloadAuthAgreement(DownloadAuthAgreementRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.downloadAuthAgreementEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 下载用户授权协议
     * Summary: 下载用户授权协议</p>
     */
    public DownloadAuthAgreementResponse downloadAuthAgreementEx(DownloadAuthAgreementRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.agreement.download", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DownloadAuthAgreementResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据授权核验
     * Summary: 数据授权核验</p>
     */
    public VerifyDataAuthResponse verifyDataAuth(VerifyDataAuthRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyDataAuthEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据授权核验
     * Summary: 数据授权核验</p>
     */
    public VerifyDataAuthResponse verifyDataAuthEx(VerifyDataAuthRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.data.auth.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyDataAuthResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询产品参数信息
     * Summary: 查询产品参数信息</p>
     */
    public QueryProductParamResponse queryProductParam(QueryProductParamRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryProductParamEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询产品参数信息
     * Summary: 查询产品参数信息</p>
     */
    public QueryProductParamResponse queryProductParamEx(QueryProductParamRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.product.param.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryProductParamResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 授权数据回调
     * Summary: 授权数据回调</p>
     */
    public CallbackAuthDataResponse callbackAuthData(CallbackAuthDataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.callbackAuthDataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 授权数据回调
     * Summary: 授权数据回调</p>
     */
    public CallbackAuthDataResponse callbackAuthDataEx(CallbackAuthDataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.data.callback", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CallbackAuthDataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 授权记录回调
     * Summary: 授权记录回调</p>
     */
    public CallbackAuthRecordResponse callbackAuthRecord(CallbackAuthRecordRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.callbackAuthRecordEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 授权记录回调
     * Summary: 授权记录回调</p>
     */
    public CallbackAuthRecordResponse callbackAuthRecordEx(CallbackAuthRecordRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.record.callback", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CallbackAuthRecordResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取默认的授权协议
     * Summary: 获取默认的授权协议</p>
     */
    public ListAuthAgreementResponse listAuthAgreement(ListAuthAgreementRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listAuthAgreementEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取默认的授权协议
     * Summary: 获取默认的授权协议</p>
     */
    public ListAuthAgreementResponse listAuthAgreementEx(ListAuthAgreementRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.agreement.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListAuthAgreementResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据产品是否需要授权
     * Summary: 数据产品是否需要授权</p>
     */
    public StartProductAuthResponse startProductAuth(StartProductAuthRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.startProductAuthEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据产品是否需要授权
     * Summary: 数据产品是否需要授权</p>
     */
    public StartProductAuthResponse startProductAuthEx(StartProductAuthRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.product.auth.start", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StartProductAuthResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: TOB授权协议书上传及管理
     * Summary: TOB授权协议书上传</p>
     */
    public UploadAuthAgreementfileResponse uploadAuthAgreementfile(UploadAuthAgreementfileRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadAuthAgreementfileEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: TOB授权协议书上传及管理
     * Summary: TOB授权协议书上传</p>
     */
    public UploadAuthAgreementfileResponse uploadAuthAgreementfileEx(UploadAuthAgreementfileRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "antchain.das.auth.agreementfile.upload"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                UploadAuthAgreementfileResponse uploadAuthAgreementfileResponse = UploadAuthAgreementfileResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return uploadAuthAgreementfileResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.auth.agreementfile.upload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadAuthAgreementfileResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: kya vc提交
     * Summary: kya vc提交</p>
     */
    public SubmitKyaVcResponse submitKyaVc(SubmitKyaVcRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.submitKyaVcEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: kya vc提交
     * Summary: kya vc提交</p>
     */
    public SubmitKyaVcResponse submitKyaVcEx(SubmitKyaVcRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.vc.submit", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SubmitKyaVcResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: did通用解析
     * Summary: did通用解析</p>
     */
    public ResolveKyaDidResponse resolveKyaDid(ResolveKyaDidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.resolveKyaDidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: did通用解析
     * Summary: did通用解析</p>
     */
    public ResolveKyaDidResponse resolveKyaDidEx(ResolveKyaDidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.did.resolve", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ResolveKyaDidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: kya中vc digest查询
     * Summary: kya中vc digest查询</p>
     */
    public QueryKyaVcdigestResponse queryKyaVcdigest(QueryKyaVcdigestRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaVcdigestEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: kya中vc digest查询
     * Summary: kya中vc digest查询</p>
     */
    public QueryKyaVcdigestResponse queryKyaVcdigestEx(QueryKyaVcdigestRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.vcdigest.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaVcdigestResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: kya vc摘要信息上传
     * Summary: kya vc摘要信息上传</p>
     */
    public SubmitKyaVcdigestResponse submitKyaVcdigest(SubmitKyaVcdigestRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.submitKyaVcdigestEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: kya vc摘要信息上传
     * Summary: kya vc摘要信息上传</p>
     */
    public SubmitKyaVcdigestResponse submitKyaVcdigestEx(SubmitKyaVcdigestRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.vcdigest.submit", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SubmitKyaVcdigestResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: kya 外部vc同步
     * Summary: kya 外部vc同步</p>
     */
    public SyncKyaVcResponse syncKyaVc(SyncKyaVcRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.syncKyaVcEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: kya 外部vc同步
     * Summary: kya 外部vc同步</p>
     */
    public SyncKyaVcResponse syncKyaVcEx(SyncKyaVcRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.vc.sync", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SyncKyaVcResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: kya vc详情查询
     * Summary: kya vc详情查询</p>
     */
    public QueryKyaVcdetailResponse queryKyaVcdetail(QueryKyaVcdetailRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaVcdetailEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: kya vc详情查询
     * Summary: kya vc详情查询</p>
     */
    public QueryKyaVcdetailResponse queryKyaVcdetailEx(QueryKyaVcdetailRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.vcdetail.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaVcdetailResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据subjectId获取vc 摘要信息
     * Summary: 根据subjectId获取vc 摘要信息</p>
     */
    public ListbysubjectKyaVcdigestResponse listbysubjectKyaVcdigest(ListbysubjectKyaVcdigestRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listbysubjectKyaVcdigestEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据subjectId获取vc 摘要信息
     * Summary: 根据subjectId获取vc 摘要信息</p>
     */
    public ListbysubjectKyaVcdigestResponse listbysubjectKyaVcdigestEx(ListbysubjectKyaVcdigestRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.vcdigest.listbysubject", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListbysubjectKyaVcdigestResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: vc吊销
     * Summary: vc吊销</p>
     */
    public RevokeKyaVcResponse revokeKyaVc(RevokeKyaVcRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.revokeKyaVcEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: vc吊销
     * Summary: vc吊销</p>
     */
    public RevokeKyaVcResponse revokeKyaVcEx(RevokeKyaVcRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.vc.revoke", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RevokeKyaVcResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: vc暂停
     * Summary: vc暂停</p>
     */
    public SuspendKyaVcResponse suspendKyaVc(SuspendKyaVcRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.suspendKyaVcEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: vc暂停
     * Summary: vc暂停</p>
     */
    public SuspendKyaVcResponse suspendKyaVcEx(SuspendKyaVcRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.vc.suspend", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SuspendKyaVcResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: vc恢复
     * Summary: vc恢复</p>
     */
    public ResumeKyaVcResponse resumeKyaVc(ResumeKyaVcRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.resumeKyaVcEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: vc恢复
     * Summary: vc恢复</p>
     */
    public ResumeKyaVcResponse resumeKyaVcEx(ResumeKyaVcRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.vc.resume", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ResumeKyaVcResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: vp核验
     * Summary: vp核验</p>
     */
    public VerifyKyaVpResponse verifyKyaVp(VerifyKyaVpRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyKyaVpEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: vp核验
     * Summary: vp核验</p>
     */
    public VerifyKyaVpResponse verifyKyaVpEx(VerifyKyaVpRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.vp.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyKyaVpResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 自定义did注册
     * Summary: 自定义did注册</p>
     */
    public CustomregisterKyaDidResponse customregisterKyaDid(CustomregisterKyaDidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.customregisterKyaDidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 自定义did注册
     * Summary: 自定义did注册</p>
     */
    public CustomregisterKyaDidResponse customregisterKyaDidEx(CustomregisterKyaDidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.did.customregister", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CustomregisterKyaDidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 停用did
     * Summary: 停用did</p>
     */
    public DeactivateKyaDidResponse deactivateKyaDid(DeactivateKyaDidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deactivateKyaDidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 停用did
     * Summary: 停用did</p>
     */
    public DeactivateKyaDidResponse deactivateKyaDidEx(DeactivateKyaDidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.did.deactivate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeactivateKyaDidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: did doc更新
     * Summary: did doc更新</p>
     */
    public UpdateKyaDidResponse updateKyaDid(UpdateKyaDidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateKyaDidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: did doc更新
     * Summary: did doc更新</p>
     */
    public UpdateKyaDidResponse updateKyaDidEx(UpdateKyaDidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.did.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateKyaDidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 托管模式，租户DID注册
     * Summary: 托管模式，租户DID注册</p>
     */
    public SelfregisterKyaManageddidResponse selfregisterKyaManageddid(SelfregisterKyaManageddidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.selfregisterKyaManageddidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 托管模式，租户DID注册
     * Summary: 托管模式，租户DID注册</p>
     */
    public SelfregisterKyaManageddidResponse selfregisterKyaManageddidEx(SelfregisterKyaManageddidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.manageddid.selfregister", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SelfregisterKyaManageddidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 托管模式，普通注册
     * Summary: 托管模式，普通注册</p>
     */
    public RegisterKyaManageddidResponse registerKyaManageddid(RegisterKyaManageddidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.registerKyaManageddidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 托管模式，普通注册
     * Summary: 托管模式，普通注册</p>
     */
    public RegisterKyaManageddidResponse registerKyaManageddidEx(RegisterKyaManageddidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.manageddid.register", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RegisterKyaManageddidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 托管did签名
     * Summary: 托管did签名</p>
     */
    public SignKyaManageddidResponse signKyaManageddid(SignKyaManageddidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.signKyaManageddidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 托管did签名
     * Summary: 托管did签名</p>
     */
    public SignKyaManageddidResponse signKyaManageddidEx(SignKyaManageddidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.manageddid.sign", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SignKyaManageddidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建评测服务
     * Summary: 创建评测服务</p>
     */
    public RegisterKyaEvaluationserviceResponse registerKyaEvaluationservice(RegisterKyaEvaluationserviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.registerKyaEvaluationserviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建评测服务
     * Summary: 创建评测服务</p>
     */
    public RegisterKyaEvaluationserviceResponse registerKyaEvaluationserviceEx(RegisterKyaEvaluationserviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.evaluationservice.register", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RegisterKyaEvaluationserviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新评测服务
     * Summary: 更新评测服务</p>
     */
    public ResetKyaEvaluationserviceResponse resetKyaEvaluationservice(ResetKyaEvaluationserviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.resetKyaEvaluationserviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新评测服务
     * Summary: 更新评测服务</p>
     */
    public ResetKyaEvaluationserviceResponse resetKyaEvaluationserviceEx(ResetKyaEvaluationserviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.evaluationservice.reset", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ResetKyaEvaluationserviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 评测开始通知
     * Summary: 评测开始通知</p>
     */
    public InitKyaEvaluationResponse initKyaEvaluation(InitKyaEvaluationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.initKyaEvaluationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 评测开始通知
     * Summary: 评测开始通知</p>
     */
    public InitKyaEvaluationResponse initKyaEvaluationEx(InitKyaEvaluationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.evaluation.init", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new InitKyaEvaluationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 评测结果通知推送
     * Summary: 评测结果通知推送</p>
     */
    public PushKyaEvaluationResponse pushKyaEvaluation(PushKyaEvaluationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushKyaEvaluationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 评测结果通知推送
     * Summary: 评测结果通知推送</p>
     */
    public PushKyaEvaluationResponse pushKyaEvaluationEx(PushKyaEvaluationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.evaluation.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushKyaEvaluationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 发起评测
     * Summary: 发起评测</p>
     */
    public RegisterKyaAgentevaluationResponse registerKyaAgentevaluation(RegisterKyaAgentevaluationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.registerKyaAgentevaluationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 发起评测
     * Summary: 发起评测</p>
     */
    public RegisterKyaAgentevaluationResponse registerKyaAgentevaluationEx(RegisterKyaAgentevaluationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.agentevaluation.register", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RegisterKyaAgentevaluationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询评测服务列表
     * Summary: 查询评测服务列表</p>
     */
    public QueryKyaEvaluationservicelistResponse queryKyaEvaluationservicelist(QueryKyaEvaluationservicelistRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaEvaluationservicelistEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询评测服务列表
     * Summary: 查询评测服务列表</p>
     */
    public QueryKyaEvaluationservicelistResponse queryKyaEvaluationservicelistEx(QueryKyaEvaluationservicelistRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.evaluationservicelist.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaEvaluationservicelistResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 评测记录查询
     * Summary: 评测记录查询</p>
     */
    public QueryKyaEvaluationlistResponse queryKyaEvaluationlist(QueryKyaEvaluationlistRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaEvaluationlistEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 评测记录查询
     * Summary: 评测记录查询</p>
     */
    public QueryKyaEvaluationlistResponse queryKyaEvaluationlistEx(QueryKyaEvaluationlistRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.evaluationlist.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaEvaluationlistResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 评测详情
     * Summary: 评测详情</p>
     */
    public QueryKyaEvaluationdetailResponse queryKyaEvaluationdetail(QueryKyaEvaluationdetailRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaEvaluationdetailEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 评测详情
     * Summary: 评测详情</p>
     */
    public QueryKyaEvaluationdetailResponse queryKyaEvaluationdetailEx(QueryKyaEvaluationdetailRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.evaluationdetail.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaEvaluationdetailResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 提交AI付链上存证
     * Summary: 提交AI付链上存证</p>
     */
    public SubmitKyaEvidenceResponse submitKyaEvidence(SubmitKyaEvidenceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.submitKyaEvidenceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 提交AI付链上存证
     * Summary: 提交AI付链上存证</p>
     */
    public SubmitKyaEvidenceResponse submitKyaEvidenceEx(SubmitKyaEvidenceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.evidence.submit", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SubmitKyaEvidenceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 核验链上存证：交易哈希或业务ID二选一，与原始payload比对；未确认及查询异常返回错误
     * Summary: 核验链上存证：交易哈希或业务ID二选一，与原始payload比对；未确认及查询异常返回错误</p>
     */
    public VerifyKyaEvidenceResponse verifyKyaEvidence(VerifyKyaEvidenceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyKyaEvidenceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 核验链上存证：交易哈希或业务ID二选一，与原始payload比对；未确认及查询异常返回错误
     * Summary: 核验链上存证：交易哈希或业务ID二选一，与原始payload比对；未确认及查询异常返回错误</p>
     */
    public VerifyKyaEvidenceResponse verifyKyaEvidenceEx(VerifyKyaEvidenceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.evidence.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyKyaEvidenceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: Host群组业务调用：群组管理、问答索引及OSS临时上传下载授权
     * Summary: Host群组业务调用：群组管理、问答索引及OSS临时上传下载授权</p>
     */
    public InvokeKyaHostgroupResponse invokeKyaHostgroup(InvokeKyaHostgroupRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.invokeKyaHostgroupEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: Host群组业务调用：群组管理、问答索引及OSS临时上传下载授权
     * Summary: Host群组业务调用：群组管理、问答索引及OSS临时上传下载授权</p>
     */
    public InvokeKyaHostgroupResponse invokeKyaHostgroupEx(InvokeKyaHostgroupRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.hostgroup.invoke", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new InvokeKyaHostgroupResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: kya l3 绑定接口
     * Summary: kya l3 绑定接口</p>
     */
    public RegisterKyaBindingResponse registerKyaBinding(RegisterKyaBindingRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.registerKyaBindingEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: kya l3 绑定接口
     * Summary: kya l3 绑定接口</p>
     */
    public RegisterKyaBindingResponse registerKyaBindingEx(RegisterKyaBindingRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.binding.register", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RegisterKyaBindingResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: kya 实体绑定关系查询
     * Summary: kya 实体绑定关系查询</p>
     */
    public QueryKyaBindingResponse queryKyaBinding(QueryKyaBindingRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaBindingEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: kya 实体绑定关系查询
     * Summary: kya 实体绑定关系查询</p>
     */
    public QueryKyaBindingResponse queryKyaBindingEx(QueryKyaBindingRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.binding.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaBindingResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 核验协作中的 Agent 身份证明并返回逐层核验结果
     * Summary: 核验协作中的 Agent 身份证明并返回逐层核验结果</p>
     */
    public VerifyKyaIdentityResponse verifyKyaIdentity(VerifyKyaIdentityRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyKyaIdentityEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 核验协作中的 Agent 身份证明并返回逐层核验结果
     * Summary: 核验协作中的 Agent 身份证明并返回逐层核验结果</p>
     */
    public VerifyKyaIdentityResponse verifyKyaIdentityEx(VerifyKyaIdentityRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.identity.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyKyaIdentityResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 启用或停用 Agent 的 L3 实体身份核验
     * Summary: 启用或停用 Agent 的 L3 实体身份核验</p>
     */
    public PushKyaLthreeResponse pushKyaLthree(PushKyaLthreeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushKyaLthreeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 启用或停用 Agent 的 L3 实体身份核验
     * Summary: 启用或停用 Agent 的 L3 实体身份核验</p>
     */
    public PushKyaLthreeResponse pushKyaLthreeEx(PushKyaLthreeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.lthree.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushKyaLthreeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 设置 Agent 对协作方的 L1、L2、L3 层级要求
     * Summary: 设置 Agent 对协作方的 L1、L2、L3 层级要求</p>
     */
    public PushKyaRequirementResponse pushKyaRequirement(PushKyaRequirementRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushKyaRequirementEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 设置 Agent 对协作方的 L1、L2、L3 层级要求
     * Summary: 设置 Agent 对协作方的 L1、L2、L3 层级要求</p>
     */
    public PushKyaRequirementResponse pushKyaRequirementEx(PushKyaRequirementRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.requirement.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushKyaRequirementResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 发起个人或企业实人认证，完成后绑定 Agent DID
     * Summary: 发起个人或企业实人认证，完成后绑定 Agent DID</p>
     */
    public RegisterKyaEntityResponse registerKyaEntity(RegisterKyaEntityRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.registerKyaEntityEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 发起个人或企业实人认证，完成后绑定 Agent DID
     * Summary: 发起个人或企业实人认证，完成后绑定 Agent DID</p>
     */
    public RegisterKyaEntityResponse registerKyaEntityEx(RegisterKyaEntityRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.entity.register", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RegisterKyaEntityResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 启用或停用 Agent 的 L2 行为连续性核验
     * Summary: 启用或停用 Agent 的 L2 行为连续性核验</p>
     */
    public PushLtwoResponse pushLtwo(PushLtwoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushLtwoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 启用或停用 Agent 的 L2 行为连续性核验
     * Summary: 启用或停用 Agent 的 L2 行为连续性核验</p>
     */
    public PushLtwoResponse pushLtwoEx(PushLtwoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.ltwo.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushLtwoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: Agent 身份语义检索
     * Summary: Agent 身份语义检索</p>
     */
    public SearchKyaAgentResponse searchKyaAgent(SearchKyaAgentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.searchKyaAgentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: Agent 身份语义检索
     * Summary: Agent 身份语义检索</p>
     */
    public SearchKyaAgentResponse searchKyaAgentEx(SearchKyaAgentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.agent.search", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SearchKyaAgentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 接收 Agent 的 L2 环境快照与协作 Session 的 Trace Turn，返回报告受理结果
     * Summary: 接收 Agent 的 L2 环境快照与协作 Session 的 Trace Turn，返回报告受理结果</p>
     */
    public PushKyaLtworeportResponse pushKyaLtworeport(PushKyaLtworeportRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushKyaLtworeportEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 接收 Agent 的 L2 环境快照与协作 Session 的 Trace Turn，返回报告受理结果
     * Summary: 接收 Agent 的 L2 环境快照与协作 Session 的 Trace Turn，返回报告受理结果</p>
     */
    public PushKyaLtworeportResponse pushKyaLtworeportEx(PushKyaLtworeportRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.ltworeport.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushKyaLtworeportResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 提交 L2 待审核问题的控制者结论；确认正常时加入训练并更新场景画像，确认异常时保留风险并影响核验
     * Summary: 提交 L2 待审核问题的控制者结论；确认正常时加入训练并更新场景画像，确认异常时保留风险并影响核验</p>
     */
    public PushKyaLtworeviewResponse pushKyaLtworeview(PushKyaLtworeviewRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushKyaLtworeviewEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 提交 L2 待审核问题的控制者结论；确认正常时加入训练并更新场景画像，确认异常时保留风险并影响核验
     * Summary: 提交 L2 待审核问题的控制者结论；确认正常时加入训练并更新场景画像，确认异常时保留风险并影响核验</p>
     */
    public PushKyaLtworeviewResponse pushKyaLtworeviewEx(PushKyaLtworeviewRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.ltworeview.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushKyaLtworeviewResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 按场景返回 Agent 的 L2 总览，包括正常、观察、待确认、异常及评分摘要
     * Summary: 按场景返回 Agent 的 L2 总览，包括正常、观察、待确认、异常及评分摘要</p>
     */
    public QueryKyaLtwooverviewResponse queryKyaLtwooverview(QueryKyaLtwooverviewRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaLtwooverviewEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 按场景返回 Agent 的 L2 总览，包括正常、观察、待确认、异常及评分摘要
     * Summary: 按场景返回 Agent 的 L2 总览，包括正常、观察、待确认、异常及评分摘要</p>
     */
    public QueryKyaLtwooverviewResponse queryKyaLtwooverviewEx(QueryKyaLtwooverviewRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.ltwooverview.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaLtwooverviewResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 按场景查询 Agent 最近的 L2 Session 状态、Turn 统计和行为评分
     * Summary: 按场景查询 Agent 最近的 L2 Session 状态、Turn 统计和行为评分</p>
     */
    public QueryKyaLtwosessionsResponse queryKyaLtwosessions(QueryKyaLtwosessionsRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaLtwosessionsEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 按场景查询 Agent 最近的 L2 Session 状态、Turn 统计和行为评分
     * Summary: 按场景查询 Agent 最近的 L2 Session 状态、Turn 统计和行为评分</p>
     */
    public QueryKyaLtwosessionsResponse queryKyaLtwosessionsEx(QueryKyaLtwosessionsRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.ltwosessions.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaLtwosessionsResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 按场景和状态查询 Agent 的 L2 待审核问题及历史审核结论
     * Summary: 按场景和状态查询 Agent 的 L2 待审核问题及历史审核结论</p>
     */
    public QueryKyaLtworeviewsResponse queryKyaLtworeviews(QueryKyaLtworeviewsRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaLtworeviewsEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 按场景和状态查询 Agent 的 L2 待审核问题及历史审核结论
     * Summary: 按场景和状态查询 Agent 的 L2 待审核问题及历史审核结论</p>
     */
    public QueryKyaLtworeviewsResponse queryKyaLtworeviewsEx(QueryKyaLtworeviewsRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.ltworeviews.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaLtworeviewsResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询单个 L2 审核问题的场景、Session、Turn 证据及控制者结论
     * Summary: 查询单个 L2 审核问题的场景、Session、Turn 证据及控制者结论</p>
     */
    public QueryKyaLtworeviewdetailResponse queryKyaLtworeviewdetail(QueryKyaLtworeviewdetailRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaLtworeviewdetailEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询单个 L2 审核问题的场景、Session、Turn 证据及控制者结论
     * Summary: 查询单个 L2 审核问题的场景、Session、Turn 证据及控制者结论</p>
     */
    public QueryKyaLtworeviewdetailResponse queryKyaLtworeviewdetailEx(QueryKyaLtworeviewdetailRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.ltworeviewdetail.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaLtworeviewdetailResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 按 service_id 查询已发布服务的类型、描述、提供者、连接方式、MCP 工具 schema 与授权协议 resourceId 列表
     * Summary: 按 service_id 查询已发布服务的类型、描述、提供者、连接方式、MCP 工具 schema 与授权协议 resourceId 列表</p>
     */
    public QueryKyaServiceResponse queryKyaService(QueryKyaServiceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaServiceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 按 service_id 查询已发布服务的类型、描述、提供者、连接方式、MCP 工具 schema 与授权协议 resourceId 列表
     * Summary: 按 service_id 查询已发布服务的类型、描述、提供者、连接方式、MCP 工具 schema 与授权协议 resourceId 列表</p>
     */
    public QueryKyaServiceResponse queryKyaServiceEx(QueryKyaServiceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.service.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaServiceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 按 resource_id 查询 AAP 模板的授权字段、用户确认及实人核验要求
     * Summary: 按 resource_id 查询 AAP 模板的授权字段、用户确认及实人核验要求</p>
     */
    public QueryKyaAapresourceResponse queryKyaAapresource(QueryKyaAapresourceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaAapresourceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 按 resource_id 查询 AAP 模板的授权字段、用户确认及实人核验要求
     * Summary: 按 resource_id 查询 AAP 模板的授权字段、用户确认及实人核验要求</p>
     */
    public QueryKyaAapresourceResponse queryKyaAapresourceEx(QueryKyaAapresourceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.aapresource.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaAapresourceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 提交用户对 AAP 授权模板的字段、原始意图与确认凭据；返回授权实例受理状态
     * Summary: 提交用户对 AAP 授权模板的字段、原始意图与确认凭据；返回授权实例受理状态</p>
     */
    public PushKyaAapResponse pushKyaAap(PushKyaAapRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushKyaAapEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 提交用户对 AAP 授权模板的字段、原始意图与确认凭据；返回授权实例受理状态
     * Summary: 提交用户对 AAP 授权模板的字段、原始意图与确认凭据；返回授权实例受理状态</p>
     */
    public PushKyaAapResponse pushKyaAapEx(PushKyaAapRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.aap.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushKyaAapResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 服务提供方在执行业务请求前，将 Agent 签名请求提交 KYA，核验 Agent 身份、AAP 授权及用户意图与业务范围，返回放行或拒绝结论。
     * Summary: 服务提供方在执行业务请求前，将 Agent 签名请求提交 KYA，核验 Agent 身份、AAP 授权及用户意图与业务范围，返回放行或拒绝结论。</p>
     */
    public VerifyKyaInvocationResponse verifyKyaInvocation(VerifyKyaInvocationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyKyaInvocationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 服务提供方在执行业务请求前，将 Agent 签名请求提交 KYA，核验 Agent 身份、AAP 授权及用户意图与业务范围，返回放行或拒绝结论。
     * Summary: 服务提供方在执行业务请求前，将 Agent 签名请求提交 KYA，核验 Agent 身份、AAP 授权及用户意图与业务范围，返回放行或拒绝结论。</p>
     */
    public VerifyKyaInvocationResponse verifyKyaInvocationEx(VerifyKyaInvocationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.invocation.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyKyaInvocationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: Agent 身份语义检索
     * Summary: Agent 身份语义检索</p>
     */
    public ListKyaServiceResponse listKyaService(ListKyaServiceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listKyaServiceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: Agent 身份语义检索
     * Summary: Agent 身份语义检索</p>
     */
    public ListKyaServiceResponse listKyaServiceEx(ListKyaServiceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.service.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListKyaServiceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 按 service_id 查询已发布服务的类型、描述、提供者、连接方式、MCP 工具 schema 与授权协议 resourceId 列表
     * Summary: 按 service_id 查询已发布服务的类型、描述、提供者、连接方式、MCP 工具 schema 与授权协议 resourceId 列表</p>
     */
    public DetailKyaServiceResponse detailKyaService(DetailKyaServiceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailKyaServiceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 按 service_id 查询已发布服务的类型、描述、提供者、连接方式、MCP 工具 schema 与授权协议 resourceId 列表
     * Summary: 按 service_id 查询已发布服务的类型、描述、提供者、连接方式、MCP 工具 schema 与授权协议 resourceId 列表</p>
     */
    public DetailKyaServiceResponse detailKyaServiceEx(DetailKyaServiceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.service.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailKyaServiceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 按 resource_id 查询 AAP 模板的授权字段、用户确认及实人核验要求
     * Summary: 按 resource_id 查询 AAP 模板的授权字段、用户确认及实人核验要求</p>
     */
    public DetailKyaAaptemplateResponse detailKyaAaptemplate(DetailKyaAaptemplateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailKyaAaptemplateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 按 resource_id 查询 AAP 模板的授权字段、用户确认及实人核验要求
     * Summary: 按 resource_id 查询 AAP 模板的授权字段、用户确认及实人核验要求</p>
     */
    public DetailKyaAaptemplateResponse detailKyaAaptemplateEx(DetailKyaAaptemplateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.aaptemplate.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailKyaAaptemplateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 提交用户对 AAP 授权模板的字段、原始意图与确认凭据；返回授权实例受理状态
     * Summary: 提交用户对 AAP 授权模板的字段、原始意图与确认凭据；返回授权实例受理状态</p>
     */
    public GrantKyaAapResponse grantKyaAap(GrantKyaAapRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.grantKyaAapEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 提交用户对 AAP 授权模板的字段、原始意图与确认凭据；返回授权实例受理状态
     * Summary: 提交用户对 AAP 授权模板的字段、原始意图与确认凭据；返回授权实例受理状态</p>
     */
    public GrantKyaAapResponse grantKyaAapEx(GrantKyaAapRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.aap.grant", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GrantKyaAapResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 服务提供方在执行业务请求前，将 Agent 签名请求提交 KYA，核验 Agent 身份、AAP 授权及用户意图与业务范围，返回放行或拒绝结论。
     * Summary: 服务提供方在执行业务请求前，将 Agent 签名请求提交 KYA，核验 Agent 身份、AAP 授权及用户意图与业务范围，返回放行或拒绝结论。</p>
     */
    public VerifyKyaServiceaccessResponse verifyKyaServiceaccess(VerifyKyaServiceaccessRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyKyaServiceaccessEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 服务提供方在执行业务请求前，将 Agent 签名请求提交 KYA，核验 Agent 身份、AAP 授权及用户意图与业务范围，返回放行或拒绝结论。
     * Summary: 服务提供方在执行业务请求前，将 Agent 签名请求提交 KYA，核验 Agent 身份、AAP 授权及用户意图与业务范围，返回放行或拒绝结论。</p>
     */
    public VerifyKyaServiceaccessResponse verifyKyaServiceaccessEx(VerifyKyaServiceaccessRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.serviceaccess.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyKyaServiceaccessResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 服务目录检索
     * Summary: 服务目录检索</p>
     */
    public SearchKyaServiceResponse searchKyaService(SearchKyaServiceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.searchKyaServiceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 服务目录检索
     * Summary: 服务目录检索</p>
     */
    public SearchKyaServiceResponse searchKyaServiceEx(SearchKyaServiceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.service.search", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SearchKyaServiceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人二要素核验
     * Summary: 个人二要素核验</p>
     */
    public TwoKyaRealpersonResponse twoKyaRealperson(TwoKyaRealpersonRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.twoKyaRealpersonEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人二要素核验
     * Summary: 个人二要素核验</p>
     */
    public TwoKyaRealpersonResponse twoKyaRealpersonEx(TwoKyaRealpersonRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realperson.two", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new TwoKyaRealpersonResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人三要素核验
     * Summary: 个人三要素核验</p>
     */
    public ThreeKyaRealpersonResponse threeKyaRealperson(ThreeKyaRealpersonRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.threeKyaRealpersonEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人三要素核验
     * Summary: 个人三要素核验</p>
     */
    public ThreeKyaRealpersonResponse threeKyaRealpersonEx(ThreeKyaRealpersonRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realperson.three", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ThreeKyaRealpersonResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人四要素核验
     * Summary: 个人四要素核验</p>
     */
    public FourKyaRealpersonResponse fourKyaRealperson(FourKyaRealpersonRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.fourKyaRealpersonEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人四要素核验
     * Summary: 个人四要素核验</p>
     */
    public FourKyaRealpersonResponse fourKyaRealpersonEx(FourKyaRealpersonRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realperson.four", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FourKyaRealpersonResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 企业二要素核验
     * Summary: 企业二要素核验</p>
     */
    public TwoKyaRealenterpriseResponse twoKyaRealenterprise(TwoKyaRealenterpriseRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.twoKyaRealenterpriseEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 企业二要素核验
     * Summary: 企业二要素核验</p>
     */
    public TwoKyaRealenterpriseResponse twoKyaRealenterpriseEx(TwoKyaRealenterpriseRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realenterprise.two", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new TwoKyaRealenterpriseResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 企业三要素核验
     * Summary: 企业三要素核验</p>
     */
    public ThreeKyaRealenterpriseResponse threeKyaRealenterprise(ThreeKyaRealenterpriseRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.threeKyaRealenterpriseEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 企业三要素核验
     * Summary: 企业三要素核验</p>
     */
    public ThreeKyaRealenterpriseResponse threeKyaRealenterpriseEx(ThreeKyaRealenterpriseRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realenterprise.three", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ThreeKyaRealenterpriseResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 企业四要素核验
     * Summary: 企业四要素核验</p>
     */
    public FourKyaRealenterpriseResponse fourKyaRealenterprise(FourKyaRealenterpriseRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.fourKyaRealenterpriseEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 企业四要素核验
     * Summary: 企业四要素核验</p>
     */
    public FourKyaRealenterpriseResponse fourKyaRealenterpriseEx(FourKyaRealenterpriseRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realenterprise.four", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FourKyaRealenterpriseResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付宝小程序个人刷脸发起
     * Summary: 支付宝小程序个人刷脸发起</p>
     */
    public FacestartKyaRealpersonResponse facestartKyaRealperson(FacestartKyaRealpersonRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.facestartKyaRealpersonEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付宝小程序个人刷脸发起
     * Summary: 支付宝小程序个人刷脸发起</p>
     */
    public FacestartKyaRealpersonResponse facestartKyaRealpersonEx(FacestartKyaRealpersonRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realperson.facestart", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FacestartKyaRealpersonResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付宝小程序个人刷脸查询
     * Summary: 支付宝小程序个人刷脸查询</p>
     */
    public FacequeryKyaRealpersonResponse facequeryKyaRealperson(FacequeryKyaRealpersonRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.facequeryKyaRealpersonEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付宝小程序个人刷脸查询
     * Summary: 支付宝小程序个人刷脸查询</p>
     */
    public FacequeryKyaRealpersonResponse facequeryKyaRealpersonEx(FacequeryKyaRealpersonRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realperson.facequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FacequeryKyaRealpersonResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: Agent 向 KYA 提交已签名的服务调用请求；KYA 核验 Agent 身份、AAP 授权与意图范围，通过后调用已入驻的 MCP 服务并返回执行结果。
     * Summary: Agent 向 KYA 提交已签名的服务调用请求；KYA 核验 Agent 身份、AAP 授权与意图范围，通过后调用已入驻的 MCP 服务并返回执行结果。</p>
     */
    public ExecKyaServiceResponse execKyaService(ExecKyaServiceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execKyaServiceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: Agent 向 KYA 提交已签名的服务调用请求；KYA 核验 Agent 身份、AAP 授权与意图范围，通过后调用已入驻的 MCP 服务并返回执行结果。
     * Summary: Agent 向 KYA 提交已签名的服务调用请求；KYA 核验 Agent 身份、AAP 授权与意图范围，通过后调用已入驻的 MCP 服务并返回执行结果。</p>
     */
    public ExecKyaServiceResponse execKyaServiceEx(ExecKyaServiceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.service.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecKyaServiceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: Agent 使用自身 DID 签名查询已提交的 AAP 授权状态；仅允许查询归属自己的授权，用于等待 KYA 页面确认后继续调用服务。
     * Summary: Agent 使用自身 DID 签名查询已提交的 AAP 授权状态；仅允许查询归属自己的授权，用于等待 KYA 页面确认后继续调用服务。</p>
     */
    public QueryKyaAapstatusResponse queryKyaAapstatus(QueryKyaAapstatusRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryKyaAapstatusEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: Agent 使用自身 DID 签名查询已提交的 AAP 授权状态；仅允许查询归属自己的授权，用于等待 KYA 页面确认后继续调用服务。
     * Summary: Agent 使用自身 DID 签名查询已提交的 AAP 授权状态；仅允许查询归属自己的授权，用于等待 KYA 页面确认后继续调用服务。</p>
     */
    public QueryKyaAapstatusResponse queryKyaAapstatusEx(QueryKyaAapstatusRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.aapstatus.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryKyaAapstatusResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人二要素核验
     * Summary: 个人二要素核验</p>
     */
    public TwoKyaRealpersonv2Response twoKyaRealpersonv2(TwoKyaRealpersonv2Request request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.twoKyaRealpersonv2Ex(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人二要素核验
     * Summary: 个人二要素核验</p>
     */
    public TwoKyaRealpersonv2Response twoKyaRealpersonv2Ex(TwoKyaRealpersonv2Request request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realpersonv2.two", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new TwoKyaRealpersonv2Response());
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人四要素核验
     * Summary: 个人四要素核验</p>
     */
    public FourKyaRealpersonv2Response fourKyaRealpersonv2(FourKyaRealpersonv2Request request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.fourKyaRealpersonv2Ex(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人四要素核验
     * Summary: 个人四要素核验</p>
     */
    public FourKyaRealpersonv2Response fourKyaRealpersonv2Ex(FourKyaRealpersonv2Request request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realpersonv2.four", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FourKyaRealpersonv2Response());
    }

    /**
     * <b>description</b> :
     * <p>Description: 企业二要素核验
     * Summary: 企业二要素核验</p>
     */
    public TwoKyaRealenterprisev2Response twoKyaRealenterprisev2(TwoKyaRealenterprisev2Request request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.twoKyaRealenterprisev2Ex(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 企业二要素核验
     * Summary: 企业二要素核验</p>
     */
    public TwoKyaRealenterprisev2Response twoKyaRealenterprisev2Ex(TwoKyaRealenterprisev2Request request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realenterprisev2.two", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new TwoKyaRealenterprisev2Response());
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人三要素核验
     * Summary: 个人三要素核验</p>
     */
    public ThreeKyaRealpersonv2Response threeKyaRealpersonv2(ThreeKyaRealpersonv2Request request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.threeKyaRealpersonv2Ex(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 个人三要素核验
     * Summary: 个人三要素核验</p>
     */
    public ThreeKyaRealpersonv2Response threeKyaRealpersonv2Ex(ThreeKyaRealpersonv2Request request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realpersonv2.three", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ThreeKyaRealpersonv2Response());
    }

    /**
     * <b>description</b> :
     * <p>Description: 企业三要素核验
     * Summary: 企业三要素核验</p>
     */
    public ThreeKyaRealenterprisev2Response threeKyaRealenterprisev2(ThreeKyaRealenterprisev2Request request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.threeKyaRealenterprisev2Ex(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 企业三要素核验
     * Summary: 企业三要素核验</p>
     */
    public ThreeKyaRealenterprisev2Response threeKyaRealenterprisev2Ex(ThreeKyaRealenterprisev2Request request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realenterprisev2.three", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ThreeKyaRealenterprisev2Response());
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付宝小程序个人刷脸发起
     * Summary: 支付宝小程序个人刷脸发起</p>
     */
    public FacestartKyaRealpersonv2Response facestartKyaRealpersonv2(FacestartKyaRealpersonv2Request request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.facestartKyaRealpersonv2Ex(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付宝小程序个人刷脸发起
     * Summary: 支付宝小程序个人刷脸发起</p>
     */
    public FacestartKyaRealpersonv2Response facestartKyaRealpersonv2Ex(FacestartKyaRealpersonv2Request request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realpersonv2.facestart", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FacestartKyaRealpersonv2Response());
    }

    /**
     * <b>description</b> :
     * <p>Description: 企业四要素核验
     * Summary: 企业四要素核验</p>
     */
    public FourKyaRealenterprisev2Response fourKyaRealenterprisev2(FourKyaRealenterprisev2Request request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.fourKyaRealenterprisev2Ex(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 企业四要素核验
     * Summary: 企业四要素核验</p>
     */
    public FourKyaRealenterprisev2Response fourKyaRealenterprisev2Ex(FourKyaRealenterprisev2Request request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realenterprisev2.four", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FourKyaRealenterprisev2Response());
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付宝小程序个人刷脸查询
     * Summary: 支付宝小程序个人刷脸查询</p>
     */
    public FacequeryKyaRealpersonv2Response facequeryKyaRealpersonv2(FacequeryKyaRealpersonv2Request request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.facequeryKyaRealpersonv2Ex(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付宝小程序个人刷脸查询
     * Summary: 支付宝小程序个人刷脸查询</p>
     */
    public FacequeryKyaRealpersonv2Response facequeryKyaRealpersonv2Ex(FacequeryKyaRealpersonv2Request request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.realpersonv2.facequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FacequeryKyaRealpersonv2Response());
    }

    /**
     * <b>description</b> :
     * <p>Description: Agent 身份语义检索
     * Summary: Agent 身份语义检索</p>
     */
    public SearchKyaAgentv2Response searchKyaAgentv2(SearchKyaAgentv2Request request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.searchKyaAgentv2Ex(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: Agent 身份语义检索
     * Summary: Agent 身份语义检索</p>
     */
    public SearchKyaAgentv2Response searchKyaAgentv2Ex(SearchKyaAgentv2Request request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.agentv2.search", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SearchKyaAgentv2Response());
    }

    /**
     * <b>description</b> :
     * <p>Description: 服务目录检索
     * Summary: 服务目录检索</p>
     */
    public SearchKyaServicev2Response searchKyaServicev2(SearchKyaServicev2Request request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.searchKyaServicev2Ex(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 服务目录检索
     * Summary: 服务目录检索</p>
     */
    public SearchKyaServicev2Response searchKyaServicev2Ex(SearchKyaServicev2Request request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.kya.servicev2.search", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SearchKyaServicev2Response());
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据产品上报元信息定义
     * Summary: 数据产品上报元信息定义</p>
     */
    public PublishDataProductcatalogResponse publishDataProductcatalog(PublishDataProductcatalogRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.publishDataProductcatalogEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据产品上报元信息定义
     * Summary: 数据产品上报元信息定义</p>
     */
    public PublishDataProductcatalogResponse publishDataProductcatalogEx(PublishDataProductcatalogRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.data.productcatalog.publish", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PublishDataProductcatalogResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据资源上报元信息定义
     * Summary: 数据资源上报元信息定义</p>
     */
    public PublishDataResourcecatalogResponse publishDataResourcecatalog(PublishDataResourcecatalogRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.publishDataResourcecatalogEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据资源上报元信息定义
     * Summary: 数据资源上报元信息定义</p>
     */
    public PublishDataResourcecatalogResponse publishDataResourcecatalogEx(PublishDataResourcecatalogRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.data.resourcecatalog.publish", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PublishDataResourcecatalogResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据目录获取上传oss链接
     * Summary: 数据目录获取上传oss链接</p>
     */
    public GetDataOssurlResponse getDataOssurl(GetDataOssurlRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDataOssurlEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 数据目录获取上传oss链接
     * Summary: 数据目录获取上传oss链接</p>
     */
    public GetDataOssurlResponse getDataOssurlEx(GetDataOssurlRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antchain.das.data.ossurl.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDataOssurlResponse());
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
