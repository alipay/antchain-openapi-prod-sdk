// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.bot;

import com.aliyun.tea.*;
import com.aliyun.tea.interceptor.InterceptorChain;
import com.aliyun.tea.interceptor.RuntimeOptionsInterceptor;
import com.aliyun.tea.interceptor.RequestInterceptor;
import com.aliyun.tea.interceptor.ResponseInterceptor;
import com.antgroup.antchain.openapi.bot.models.*;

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
                    new TeaPair("sdk_version", "1.23.5"),
                    new TeaPair("_prod_code", "BOT"),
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
     * <p>Description: acec提供的SPI服务开通接口
     * Summary: acec提供的SPI服务开通接口</p>
     */
    public OpenAcecContractResponse openAcecContract(OpenAcecContractRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.openAcecContractEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: acec提供的SPI服务开通接口
     * Summary: acec提供的SPI服务开通接口</p>
     */
    public OpenAcecContractResponse openAcecContractEx(OpenAcecContractRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.acec.contract.open", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OpenAcecContractResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: AI服务组提供的SPI服务停止接口
     * Summary: acec提供的SPI服务停止接口</p>
     */
    public StopAcecContractResponse stopAcecContract(StopAcecContractRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.stopAcecContractEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: AI服务组提供的SPI服务停止接口
     * Summary: acec提供的SPI服务停止接口</p>
     */
    public StopAcecContractResponse stopAcecContractEx(StopAcecContractRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.acec.contract.stop", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StopAcecContractResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: acec提供的SPI服务复入接口
     * Summary: acec提供的SPI服务复入接口</p>
     */
    public ResumeAcecContractResponse resumeAcecContract(ResumeAcecContractRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.resumeAcecContractEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: acec提供的SPI服务复入接口
     * Summary: acec提供的SPI服务复入接口</p>
     */
    public ResumeAcecContractResponse resumeAcecContractEx(ResumeAcecContractRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.acec.contract.resume", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ResumeAcecContractResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 租赁智能中心实人认证创建服务
     * Summary: 租赁智能中心实人认证创建服务</p>
     */
    public CreateLeaseRealpersonResponse createLeaseRealperson(CreateLeaseRealpersonRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createLeaseRealpersonEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 租赁智能中心实人认证创建服务
     * Summary: 租赁智能中心实人认证创建服务</p>
     */
    public CreateLeaseRealpersonResponse createLeaseRealpersonEx(CreateLeaseRealpersonRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.lease.realperson.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateLeaseRealpersonResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 租赁智能中心实人认证查询服务
     * Summary: 租赁智能中心实人认证查询服务</p>
     */
    public QueryLeaseRealpersonResponse queryLeaseRealperson(QueryLeaseRealpersonRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryLeaseRealpersonEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 租赁智能中心实人认证查询服务
     * Summary: 租赁智能中心实人认证查询服务</p>
     */
    public QueryLeaseRealpersonResponse queryLeaseRealpersonEx(QueryLeaseRealpersonRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.lease.realperson.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryLeaseRealpersonResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 租赁智能中心风控查询服务
     * Summary: 租赁智能中心风控查询服务</p>
     */
    public QueryLeaseRiskResponse queryLeaseRisk(QueryLeaseRiskRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryLeaseRiskEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 租赁智能中心风控查询服务
     * Summary: 租赁智能中心风控查询服务</p>
     */
    public QueryLeaseRiskResponse queryLeaseRiskEx(QueryLeaseRiskRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.lease.risk.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryLeaseRiskResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能取数通用接口
     * Summary: 智能取数通用接口</p>
     */
    public ExecAiotdatalinkInterfaceResponse execAiotdatalinkInterface(ExecAiotdatalinkInterfaceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAiotdatalinkInterfaceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能取数通用接口
     * Summary: 智能取数通用接口</p>
     */
    public ExecAiotdatalinkInterfaceResponse execAiotdatalinkInterfaceEx(ExecAiotdatalinkInterfaceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiotdatalink.interface.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAiotdatalinkInterfaceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 蚂小财签约状态查询，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp</a>
     * Summary: 蚂小财签约状态查询，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp</a></p>
     */
    public QuerycontractAiotdatalinkAntfinanceassistantResponse querycontractAiotdatalinkAntfinanceassistant(QuerycontractAiotdatalinkAntfinanceassistantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.querycontractAiotdatalinkAntfinanceassistantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 蚂小财签约状态查询，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp</a>
     * Summary: 蚂小财签约状态查询，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp</a></p>
     */
    public QuerycontractAiotdatalinkAntfinanceassistantResponse querycontractAiotdatalinkAntfinanceassistantEx(QuerycontractAiotdatalinkAntfinanceassistantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiotdatalink.antfinanceassistant.querycontract", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QuerycontractAiotdatalinkAntfinanceassistantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 蚂小财签约，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4</a>
     * Summary: 蚂小财签约，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4</a></p>
     */
    public SigncontractAiotdatalinkAntfinanceassistantResponse signcontractAiotdatalinkAntfinanceassistant(SigncontractAiotdatalinkAntfinanceassistantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.signcontractAiotdatalinkAntfinanceassistantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 蚂小财签约，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4</a>
     * Summary: 蚂小财签约，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4</a></p>
     */
    public SigncontractAiotdatalinkAntfinanceassistantResponse signcontractAiotdatalinkAntfinanceassistantEx(SigncontractAiotdatalinkAntfinanceassistantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiotdatalink.antfinanceassistant.signcontract", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SigncontractAiotdatalinkAntfinanceassistantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 蚂小财对话，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S</a>
     * Summary: 蚂小财对话，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S</a></p>
     */
    public ChatAiotdatalinkAntfinanceassistantResponse chatAiotdatalinkAntfinanceassistant(ChatAiotdatalinkAntfinanceassistantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.chatAiotdatalinkAntfinanceassistantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 蚂小财对话，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S</a>
     * Summary: 蚂小财对话，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S</a></p>
     */
    public ChatAiotdatalinkAntfinanceassistantResponse chatAiotdatalinkAntfinanceassistantEx(ChatAiotdatalinkAntfinanceassistantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiotdatalink.antfinanceassistant.chat", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ChatAiotdatalinkAntfinanceassistantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 蚂小财对话流式接口，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S</a>
     * Summary: 蚂小财对话流式接口，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S</a></p>
     */
    public StreamchatAiotdatalinkAntfinanceassistantResponse streamchatAiotdatalinkAntfinanceassistant(StreamchatAiotdatalinkAntfinanceassistantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.streamchatAiotdatalinkAntfinanceassistantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 蚂小财对话流式接口，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S</a>
     * Summary: 蚂小财对话流式接口，参考RPC接口文档：<a href="https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S">https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S</a></p>
     */
    public StreamchatAiotdatalinkAntfinanceassistantResponse streamchatAiotdatalinkAntfinanceassistantEx(StreamchatAiotdatalinkAntfinanceassistantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiotdatalink.antfinanceassistant.streamchat", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StreamchatAiotdatalinkAntfinanceassistantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能问数sse接口
     * Summary: 智能问数sse接口</p>
     */
    public QueryAiotdatalinkAskdataResponse queryAiotdatalinkAskdata(QueryAiotdatalinkAskdataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAiotdatalinkAskdataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能问数sse接口
     * Summary: 智能问数sse接口</p>
     */
    public QueryAiotdatalinkAskdataResponse queryAiotdatalinkAskdataEx(QueryAiotdatalinkAskdataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiotdatalink.askdata.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAiotdatalinkAskdataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能问数chat 接口
     * Summary: 智能问数chat 接口</p>
     */
    public ChatAiotdatalinkAskdataResponse chatAiotdatalinkAskdata(ChatAiotdatalinkAskdataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.chatAiotdatalinkAskdataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能问数chat 接口
     * Summary: 智能问数chat 接口</p>
     */
    public ChatAiotdatalinkAskdataResponse chatAiotdatalinkAskdataEx(ChatAiotdatalinkAskdataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiotdatalink.askdata.chat", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ChatAiotdatalinkAskdataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-创建用户通行证
     * Summary: aiot-创建用户通行证</p>
     */
    public CreateXrUserticketResponse createXrUserticket(CreateXrUserticketRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createXrUserticketEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-创建用户通行证
     * Summary: aiot-创建用户通行证</p>
     */
    public CreateXrUserticketResponse createXrUserticketEx(CreateXrUserticketRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.userticket.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateXrUserticketResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-获取通行证资源池列表
     * Summary: aiot-获取通行证资源池列表</p>
     */
    public ListXrXrticketpoolResponse listXrXrticketpool(ListXrXrticketpoolRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listXrXrticketpoolEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-获取通行证资源池列表
     * Summary: aiot-获取通行证资源池列表</p>
     */
    public ListXrXrticketpoolResponse listXrXrticketpoolEx(ListXrXrticketpoolRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.xrticketpool.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListXrXrticketpoolResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-分页查询用户通行证
     * Summary: aiot-分页查询用户通行证</p>
     */
    public PagequeryXrUserticketResponse pagequeryXrUserticket(PagequeryXrUserticketRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryXrUserticketEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-分页查询用户通行证
     * Summary: aiot-分页查询用户通行证</p>
     */
    public PagequeryXrUserticketResponse pagequeryXrUserticketEx(PagequeryXrUserticketRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.userticket.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryXrUserticketResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-查询用户通行证
     * Summary: aiot-查询用户通行证</p>
     */
    public GetXrUserticketResponse getXrUserticket(GetXrUserticketRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getXrUserticketEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-查询用户通行证
     * Summary: aiot-查询用户通行证</p>
     */
    public GetXrUserticketResponse getXrUserticketEx(GetXrUserticketRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.userticket.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetXrUserticketResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-核销用户通行证
     * Summary: aiot-核销用户通行证</p>
     */
    public OperateXrUserticketResponse operateXrUserticket(OperateXrUserticketRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateXrUserticketEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-核销用户通行证
     * Summary: aiot-核销用户通行证</p>
     */
    public OperateXrUserticketResponse operateXrUserticketEx(OperateXrUserticketRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.userticket.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateXrUserticketResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-获取资源列表
     * Summary: aiot-获取资源列表</p>
     */
    public ListXrResourceResponse listXrResource(ListXrResourceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listXrResourceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-获取资源列表
     * Summary: aiot-获取资源列表</p>
     */
    public ListXrResourceResponse listXrResourceEx(ListXrResourceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.resource.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListXrResourceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-核销实例分页查询
     * Summary: aiot-核销实例分页查询</p>
     */
    public PagequeryXrXrverificationmodelResponse pagequeryXrXrverificationmodel(PagequeryXrXrverificationmodelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryXrXrverificationmodelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-核销实例分页查询
     * Summary: aiot-核销实例分页查询</p>
     */
    public PagequeryXrXrverificationmodelResponse pagequeryXrXrverificationmodelEx(PagequeryXrXrverificationmodelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.xrverificationmodel.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryXrXrverificationmodelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-客户对应设备分页查询
     * Summary: aiot-客户对应设备分页查询</p>
     */
    public PagequeryXrCustomerdeviceResponse pagequeryXrCustomerdevice(PagequeryXrCustomerdeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryXrCustomerdeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-客户对应设备分页查询
     * Summary: aiot-客户对应设备分页查询</p>
     */
    public PagequeryXrCustomerdeviceResponse pagequeryXrCustomerdeviceEx(PagequeryXrCustomerdeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.customerdevice.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryXrCustomerdeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-xr通行证创建
     * Summary: aiot-xr通行证创建</p>
     */
    public CreateXrXrticketpoolResponse createXrXrticketpool(CreateXrXrticketpoolRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createXrXrticketpoolEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-xr通行证创建
     * Summary: aiot-xr通行证创建</p>
     */
    public CreateXrXrticketpoolResponse createXrXrticketpoolEx(CreateXrXrticketpoolRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.xrticketpool.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateXrXrticketpoolResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-xr通行证修改
     * Summary: aiot-xr通行证修改</p>
     */
    public UpdateXrXrticketpoolResponse updateXrXrticketpool(UpdateXrXrticketpoolRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateXrXrticketpoolEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-xr通行证修改
     * Summary: aiot-xr通行证修改</p>
     */
    public UpdateXrXrticketpoolResponse updateXrXrticketpoolEx(UpdateXrXrticketpoolRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.xrticketpool.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateXrXrticketpoolResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-xr通行证分页查询
     * Summary: aiot-xr通行证分页查询</p>
     */
    public PagequeryXrXrticketpoolResponse pagequeryXrXrticketpool(PagequeryXrXrticketpoolRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryXrXrticketpoolEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-xr通行证分页查询
     * Summary: aiot-xr通行证分页查询</p>
     */
    public PagequeryXrXrticketpoolResponse pagequeryXrXrticketpoolEx(PagequeryXrXrticketpoolRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.xrticketpool.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryXrXrticketpoolResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-同步设备屏幕状态
     * Summary: aiot-同步设备屏幕状态</p>
     */
    public SyncDeviceScreenstatusResponse syncDeviceScreenstatus(SyncDeviceScreenstatusRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.syncDeviceScreenstatusEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-同步设备屏幕状态
     * Summary: aiot-同步设备屏幕状态</p>
     */
    public SyncDeviceScreenstatusResponse syncDeviceScreenstatusEx(SyncDeviceScreenstatusRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.screenstatus.sync", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SyncDeviceScreenstatusResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: xr通行证批量创建
     * Summary: xr通行证批量创建</p>
     */
    public BatchcreateXrXrticketpoolResponse batchcreateXrXrticketpool(BatchcreateXrXrticketpoolRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.batchcreateXrXrticketpoolEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: xr通行证批量创建
     * Summary: xr通行证批量创建</p>
     */
    public BatchcreateXrXrticketpoolResponse batchcreateXrXrticketpoolEx(BatchcreateXrXrticketpoolRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.xrticketpool.batchcreate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new BatchcreateXrXrticketpoolResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-获取资源实例列表
     * Summary: aiot-获取资源实例列表</p>
     */
    public ListXrXrverificationmodelinstanceResponse listXrXrverificationmodelinstance(ListXrXrverificationmodelinstanceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listXrXrverificationmodelinstanceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-获取资源实例列表
     * Summary: aiot-获取资源实例列表</p>
     */
    public ListXrXrverificationmodelinstanceResponse listXrXrverificationmodelinstanceEx(ListXrXrverificationmodelinstanceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.xrverificationmodelinstance.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListXrXrverificationmodelinstanceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-xr通行证详情查询
     * Summary: aiot-xr通行证详情查询</p>
     */
    public DetailXrXrticketpoolResponse detailXrXrticketpool(DetailXrXrticketpoolRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailXrXrticketpoolEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiot-xr通行证详情查询
     * Summary: aiot-xr通行证详情查询</p>
     */
    public DetailXrXrticketpoolResponse detailXrXrticketpoolEx(DetailXrXrticketpoolRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.xr.xrticketpool.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailXrXrticketpoolResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiotnextbs-openApi操作
     * Summary: aiotnextbs-openApi操作</p>
     */
    public OperateAiotnextbsOpenapiResponse operateAiotnextbsOpenapi(OperateAiotnextbsOpenapiRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateAiotnextbsOpenapiEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiotnextbs-openApi操作
     * Summary: aiotnextbs-openApi操作</p>
     */
    public OperateAiotnextbsOpenapiResponse operateAiotnextbsOpenapiEx(OperateAiotnextbsOpenapiRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiotnextbs.openapi.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateAiotnextbsOpenapiResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: aiotnext-节能项目设置照明模式
     * Summary: aiotnext-节能项目设置照明模式</p>
     */
    public SetEnergyprojectLightmodeResponse setEnergyprojectLightmode(SetEnergyprojectLightmodeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.setEnergyprojectLightmodeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: aiotnext-节能项目设置照明模式
     * Summary: aiotnext-节能项目设置照明模式</p>
     */
    public SetEnergyprojectLightmodeResponse setEnergyprojectLightmodeEx(SetEnergyprojectLightmodeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.energyproject.lightmode.set", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SetEnergyprojectLightmodeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 私有化配置推送回告API 
     * Summary: 私有化配置推送回告API </p>
     */
    public FinishTraceConfigResponse finishTraceConfig(FinishTraceConfigRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.finishTraceConfigEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 私有化配置推送回告API 
     * Summary: 私有化配置推送回告API </p>
     */
    public FinishTraceConfigResponse finishTraceConfigEx(FinishTraceConfigRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.trace.config.finish", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FinishTraceConfigResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: BAI提供的OCR服务接口
     * Summary: BAI提供的OCR服务</p>
     */
    public QueryBaiOcrResponse queryBaiOcr(QueryBaiOcrRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryBaiOcrEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: BAI提供的OCR服务接口
     * Summary: BAI提供的OCR服务</p>
     */
    public QueryBaiOcrResponse queryBaiOcrEx(QueryBaiOcrRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.bai.ocr.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryBaiOcrResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: AI二维码验真
     * Summary: AI二维码验真</p>
     */
    public QueryAiidentificationQrcodeResponse queryAiidentificationQrcode(QueryAiidentificationQrcodeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAiidentificationQrcodeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: AI二维码验真
     * Summary: AI二维码验真</p>
     */
    public QueryAiidentificationQrcodeResponse queryAiidentificationQrcodeEx(QueryAiidentificationQrcodeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "blockchain.bot.aiidentification.qrcode.query"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                QueryAiidentificationQrcodeResponse queryAiidentificationQrcodeResponse = QueryAiidentificationQrcodeResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return queryAiidentificationQrcodeResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiidentification.qrcode.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAiidentificationQrcodeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: AI商品鉴定
     * Summary: AI商品鉴定</p>
     */
    public QueryAiidentificationGoodsResponse queryAiidentificationGoods(QueryAiidentificationGoodsRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAiidentificationGoodsEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: AI商品鉴定
     * Summary: AI商品鉴定</p>
     */
    public QueryAiidentificationGoodsResponse queryAiidentificationGoodsEx(QueryAiidentificationGoodsRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiidentification.goods.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAiidentificationGoodsResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 商品鉴定点图片检测
     * Summary: 商品鉴定点图片检测</p>
     */
    public CheckAiidentificationGoodspointResponse checkAiidentificationGoodspoint(CheckAiidentificationGoodspointRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.checkAiidentificationGoodspointEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 商品鉴定点图片检测
     * Summary: 商品鉴定点图片检测</p>
     */
    public CheckAiidentificationGoodspointResponse checkAiidentificationGoodspointEx(CheckAiidentificationGoodspointRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiidentification.goodspoint.check", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CheckAiidentificationGoodspointResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 溯源码比对服务
     * Summary: AI溯源码验真</p>
     */
    public CheckAiidentificationQrcodeResponse checkAiidentificationQrcode(CheckAiidentificationQrcodeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.checkAiidentificationQrcodeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 溯源码比对服务
     * Summary: AI溯源码验真</p>
     */
    public CheckAiidentificationQrcodeResponse checkAiidentificationQrcodeEx(CheckAiidentificationQrcodeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiidentification.qrcode.check", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CheckAiidentificationQrcodeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 用于生成溯源防伪码
     * Summary: 溯源防伪码生成接口</p>
     */
    public CreateAiidentificationQrcodeResponse createAiidentificationQrcode(CreateAiidentificationQrcodeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createAiidentificationQrcodeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 用于生成溯源防伪码
     * Summary: 溯源防伪码生成接口</p>
     */
    public CreateAiidentificationQrcodeResponse createAiidentificationQrcodeEx(CreateAiidentificationQrcodeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiidentification.qrcode.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateAiidentificationQrcodeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: B端二维码质检
     * Summary: B端二维码质检</p>
     */
    public VerifyAiidentificationQrcodeResponse verifyAiidentificationQrcode(VerifyAiidentificationQrcodeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyAiidentificationQrcodeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: B端二维码质检
     * Summary: B端二维码质检</p>
     */
    public VerifyAiidentificationQrcodeResponse verifyAiidentificationQrcodeEx(VerifyAiidentificationQrcodeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiidentification.qrcode.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyAiidentificationQrcodeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 商品鉴定
     * Summary: 商品鉴定</p>
     */
    public QueryAiidentificationGoodspointResponse queryAiidentificationGoodspoint(QueryAiidentificationGoodspointRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAiidentificationGoodspointEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 商品鉴定
     * Summary: 商品鉴定</p>
     */
    public QueryAiidentificationGoodspointResponse queryAiidentificationGoodspointEx(QueryAiidentificationGoodspointRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiidentification.goodspoint.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAiidentificationGoodspointResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: AI商品数字指纹注册
     * Summary: AI数字指纹注册</p>
     */
    public RegisterAiidentificationGoodsdigitalfingerprintResponse registerAiidentificationGoodsdigitalfingerprint(RegisterAiidentificationGoodsdigitalfingerprintRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.registerAiidentificationGoodsdigitalfingerprintEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: AI商品数字指纹注册
     * Summary: AI数字指纹注册</p>
     */
    public RegisterAiidentificationGoodsdigitalfingerprintResponse registerAiidentificationGoodsdigitalfingerprintEx(RegisterAiidentificationGoodsdigitalfingerprintRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiidentification.goodsdigitalfingerprint.register", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RegisterAiidentificationGoodsdigitalfingerprintResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: AI商品数字指纹鉴定
     * Summary: AI商品数字指纹鉴定</p>
     */
    public CheckAiidentificationGoodsdigitalfingerprintResponse checkAiidentificationGoodsdigitalfingerprint(CheckAiidentificationGoodsdigitalfingerprintRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.checkAiidentificationGoodsdigitalfingerprintEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: AI商品数字指纹鉴定
     * Summary: AI商品数字指纹鉴定</p>
     */
    public CheckAiidentificationGoodsdigitalfingerprintResponse checkAiidentificationGoodsdigitalfingerprintEx(CheckAiidentificationGoodsdigitalfingerprintRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiidentification.goodsdigitalfingerprint.check", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CheckAiidentificationGoodsdigitalfingerprintResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 识别票据上的二维码
     * Summary: AI二维码识别</p>
     */
    public GetAiidentificationQrcodeResponse getAiidentificationQrcode(GetAiidentificationQrcodeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getAiidentificationQrcodeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 识别票据上的二维码
     * Summary: AI二维码识别</p>
     */
    public GetAiidentificationQrcodeResponse getAiidentificationQrcodeEx(GetAiidentificationQrcodeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aiidentification.qrcode.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetAiidentificationQrcodeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体流式对话接口
     * Summary: 智能体流式对话接口</p>
     */
    public StartAgentChatResponse startAgentChat(StartAgentChatRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.startAgentChatEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体流式对话接口
     * Summary: 智能体流式对话接口</p>
     */
    public StartAgentChatResponse startAgentChatEx(StartAgentChatRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.agent.chat.start", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StartAgentChatResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: mcp token生成
     * Summary: mcp token生成</p>
     */
    public GenerateMcpTokenResponse generateMcpToken(GenerateMcpTokenRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.generateMcpTokenEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: mcp token生成
     * Summary: mcp token生成</p>
     */
    public GenerateMcpTokenResponse generateMcpTokenEx(GenerateMcpTokenRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.mcp.token.generate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GenerateMcpTokenResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取智能体信息
     * Summary: 获取智能体信息</p>
     */
    public QueryIoaAgentResponse queryIoaAgent(QueryIoaAgentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIoaAgentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取智能体信息
     * Summary: 获取智能体信息</p>
     */
    public QueryIoaAgentResponse queryIoaAgentEx(QueryIoaAgentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.ioa.agent.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIoaAgentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新智能体信息
     * Summary: 更新智能体信息</p>
     */
    public SaveIoaAgentResponse saveIoaAgent(SaveIoaAgentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.saveIoaAgentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新智能体信息
     * Summary: 更新智能体信息</p>
     */
    public SaveIoaAgentResponse saveIoaAgentEx(SaveIoaAgentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.ioa.agent.save", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SaveIoaAgentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询用户可选的模板列表详情
     * Summary: 查询用户可选的模板列表详情</p>
     */
    public QueryIoaTemplatesResponse queryIoaTemplates(QueryIoaTemplatesRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIoaTemplatesEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询用户可选的模板列表详情
     * Summary: 查询用户可选的模板列表详情</p>
     */
    public QueryIoaTemplatesResponse queryIoaTemplatesEx(QueryIoaTemplatesRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.ioa.templates.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIoaTemplatesResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询聊天记录
     * Summary: 查询聊天记录</p>
     */
    public QueryAgentchatHistoryResponse queryAgentchatHistory(QueryAgentchatHistoryRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAgentchatHistoryEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询聊天记录
     * Summary: 查询聊天记录</p>
     */
    public QueryAgentchatHistoryResponse queryAgentchatHistoryEx(QueryAgentchatHistoryRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.agentchat.history.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAgentchatHistoryResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询 Session 列表
     * Summary: 查询 Session 列表</p>
     */
    public QueryAgentSessionsResponse queryAgentSessions(QueryAgentSessionsRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAgentSessionsEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询 Session 列表
     * Summary: 查询 Session 列表</p>
     */
    public QueryAgentSessionsResponse queryAgentSessionsEx(QueryAgentSessionsRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.agent.sessions.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAgentSessionsResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询ai设备可用状态
     * Summary: 查询ai设备可用状态</p>
     */
    public QueryIotagentAideviceResponse queryIotagentAidevice(QueryIotagentAideviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotagentAideviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询ai设备可用状态
     * Summary: 查询ai设备可用状态</p>
     */
    public QueryIotagentAideviceResponse queryIotagentAideviceEx(QueryIotagentAideviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.aidevice.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotagentAideviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询物模型上报数据时间范围
     * Summary: 查询物模型上报数据时间范围</p>
     */
    public QueryIotagentThingmodelrangeResponse queryIotagentThingmodelrange(QueryIotagentThingmodelrangeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotagentThingmodelrangeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询物模型上报数据时间范围
     * Summary: 查询物模型上报数据时间范围</p>
     */
    public QueryIotagentThingmodelrangeResponse queryIotagentThingmodelrangeEx(QueryIotagentThingmodelrangeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.thingmodelrange.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotagentThingmodelrangeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询物模型上报数据
     * Summary: 查询物模型上报数据</p>
     */
    public QueryIotagentThingmodeldataResponse queryIotagentThingmodeldata(QueryIotagentThingmodeldataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotagentThingmodeldataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询物模型上报数据
     * Summary: 查询物模型上报数据</p>
     */
    public QueryIotagentThingmodeldataResponse queryIotagentThingmodeldataEx(QueryIotagentThingmodeldataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.thingmodeldata.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotagentThingmodeldataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT智能体插件签约URL获取接口
     * Summary: IoT智能体插件签约URL获取接口</p>
     */
    public GetsignurlIotagentPlugincontractResponse getsignurlIotagentPlugincontract(GetsignurlIotagentPlugincontractRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getsignurlIotagentPlugincontractEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT智能体插件签约URL获取接口
     * Summary: IoT智能体插件签约URL获取接口</p>
     */
    public GetsignurlIotagentPlugincontractResponse getsignurlIotagentPlugincontractEx(GetsignurlIotagentPlugincontractRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.plugincontract.getsignurl", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetsignurlIotagentPlugincontractResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT智能体插件签约查询接口
     * Summary: IoT智能体插件签约查询接口</p>
     */
    public QueryIotagentPlugincontractResponse queryIotagentPlugincontract(QueryIotagentPlugincontractRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotagentPlugincontractEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT智能体插件签约查询接口
     * Summary: IoT智能体插件签约查询接口</p>
     */
    public QueryIotagentPlugincontractResponse queryIotagentPlugincontractEx(QueryIotagentPlugincontractRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.plugincontract.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotagentPlugincontractResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据tenant获取tenant下的userId
     * Summary: 根据tenant获取tenant下的userId</p>
     */
    public QueryIotagentUseridResponse queryIotagentUserid(QueryIotagentUseridRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotagentUseridEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据tenant获取tenant下的userId
     * Summary: 根据tenant获取tenant下的userId</p>
     */
    public QueryIotagentUseridResponse queryIotagentUseridEx(QueryIotagentUseridRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.userid.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotagentUseridResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据tenant获取featureId
     * Summary: 根据tenant获取featureId</p>
     */
    public QueryIotagentFeatureResponse queryIotagentFeature(QueryIotagentFeatureRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotagentFeatureEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据tenant获取featureId
     * Summary: 根据tenant获取featureId</p>
     */
    public QueryIotagentFeatureResponse queryIotagentFeatureEx(QueryIotagentFeatureRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.feature.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotagentFeatureResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体创建
     * Summary: 智能体创建</p>
     */
    public CreateIotagentAgentResponse createIotagentAgent(CreateIotagentAgentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createIotagentAgentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体创建
     * Summary: 智能体创建</p>
     */
    public CreateIotagentAgentResponse createIotagentAgentEx(CreateIotagentAgentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.agent.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateIotagentAgentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体更新
     * Summary: 智能体更新</p>
     */
    public UpdateIotagentAgentResponse updateIotagentAgent(UpdateIotagentAgentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateIotagentAgentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体更新
     * Summary: 智能体更新</p>
     */
    public UpdateIotagentAgentResponse updateIotagentAgentEx(UpdateIotagentAgentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.agent.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateIotagentAgentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体删除
     * Summary: 智能体删除</p>
     */
    public DeleteIotagentAgentResponse deleteIotagentAgent(DeleteIotagentAgentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteIotagentAgentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体删除
     * Summary: 智能体删除</p>
     */
    public DeleteIotagentAgentResponse deleteIotagentAgentEx(DeleteIotagentAgentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.agent.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteIotagentAgentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体列表
     * Summary: 智能体列表</p>
     */
    public ListIotagentAgentResponse listIotagentAgent(ListIotagentAgentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotagentAgentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体列表
     * Summary: 智能体列表</p>
     */
    public ListIotagentAgentResponse listIotagentAgentEx(ListIotagentAgentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.agent.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotagentAgentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体团队创建
     * Summary: 智能体团队创建</p>
     */
    public CreateIotagentAgentteamResponse createIotagentAgentteam(CreateIotagentAgentteamRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createIotagentAgentteamEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体团队创建
     * Summary: 智能体团队创建</p>
     */
    public CreateIotagentAgentteamResponse createIotagentAgentteamEx(CreateIotagentAgentteamRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.agentteam.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateIotagentAgentteamResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体团队编辑
     * Summary: 智能体团队编辑</p>
     */
    public UpdateIotagentAgentteamResponse updateIotagentAgentteam(UpdateIotagentAgentteamRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateIotagentAgentteamEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体团队编辑
     * Summary: 智能体团队编辑</p>
     */
    public UpdateIotagentAgentteamResponse updateIotagentAgentteamEx(UpdateIotagentAgentteamRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.agentteam.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateIotagentAgentteamResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体详情
     * Summary: 智能体详情</p>
     */
    public DetailIotagentAgentResponse detailIotagentAgent(DetailIotagentAgentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailIotagentAgentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体详情
     * Summary: 智能体详情</p>
     */
    public DetailIotagentAgentResponse detailIotagentAgentEx(DetailIotagentAgentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.agent.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailIotagentAgentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: session创建
     * Summary: session创建</p>
     */
    public CreateIotagentSessionResponse createIotagentSession(CreateIotagentSessionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createIotagentSessionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: session创建
     * Summary: session创建</p>
     */
    public CreateIotagentSessionResponse createIotagentSessionEx(CreateIotagentSessionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateIotagentSessionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: seesion名字修改
     * Summary: seesion名字修改</p>
     */
    public RenameIotagentSessionResponse renameIotagentSession(RenameIotagentSessionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.renameIotagentSessionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: seesion名字修改
     * Summary: seesion名字修改</p>
     */
    public RenameIotagentSessionResponse renameIotagentSessionEx(RenameIotagentSessionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.rename", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RenameIotagentSessionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: session删除
     * Summary: session删除</p>
     */
    public DeleteIotagentSessionResponse deleteIotagentSession(DeleteIotagentSessionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteIotagentSessionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: session删除
     * Summary: session删除</p>
     */
    public DeleteIotagentSessionResponse deleteIotagentSessionEx(DeleteIotagentSessionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteIotagentSessionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: session对话历史
     * Summary: session对话历史</p>
     */
    public HistoryIotagentSessionResponse historyIotagentSession(HistoryIotagentSessionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.historyIotagentSessionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: session对话历史
     * Summary: session对话历史</p>
     */
    public HistoryIotagentSessionResponse historyIotagentSessionEx(HistoryIotagentSessionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.history", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new HistoryIotagentSessionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: session 列表
     * Summary: session 列表</p>
     */
    public ListIotagentSessionResponse listIotagentSession(ListIotagentSessionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotagentSessionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: session 列表
     * Summary: session 列表</p>
     */
    public ListIotagentSessionResponse listIotagentSessionEx(ListIotagentSessionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotagentSessionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
     * Summary: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令</p>
     */
    public ChatIotagentSessionResponse chatIotagentSession(ChatIotagentSessionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.chatIotagentSessionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
     * Summary: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令</p>
     */
    public ChatIotagentSessionResponse chatIotagentSessionEx(ChatIotagentSessionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.chat", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ChatIotagentSessionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 会话打断
     * Summary: 会话打断</p>
     */
    public InterruptIotagentSessionResponse interruptIotagentSession(InterruptIotagentSessionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.interruptIotagentSessionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 会话打断
     * Summary: 会话打断</p>
     */
    public InterruptIotagentSessionResponse interruptIotagentSessionEx(InterruptIotagentSessionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.interrupt", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new InterruptIotagentSessionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体消息/指令推送
     * Summary: 智能体消息/指令推送</p>
     */
    public PushIotagentMessageResponse pushIotagentMessage(PushIotagentMessageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushIotagentMessageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体消息/指令推送
     * Summary: 智能体消息/指令推送</p>
     */
    public PushIotagentMessageResponse pushIotagentMessageEx(PushIotagentMessageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.message.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushIotagentMessageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询智能体消息/指令推送状态
     * Summary: 查询智能体消息/指令推送状态</p>
     */
    public QuerypushstatusIotagentMessageResponse querypushstatusIotagentMessage(QuerypushstatusIotagentMessageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.querypushstatusIotagentMessageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询智能体消息/指令推送状态
     * Summary: 查询智能体消息/指令推送状态</p>
     */
    public QuerypushstatusIotagentMessageResponse querypushstatusIotagentMessageEx(QuerypushstatusIotagentMessageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.message.querypushstatus", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QuerypushstatusIotagentMessageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: session下的文件列表
     * Summary: session下的文件列表</p>
     */
    public ListfilesIotagentSessionResponse listfilesIotagentSession(ListfilesIotagentSessionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listfilesIotagentSessionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: session下的文件列表
     * Summary: session下的文件列表</p>
     */
    public ListfilesIotagentSessionResponse listfilesIotagentSessionEx(ListfilesIotagentSessionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.listfiles", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListfilesIotagentSessionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 文件下载
     * Summary: 文件下载</p>
     */
    public FliedownloadIotagentSessionResponse fliedownloadIotagentSession(FliedownloadIotagentSessionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.fliedownloadIotagentSessionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 文件下载
     * Summary: 文件下载</p>
     */
    public FliedownloadIotagentSessionResponse fliedownloadIotagentSessionEx(FliedownloadIotagentSessionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.fliedownload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FliedownloadIotagentSessionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 文件预览
     * Summary: 文件预览</p>
     */
    public FilepreviewIotagentSessionResponse filepreviewIotagentSession(FilepreviewIotagentSessionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.filepreviewIotagentSessionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 文件预览
     * Summary: 文件预览</p>
     */
    public FilepreviewIotagentSessionResponse filepreviewIotagentSessionEx(FilepreviewIotagentSessionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.filepreview", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FilepreviewIotagentSessionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 插件接口
     * Summary: 插件接口</p>
     */
    public PushIotagentAudioscribeResponse pushIotagentAudioscribe(PushIotagentAudioscribeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushIotagentAudioscribeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 插件接口
     * Summary: 插件接口</p>
     */
    public PushIotagentAudioscribeResponse pushIotagentAudioscribeEx(PushIotagentAudioscribeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "blockchain.bot.iotagent.audioscribe.push"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                PushIotagentAudioscribeResponse pushIotagentAudioscribeResponse = PushIotagentAudioscribeResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return pushIotagentAudioscribeResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.audioscribe.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushIotagentAudioscribeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 插件通用HTTP接口
     * Summary: 插件通用HTTP接口</p>
     */
    public ExecIotagentPluginResponse execIotagentPlugin(ExecIotagentPluginRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execIotagentPluginEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 插件通用HTTP接口
     * Summary: 插件通用HTTP接口</p>
     */
    public ExecIotagentPluginResponse execIotagentPluginEx(ExecIotagentPluginRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.plugin.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecIotagentPluginResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 文件上传
     * Summary: 文件上传</p>
     */
    public PushIotagentWorkspaceResponse pushIotagentWorkspace(PushIotagentWorkspaceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushIotagentWorkspaceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 文件上传
     * Summary: 文件上传</p>
     */
    public PushIotagentWorkspaceResponse pushIotagentWorkspaceEx(PushIotagentWorkspaceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.workspace.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushIotagentWorkspaceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 文件上传确认
     * Summary: 文件上传确认</p>
     */
    public ConfirmIotagentWorkspaceResponse confirmIotagentWorkspace(ConfirmIotagentWorkspaceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.confirmIotagentWorkspaceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 文件上传确认
     * Summary: 文件上传确认</p>
     */
    public ConfirmIotagentWorkspaceResponse confirmIotagentWorkspaceEx(ConfirmIotagentWorkspaceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.workspace.confirm", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ConfirmIotagentWorkspaceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询设备的云音乐登录状态及用户/VIP 信息。
     * Summary: 查询设备的云音乐登录状态及用户/VIP 信息。</p>
     */
    public StatusIotagentMusicResponse statusIotagentMusic(StatusIotagentMusicRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.statusIotagentMusicEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询设备的云音乐登录状态及用户/VIP 信息。
     * Summary: 查询设备的云音乐登录状态及用户/VIP 信息。</p>
     */
    public StatusIotagentMusicResponse statusIotagentMusicEx(StatusIotagentMusicRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.music.status", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StatusIotagentMusicResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
     * Summary: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）</p>
     */
    public LoginurlIotagentMusicResponse loginurlIotagentMusic(LoginurlIotagentMusicRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.loginurlIotagentMusicEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
     * Summary: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）</p>
     */
    public LoginurlIotagentMusicResponse loginurlIotagentMusicEx(LoginurlIotagentMusicRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.music.loginurl", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new LoginurlIotagentMusicResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询云音乐播放历史
     * Summary: 查询云音乐播放历史</p>
     */
    public PlayhistoryIotagentMusicResponse playhistoryIotagentMusic(PlayhistoryIotagentMusicRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.playhistoryIotagentMusicEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询云音乐播放历史
     * Summary: 查询云音乐播放历史</p>
     */
    public PlayhistoryIotagentMusicResponse playhistoryIotagentMusicEx(PlayhistoryIotagentMusicRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.music.playhistory", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PlayhistoryIotagentMusicResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询红心歌曲
     * Summary: 分页查询红心歌曲</p>
     */
    public FavoritesIotagentMusicResponse favoritesIotagentMusic(FavoritesIotagentMusicRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.favoritesIotagentMusicEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询红心歌曲
     * Summary: 分页查询红心歌曲</p>
     */
    public FavoritesIotagentMusicResponse favoritesIotagentMusicEx(FavoritesIotagentMusicRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.music.favorites", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FavoritesIotagentMusicResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询指定歌曲的歌词。
     * Summary: 查询指定歌曲的歌词。</p>
     */
    public LyricsIotagentMusicResponse lyricsIotagentMusic(LyricsIotagentMusicRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.lyricsIotagentMusicEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询指定歌曲的歌词。
     * Summary: 查询指定歌曲的歌词。</p>
     */
    public LyricsIotagentMusicResponse lyricsIotagentMusicEx(LyricsIotagentMusicRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.music.lyrics", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new LyricsIotagentMusicResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 对一首歌进行红心/取消红心操作。
     * Summary: 对一首歌进行红心/取消红心操作。</p>
     */
    public LikeIotagentMusicResponse likeIotagentMusic(LikeIotagentMusicRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.likeIotagentMusicEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 对一首歌进行红心/取消红心操作。
     * Summary: 对一首歌进行红心/取消红心操作。</p>
     */
    public LikeIotagentMusicResponse likeIotagentMusicEx(LikeIotagentMusicRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.music.like", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new LikeIotagentMusicResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 退出云音乐登录，清理 token
     * Summary: 退出云音乐登录，清理 token</p>
     */
    public LogoutIotagentMusicResponse logoutIotagentMusic(LogoutIotagentMusicRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.logoutIotagentMusicEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 退出云音乐登录，清理 token
     * Summary: 退出云音乐登录，清理 token</p>
     */
    public LogoutIotagentMusicResponse logoutIotagentMusicEx(LogoutIotagentMusicRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.music.logout", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new LogoutIotagentMusicResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 云音乐回调接口
     * Summary: 云音乐回调接口</p>
     */
    public CallbackIotagentMusicResponse callbackIotagentMusic(CallbackIotagentMusicRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.callbackIotagentMusicEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 云音乐回调接口
     * Summary: 云音乐回调接口</p>
     */
    public CallbackIotagentMusicResponse callbackIotagentMusicEx(CallbackIotagentMusicRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.music.callback", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CallbackIotagentMusicResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
     * Summary: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）</p>
     */
    public UsageIotagentSessionResponse usageIotagentSession(UsageIotagentSessionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.usageIotagentSessionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
     * Summary: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）</p>
     */
    public UsageIotagentSessionResponse usageIotagentSessionEx(UsageIotagentSessionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.usage", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UsageIotagentSessionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 会话上下文处理操作
     * Summary: 会话上下文处理操作</p>
     */
    public ActionIotagentSessioncontextResponse actionIotagentSessioncontext(ActionIotagentSessioncontextRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.actionIotagentSessioncontextEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 会话上下文处理操作
     * Summary: 会话上下文处理操作</p>
     */
    public ActionIotagentSessioncontextResponse actionIotagentSessioncontextEx(ActionIotagentSessioncontextRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.sessioncontext.action", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ActionIotagentSessioncontextResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询上下文压缩操作结果
     * Summary: 查询上下文压缩操作结果</p>
     */
    public QueryIotagentSessioncontextactionResponse queryIotagentSessioncontextaction(QueryIotagentSessioncontextactionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotagentSessioncontextactionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询上下文压缩操作结果
     * Summary: 查询上下文压缩操作结果</p>
     */
    public QueryIotagentSessioncontextactionResponse queryIotagentSessioncontextactionEx(QueryIotagentSessioncontextactionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.sessioncontextaction.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotagentSessioncontextactionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
     * Summary: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）</p>
     */
    public QueryAgentDailysummaryResponse queryAgentDailysummary(QueryAgentDailysummaryRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAgentDailysummaryEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
     * Summary: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）</p>
     */
    public QueryAgentDailysummaryResponse queryAgentDailysummaryEx(QueryAgentDailysummaryRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.agent.dailysummary.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAgentDailysummaryResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
     * Summary: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）</p>
     */
    public GenerateAgentDailysummaryResponse generateAgentDailysummary(GenerateAgentDailysummaryRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.generateAgentDailysummaryEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
     * Summary: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）</p>
     */
    public GenerateAgentDailysummaryResponse generateAgentDailysummaryEx(GenerateAgentDailysummaryRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.agent.dailysummary.generate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GenerateAgentDailysummaryResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能问数执行查询OB/STARROCKS 接口
     * Summary: 智能问数执行查询OB/STARROCKS 接口</p>
     */
    public ExecAskdataSourceResponse execAskdataSource(ExecAskdataSourceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execAskdataSourceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能问数执行查询OB/STARROCKS 接口
     * Summary: 智能问数执行查询OB/STARROCKS 接口</p>
     */
    public ExecAskdataSourceResponse execAskdataSourceEx(ExecAskdataSourceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.askdata.source.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecAskdataSourceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 问数查询数据信息
     * Summary: 问数查询数据信息</p>
     */
    public QueryAskdataSourceResponse queryAskdataSource(QueryAskdataSourceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAskdataSourceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 问数查询数据信息
     * Summary: 问数查询数据信息</p>
     */
    public QueryAskdataSourceResponse queryAskdataSourceEx(QueryAskdataSourceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.askdata.source.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAskdataSourceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
     * Summary: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数</p>
     */
    public TrajectoryIotagentSessionResponse trajectoryIotagentSession(TrajectoryIotagentSessionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.trajectoryIotagentSessionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
     * Summary: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数</p>
     */
    public TrajectoryIotagentSessionResponse trajectoryIotagentSessionEx(TrajectoryIotagentSessionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.trajectory", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new TrajectoryIotagentSessionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询单轮/操作的执行步骤详情，展开执行树
     * Summary: 查询单轮/操作的执行步骤详情，展开执行树</p>
     */
    public StepsIotagentSessionTrajectoryResponse stepsIotagentSessionTrajectory(StepsIotagentSessionTrajectoryRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.stepsIotagentSessionTrajectoryEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询单轮/操作的执行步骤详情，展开执行树
     * Summary: 查询单轮/操作的执行步骤详情，展开执行树</p>
     */
    public StepsIotagentSessionTrajectoryResponse stepsIotagentSessionTrajectoryEx(StepsIotagentSessionTrajectoryRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.trajectory.steps", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StepsIotagentSessionTrajectoryResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
     * Summary: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）</p>
     */
    public UploadurlIotagentFilesResponse uploadurlIotagentFiles(UploadurlIotagentFilesRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadurlIotagentFilesEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
     * Summary: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）</p>
     */
    public UploadurlIotagentFilesResponse uploadurlIotagentFilesEx(UploadurlIotagentFilesRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.files.uploadurl", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadurlIotagentFilesResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
     * Summary: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等</p>
     */
    public ConfirmIotagentFilesResponse confirmIotagentFiles(ConfirmIotagentFilesRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.confirmIotagentFilesEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
     * Summary: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等</p>
     */
    public ConfirmIotagentFilesResponse confirmIotagentFilesEx(ConfirmIotagentFilesRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.files.confirm", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ConfirmIotagentFilesResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
     * Summary: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用</p>
     */
    public FileurlIotagentFilesResponse fileurlIotagentFiles(FileurlIotagentFilesRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.fileurlIotagentFilesEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
     * Summary: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用</p>
     */
    public FileurlIotagentFilesResponse fileurlIotagentFilesEx(FileurlIotagentFilesRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.files.fileurl", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new FileurlIotagentFilesResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
     * Summary: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list</p>
     */
    public MountIotagentKbResponse mountIotagentKb(MountIotagentKbRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.mountIotagentKbEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
     * Summary: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list</p>
     */
    public MountIotagentKbResponse mountIotagentKbEx(MountIotagentKbRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.kb.mount", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new MountIotagentKbResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
     * Summary: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载</p>
     */
    public UnmountIotagentKbResponse unmountIotagentKb(UnmountIotagentKbRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.unmountIotagentKbEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
     * Summary: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载</p>
     */
    public UnmountIotagentKbResponse unmountIotagentKbEx(UnmountIotagentKbRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.kb.unmount", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UnmountIotagentKbResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
     * Summary: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）</p>
     */
    public ListIotagentKbResponse listIotagentKb(ListIotagentKbRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotagentKbEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
     * Summary: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）</p>
     */
    public ListIotagentKbResponse listIotagentKbEx(ListIotagentKbRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.kb.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotagentKbResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
     * Summary: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用</p>
     */
    public ListIotagentModelResponse listIotagentModel(ListIotagentModelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotagentModelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
     * Summary: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用</p>
     */
    public ListIotagentModelResponse listIotagentModelEx(ListIotagentModelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.model.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotagentModelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
     * Summary: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务</p>
     */
    public UpdateIotagentTaskResponse updateIotagentTask(UpdateIotagentTaskRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateIotagentTaskEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
     * Summary: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务</p>
     */
    public UpdateIotagentTaskResponse updateIotagentTaskEx(UpdateIotagentTaskRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.task.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateIotagentTaskResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
     * Summary: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）</p>
     */
    public DeleteIotagentTaskResponse deleteIotagentTask(DeleteIotagentTaskRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteIotagentTaskEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
     * Summary: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）</p>
     */
    public DeleteIotagentTaskResponse deleteIotagentTaskEx(DeleteIotagentTaskRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.task.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteIotagentTaskResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
     * Summary: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间</p>
     */
    public ListIotagentTaskResponse listIotagentTask(ListIotagentTaskRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotagentTaskEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
     * Summary: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间</p>
     */
    public ListIotagentTaskResponse listIotagentTaskEx(ListIotagentTaskRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.task.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotagentTaskResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
     * Summary: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据</p>
     */
    public UsageIotagentSessionTurnResponse usageIotagentSessionTurn(UsageIotagentSessionTurnRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.usageIotagentSessionTurnEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
     * Summary: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据</p>
     */
    public UsageIotagentSessionTurnResponse usageIotagentSessionTurnEx(UsageIotagentSessionTurnRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.session.turn.usage", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UsageIotagentSessionTurnResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 查询当前租户与智能体可选专家目录
     * Summary: I-0166 查询当前租户与智能体可选专家目录</p>
     */
    public ListIotagentExpertResponse listIotagentExpert(ListIotagentExpertRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotagentExpertEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 查询当前租户与智能体可选专家目录
     * Summary: I-0166 查询当前租户与智能体可选专家目录</p>
     */
    public ListIotagentExpertResponse listIotagentExpertEx(ListIotagentExpertRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.expert.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotagentExpertResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 解绑单体 Agent 直挂插件（幂等，成功返回 unbound=true）
     * Summary: I-0166 解绑单体 Agent 直挂插件（幂等，成功返回 unbound=true）</p>
     */
    public UnbindIotagentAgentPluginResponse unbindIotagentAgentPlugin(UnbindIotagentAgentPluginRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.unbindIotagentAgentPluginEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 解绑单体 Agent 直挂插件（幂等，成功返回 unbound=true）
     * Summary: I-0166 解绑单体 Agent 直挂插件（幂等，成功返回 unbound=true）</p>
     */
    public UnbindIotagentAgentPluginResponse unbindIotagentAgentPluginEx(UnbindIotagentAgentPluginRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.agent.plugin.unbind", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UnbindIotagentAgentPluginResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 删除本租户自有、可独立管理且无引用的 SKILL/MCP 资产
     * Summary: I-0166 删除本租户自有、可独立管理且无引用的 SKILL/MCP 资产</p>
     */
    public DeleteIotagentPluginResponse deleteIotagentPlugin(DeleteIotagentPluginRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteIotagentPluginEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 删除本租户自有、可独立管理且无引用的 SKILL/MCP 资产
     * Summary: I-0166 删除本租户自有、可独立管理且无引用的 SKILL/MCP 资产</p>
     */
    public DeleteIotagentPluginResponse deleteIotagentPluginEx(DeleteIotagentPluginRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.plugin.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteIotagentPluginResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: biot 私有化 设备注册接口
     * Summary: biot 私有化 设备注册接口</p>
     */
    public CreateAcsDeviceResponse createAcsDevice(CreateAcsDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createAcsDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: biot 私有化 设备注册接口
     * Summary: biot 私有化 设备注册接口</p>
     */
    public CreateAcsDeviceResponse createAcsDeviceEx(CreateAcsDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.acs.device.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateAcsDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: biot 私有化 业务数据上报
     * Summary: biot 私有化 业务数据上报</p>
     */
    public SendAcsCollectorResponse sendAcsCollector(SendAcsCollectorRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.sendAcsCollectorEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: biot 私有化 业务数据上报
     * Summary: biot 私有化 业务数据上报</p>
     */
    public SendAcsCollectorResponse sendAcsCollectorEx(SendAcsCollectorRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.acs.collector.send", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SendAcsCollectorResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 提供设备基础信息查询服务
     * Summary: IoT设备平台-设备查询</p>
     */
    public QueryIotbasicDeviceResponse queryIotbasicDevice(QueryIotbasicDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotbasicDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 提供设备基础信息查询服务
     * Summary: IoT设备平台-设备查询</p>
     */
    public QueryIotbasicDeviceResponse queryIotbasicDeviceEx(QueryIotbasicDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.device.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotbasicDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT产品开通状态查询
     * Summary: IoT产品开通状态查询</p>
     */
    public RecognizeIotbasicCustomerResponse recognizeIotbasicCustomer(RecognizeIotbasicCustomerRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.recognizeIotbasicCustomerEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT产品开通状态查询
     * Summary: IoT产品开通状态查询</p>
     */
    public RecognizeIotbasicCustomerResponse recognizeIotbasicCustomerEx(RecognizeIotbasicCustomerRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.customer.recognize", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RecognizeIotbasicCustomerResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备认证
     * Summary: IoT设备平台-设备认证</p>
     */
    public CertifyIotbasicDeviceResponse certifyIotbasicDevice(CertifyIotbasicDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.certifyIotbasicDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备认证
     * Summary: IoT设备平台-设备认证</p>
     */
    public CertifyIotbasicDeviceResponse certifyIotbasicDeviceEx(CertifyIotbasicDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.device.certify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CertifyIotbasicDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iot平台用户注册操作，新增用户，删除用户，绑定角色等操作
     * Summary: iot平台用户注册操作</p>
     */
    public OperateIotbasicUserResponse operateIotbasicUser(OperateIotbasicUserRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicUserEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iot平台用户注册操作，新增用户，删除用户，绑定角色等操作
     * Summary: iot平台用户注册操作</p>
     */
    public OperateIotbasicUserResponse operateIotbasicUserEx(OperateIotbasicUserRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.user.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicUserResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iot 平台权限操作
     * Summary: iot 平台权限操作</p>
     */
    public OperateIotbasicPermissionResponse operateIotbasicPermission(OperateIotbasicPermissionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicPermissionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iot 平台权限操作
     * Summary: iot 平台权限操作</p>
     */
    public OperateIotbasicPermissionResponse operateIotbasicPermissionEx(OperateIotbasicPermissionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.permission.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicPermissionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备sn列表查询
     * Summary: IoT设备平台-设备sn列表查询</p>
     */
    public QueryIotbasicSnResponse queryIotbasicSn(QueryIotbasicSnRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotbasicSnEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备sn列表查询
     * Summary: IoT设备平台-设备sn列表查询</p>
     */
    public QueryIotbasicSnResponse queryIotbasicSnEx(QueryIotbasicSnRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.sn.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotbasicSnResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备规格查询
     * Summary: IoT设备平台-设备规格查询</p>
     */
    public QueryDeviceSpecsResponse queryDeviceSpecs(QueryDeviceSpecsRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDeviceSpecsEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备规格查询
     * Summary: IoT设备平台-设备规格查询</p>
     */
    public QueryDeviceSpecsResponse queryDeviceSpecsEx(QueryDeviceSpecsRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.specs.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDeviceSpecsResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备规格关系维护
     * Summary: IoT设备平台-设备规格关系维护</p>
     */
    public OperateIotbasicRelrationResponse operateIotbasicRelration(OperateIotbasicRelrationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicRelrationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备规格关系维护
     * Summary: IoT设备平台-设备规格关系维护</p>
     */
    public OperateIotbasicRelrationResponse operateIotbasicRelrationEx(OperateIotbasicRelrationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.relration.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicRelrationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备字典数据维护
     * Summary: IoT设备平台-设备字典数据维护</p>
     */
    public OperateIotbasicDictionaryResponse operateIotbasicDictionary(OperateIotbasicDictionaryRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicDictionaryEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备字典数据维护
     * Summary: IoT设备平台-设备字典数据维护</p>
     */
    public OperateIotbasicDictionaryResponse operateIotbasicDictionaryEx(OperateIotbasicDictionaryRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.dictionary.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicDictionaryResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备品类数据维护
     * Summary: IoT设备平台-设备品类数据维护</p>
     */
    public OperateIotbasicCategoryResponse operateIotbasicCategory(OperateIotbasicCategoryRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicCategoryEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备品类数据维护
     * Summary: IoT设备平台-设备品类数据维护</p>
     */
    public OperateIotbasicCategoryResponse operateIotbasicCategoryEx(OperateIotbasicCategoryRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.category.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicCategoryResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备管控配置维护
     * Summary: IoT设备平台-设备管控配置维护</p>
     */
    public OperateIotbasicControlconfigResponse operateIotbasicControlconfig(OperateIotbasicControlconfigRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicControlconfigEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备管控配置维护
     * Summary: IoT设备平台-设备管控配置维护</p>
     */
    public OperateIotbasicControlconfigResponse operateIotbasicControlconfigEx(OperateIotbasicControlconfigRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.controlconfig.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicControlconfigResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-上链业务模型配置维护
     * Summary: IoT设备平台-上链业务模型配置维护</p>
     */
    public OperateIotbasicChainmodelResponse operateIotbasicChainmodel(OperateIotbasicChainmodelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicChainmodelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-上链业务模型配置维护
     * Summary: IoT设备平台-上链业务模型配置维护</p>
     */
    public OperateIotbasicChainmodelResponse operateIotbasicChainmodelEx(OperateIotbasicChainmodelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.chainmodel.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicChainmodelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备不可操作标记更新
     * Summary: IoT设备平台-设备不可操作标记更新</p>
     */
    public OperateIotbasicDeviceResponse operateIotbasicDevice(OperateIotbasicDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备不可操作标记更新
     * Summary: IoT设备平台-设备不可操作标记更新</p>
     */
    public OperateIotbasicDeviceResponse operateIotbasicDeviceEx(OperateIotbasicDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.device.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: biot设备注册-创建设备
     * Summary: biot设备注册-创建设备</p>
     */
    public CreateIotbasicDeviceResponse createIotbasicDevice(CreateIotbasicDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createIotbasicDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: biot设备注册-创建设备
     * Summary: biot设备注册-创建设备</p>
     */
    public CreateIotbasicDeviceResponse createIotbasicDeviceEx(CreateIotbasicDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.device.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateIotbasicDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: biot设备注册-批量创建设备
     * Summary: biot设备注册-批量创建设备</p>
     */
    public BatchcreateIotbasicDeviceResponse batchcreateIotbasicDevice(BatchcreateIotbasicDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.batchcreateIotbasicDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: biot设备注册-批量创建设备
     * Summary: biot设备注册-批量创建设备</p>
     */
    public BatchcreateIotbasicDeviceResponse batchcreateIotbasicDeviceEx(BatchcreateIotbasicDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.device.batchcreate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new BatchcreateIotbasicDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: biot设备状态同步
     * Summary: iot平台-设备状态同步</p>
     */
    public SyncIotbasicDevicestatusResponse syncIotbasicDevicestatus(SyncIotbasicDevicestatusRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.syncIotbasicDevicestatusEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: biot设备状态同步
     * Summary: iot平台-设备状态同步</p>
     */
    public SyncIotbasicDevicestatusResponse syncIotbasicDevicestatusEx(SyncIotbasicDevicestatusRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.devicestatus.sync", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SyncIotbasicDevicestatusResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: biot设备-安全认证
     * Summary: biot设备-安全认证</p>
     */
    public VerifyIotbasicIdentifyResponse verifyIotbasicIdentify(VerifyIotbasicIdentifyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.verifyIotbasicIdentifyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: biot设备-安全认证
     * Summary: biot设备-安全认证</p>
     */
    public VerifyIotbasicIdentifyResponse verifyIotbasicIdentifyEx(VerifyIotbasicIdentifyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.identify.verify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new VerifyIotbasicIdentifyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-更新设备信息
     * Summary: IoT设备平台-更新设备信息</p>
     */
    public UpdateIotbasicDeviceResponse updateIotbasicDevice(UpdateIotbasicDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateIotbasicDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-更新设备信息
     * Summary: IoT设备平台-更新设备信息</p>
     */
    public UpdateIotbasicDeviceResponse updateIotbasicDeviceEx(UpdateIotbasicDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.device.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateIotbasicDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备上链
     * Summary: IoT设备平台-设备上链</p>
     */
    public OperateIotbasicDevicecollectResponse operateIotbasicDevicecollect(OperateIotbasicDevicecollectRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicDevicecollectEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备上链
     * Summary: IoT设备平台-设备上链</p>
     */
    public OperateIotbasicDevicecollectResponse operateIotbasicDevicecollectEx(OperateIotbasicDevicecollectRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.devicecollect.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicDevicecollectResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-项目空间数据维护
     * Summary: IoT设备平台-项目空间数据维护</p>
     */
    public OperateIotbasicProjectspaceResponse operateIotbasicProjectspace(OperateIotbasicProjectspaceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicProjectspaceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-项目空间数据维护
     * Summary: IoT设备平台-项目空间数据维护</p>
     */
    public OperateIotbasicProjectspaceResponse operateIotbasicProjectspaceEx(OperateIotbasicProjectspaceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.projectspace.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicProjectspaceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 租房saas-企业信息同步(个人房东)
     * Summary: 租房saas-企业信息同步(个人房东)</p>
     */
    public PushRentMerchantResponse pushRentMerchant(PushRentMerchantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushRentMerchantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 租房saas-企业信息同步(个人房东)
     * Summary: 租房saas-企业信息同步(个人房东)</p>
     */
    public PushRentMerchantResponse pushRentMerchantEx(PushRentMerchantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.rent.merchant.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushRentMerchantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 租房saas-业主账单信息同步
     * Summary: 租房saas-业主账单信息同步</p>
     */
    public PushRentBillResponse pushRentBill(PushRentBillRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushRentBillEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 租房saas-业主账单信息同步
     * Summary: 租房saas-业主账单信息同步</p>
     */
    public PushRentBillResponse pushRentBillEx(PushRentBillRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.rent.bill.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushRentBillResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 租房saas-租客入住信息同步
     * Summary: 租房saas-租客入住信息同步</p>
     */
    public PushRentRenterResponse pushRentRenter(PushRentRenterRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushRentRenterEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 租房saas-租客入住信息同步
     * Summary: 租房saas-租客入住信息同步</p>
     */
    public PushRentRenterResponse pushRentRenterEx(PushRentRenterRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.rent.renter.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushRentRenterResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 租房saas-租金缴纳支付状态通知
     * Summary: 租房saas-租金缴纳支付状态通知</p>
     */
    public SyncRentRentpaymentResponse syncRentRentpayment(SyncRentRentpaymentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.syncRentRentpaymentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 租房saas-租金缴纳支付状态通知
     * Summary: 租房saas-租金缴纳支付状态通知</p>
     */
    public SyncRentRentpaymentResponse syncRentRentpaymentEx(SyncRentRentpaymentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.rent.rentpayment.sync", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SyncRentRentpaymentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 租房saas-房源信息同步
     * Summary: 租房saas-房源信息同步</p>
     */
    public PushRentHouseResponse pushRentHouse(PushRentHouseRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushRentHouseEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 租房saas-房源信息同步
     * Summary: 租房saas-房源信息同步</p>
     */
    public PushRentHouseResponse pushRentHouseEx(PushRentHouseRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.rent.house.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushRentHouseResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-生成设备认证密钥
     * Summary: IoT设备平台-生成设备认证密钥</p>
     */
    public SyncIotbasicDevicegenerateResponse syncIotbasicDevicegenerate(SyncIotbasicDevicegenerateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.syncIotbasicDevicegenerateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-生成设备认证密钥
     * Summary: IoT设备平台-生成设备认证密钥</p>
     */
    public SyncIotbasicDevicegenerateResponse syncIotbasicDevicegenerateEx(SyncIotbasicDevicegenerateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.devicegenerate.sync", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SyncIotbasicDevicegenerateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-批量数据上链
     * Summary: IoT设备平台-批量数据上链</p>
     */
    public OperateIotbasicBatchcollectResponse operateIotbasicBatchcollect(OperateIotbasicBatchcollectRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicBatchcollectEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-批量数据上链
     * Summary: IoT设备平台-批量数据上链</p>
     */
    public OperateIotbasicBatchcollectResponse operateIotbasicBatchcollectEx(OperateIotbasicBatchcollectRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.batchcollect.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicBatchcollectResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备订单导入
     * Summary: IoT设备平台-设备订单导入</p>
     */
    public ImportIotbasicDeviceorderResponse importIotbasicDeviceorder(ImportIotbasicDeviceorderRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.importIotbasicDeviceorderEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备订单导入
     * Summary: IoT设备平台-设备订单导入</p>
     */
    public ImportIotbasicDeviceorderResponse importIotbasicDeviceorderEx(ImportIotbasicDeviceorderRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.deviceorder.import", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ImportIotbasicDeviceorderResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-订单批量同步
     * Summary: IoT设备平台-订单批量同步</p>
     */
    public ImportIotbasicDeviceorderbatchResponse importIotbasicDeviceorderbatch(ImportIotbasicDeviceorderbatchRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.importIotbasicDeviceorderbatchEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-订单批量同步
     * Summary: IoT设备平台-订单批量同步</p>
     */
    public ImportIotbasicDeviceorderbatchResponse importIotbasicDeviceorderbatchEx(ImportIotbasicDeviceorderbatchRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.deviceorderbatch.import", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ImportIotbasicDeviceorderbatchResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-删除设备信息
     * Summary: IoT设备平台-删除设备信息</p>
     */
    public DeleteIotbasicDeviceResponse deleteIotbasicDevice(DeleteIotbasicDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteIotbasicDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-删除设备信息
     * Summary: IoT设备平台-删除设备信息</p>
     */
    public DeleteIotbasicDeviceResponse deleteIotbasicDeviceEx(DeleteIotbasicDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.device.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteIotbasicDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备远程管控
     * Summary: IoT设备平台-设备远程管控</p>
     */
    public OperateIotbasicDevicecontrolResponse operateIotbasicDevicecontrol(OperateIotbasicDevicecontrolRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicDevicecontrolEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备远程管控
     * Summary: IoT设备平台-设备远程管控</p>
     */
    public OperateIotbasicDevicecontrolResponse operateIotbasicDevicecontrolEx(OperateIotbasicDevicecontrolRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.devicecontrol.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicDevicecontrolResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备注册结果查询
     * Summary: IoT设备平台-设备注册结果查询</p>
     */
    public QueryDeviceRegisterresultResponse queryDeviceRegisterresult(QueryDeviceRegisterresultRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDeviceRegisterresultEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备注册结果查询
     * Summary: IoT设备平台-设备注册结果查询</p>
     */
    public QueryDeviceRegisterresultResponse queryDeviceRegisterresultEx(QueryDeviceRegisterresultRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.registerresult.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDeviceRegisterresultResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备状态查询
     * Summary: IoT设备平台-设备状态查询</p>
     */
    public QueryDeviceStatusResponse queryDeviceStatus(QueryDeviceStatusRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDeviceStatusEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备状态查询
     * Summary: IoT设备平台-设备状态查询</p>
     */
    public QueryDeviceStatusResponse queryDeviceStatusEx(QueryDeviceStatusRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.status.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDeviceStatusResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-openApi操作
     * Summary: IoT设备平台-openApi操作</p>
     */
    public OperateIotbasicOpenapiResponse operateIotbasicOpenapi(OperateIotbasicOpenapiRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateIotbasicOpenapiEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-openApi操作
     * Summary: IoT设备平台-openApi操作</p>
     */
    public OperateIotbasicOpenapiResponse operateIotbasicOpenapiEx(OperateIotbasicOpenapiRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.openapi.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateIotbasicOpenapiResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 上链数据分页查询
     * Summary: 上链数据分页查询</p>
     */
    public QueryIotbasicDevicecollectResponse queryIotbasicDevicecollect(QueryIotbasicDevicecollectRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotbasicDevicecollectEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上链数据分页查询
     * Summary: 上链数据分页查询</p>
     */
    public QueryIotbasicDevicecollectResponse queryIotbasicDevicecollectEx(QueryIotbasicDevicecollectRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.devicecollect.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotbasicDevicecollectResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 订单上链数据分页查询
     * Summary: 订单上链数据分页查询</p>
     */
    public QueryIotbasicDeviceorderResponse queryIotbasicDeviceorder(QueryIotbasicDeviceorderRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotbasicDeviceorderEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 订单上链数据分页查询
     * Summary: 订单上链数据分页查询</p>
     */
    public QueryIotbasicDeviceorderResponse queryIotbasicDeviceorderEx(QueryIotbasicDeviceorderRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.deviceorder.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotbasicDeviceorderResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-订单数据推送中台
     * Summary: IoT设备平台-订单数据推送中台</p>
     */
    public PushIotbasicMeterdataResponse pushIotbasicMeterdata(PushIotbasicMeterdataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushIotbasicMeterdataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-订单数据推送中台
     * Summary: IoT设备平台-订单数据推送中台</p>
     */
    public PushIotbasicMeterdataResponse pushIotbasicMeterdataEx(PushIotbasicMeterdataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.meterdata.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushIotbasicMeterdataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-客户新增
     * Summary: IoT设备平台-中台签约客户同步</p>
     */
    public SaveIotbasicCustomerResponse saveIotbasicCustomer(SaveIotbasicCustomerRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.saveIotbasicCustomerEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-客户新增
     * Summary: IoT设备平台-中台签约客户同步</p>
     */
    public SaveIotbasicCustomerResponse saveIotbasicCustomerEx(SaveIotbasicCustomerRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.customer.save", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SaveIotbasicCustomerResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备消息同步
     * Summary: IoT设备平台-设备消息同步</p>
     */
    public NotifyThirddeviceMessageResponse notifyThirddeviceMessage(NotifyThirddeviceMessageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.notifyThirddeviceMessageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设备消息同步
     * Summary: IoT设备平台-设备消息同步</p>
     */
    public NotifyThirddeviceMessageResponse notifyThirddeviceMessageEx(NotifyThirddeviceMessageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thirddevice.message.notify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new NotifyThirddeviceMessageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: Iotbasic-厂商入驻
     * Summary: Iotbasic-厂商入驻</p>
     */
    public RegisterIotbasicCorpjoinResponse registerIotbasicCorpjoin(RegisterIotbasicCorpjoinRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.registerIotbasicCorpjoinEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: Iotbasic-厂商入驻
     * Summary: Iotbasic-厂商入驻</p>
     */
    public RegisterIotbasicCorpjoinResponse registerIotbasicCorpjoinEx(RegisterIotbasicCorpjoinRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.corpjoin.register", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RegisterIotbasicCorpjoinResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-查询设备链上资产详情
     * Summary: IoT设备平台-查询设备链上资产详情</p>
     */
    public QueryTxtransactionDeviceResponse queryTxtransactionDevice(QueryTxtransactionDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryTxtransactionDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-查询设备链上资产详情
     * Summary: IoT设备平台-查询设备链上资产详情</p>
     */
    public QueryTxtransactionDeviceResponse queryTxtransactionDeviceEx(QueryTxtransactionDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.txtransaction.device.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryTxtransactionDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-查询业务数据链上资产详情
     * Summary: IoT设备平台-查询业务数据链上资产详情</p>
     */
    public QueryTxtransactionChaindataResponse queryTxtransactionChaindata(QueryTxtransactionChaindataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryTxtransactionChaindataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-查询业务数据链上资产详情
     * Summary: IoT设备平台-查询业务数据链上资产详情</p>
     */
    public QueryTxtransactionChaindataResponse queryTxtransactionChaindataEx(QueryTxtransactionChaindataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.txtransaction.chaindata.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryTxtransactionChaindataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-生成云上认证设备认证密钥
     * Summary: IoT设备平台-生成云上认证设备认证密钥</p>
     */
    public InitIotbasicDevicekeyResponse initIotbasicDevicekey(InitIotbasicDevicekeyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.initIotbasicDevicekeyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-生成云上认证设备认证密钥
     * Summary: IoT设备平台-生成云上认证设备认证密钥</p>
     */
    public InitIotbasicDevicekeyResponse initIotbasicDevicekeyEx(InitIotbasicDevicekeyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.devicekey.init", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new InitIotbasicDevicekeyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设置设备属性
     * Summary: IoT设备平台-设置设备属性</p>
     */
    public SetDevicePropertyResponse setDeviceProperty(SetDevicePropertyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.setDevicePropertyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-设置设备属性
     * Summary: IoT设备平台-设置设备属性</p>
     */
    public SetDevicePropertyResponse setDevicePropertyEx(SetDevicePropertyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.property.set", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SetDevicePropertyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-批量设置设备属性
     * Summary: IoT设备平台-批量设置设备属性</p>
     */
    public SetDevicelistPropertyResponse setDevicelistProperty(SetDevicelistPropertyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.setDevicelistPropertyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: IoT设备平台-批量设置设备属性
     * Summary: IoT设备平台-批量设置设备属性</p>
     */
    public SetDevicelistPropertyResponse setDevicelistPropertyEx(SetDevicelistPropertyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.devicelist.property.set", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SetDevicelistPropertyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查询品类列表
     * Summary: iotbasic-查询品类列表</p>
     */
    public QueryIotbasicCategorylistResponse queryIotbasicCategorylist(QueryIotbasicCategorylistRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotbasicCategorylistEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查询品类列表
     * Summary: iotbasic-查询品类列表</p>
     */
    public QueryIotbasicCategorylistResponse queryIotbasicCategorylistEx(QueryIotbasicCategorylistRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.categorylist.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotbasicCategorylistResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查询项目空间列表
     * Summary: iotbasic-查询项目空间列表</p>
     */
    public QueryIotbasicProjectspacelistResponse queryIotbasicProjectspacelist(QueryIotbasicProjectspacelistRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotbasicProjectspacelistEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查询项目空间列表
     * Summary: iotbasic-查询项目空间列表</p>
     */
    public QueryIotbasicProjectspacelistResponse queryIotbasicProjectspacelistEx(QueryIotbasicProjectspacelistRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.projectspacelist.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotbasicProjectspacelistResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商入驻
     * Summary: iotbasic-设备厂商入驻</p>
     */
    public RegisterDevicecorpCustomerResponse registerDevicecorpCustomer(RegisterDevicecorpCustomerRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.registerDevicecorpCustomerEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商入驻
     * Summary: iotbasic-设备厂商入驻</p>
     */
    public RegisterDevicecorpCustomerResponse registerDevicecorpCustomerEx(RegisterDevicecorpCustomerRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.devicecorp.customer.register", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RegisterDevicecorpCustomerResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商产品查询
     * Summary: iotbasic-设备厂商产品查询</p>
     */
    public GetDevicecorpProductinfoResponse getDevicecorpProductinfo(GetDevicecorpProductinfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDevicecorpProductinfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商产品查询
     * Summary: iotbasic-设备厂商产品查询</p>
     */
    public GetDevicecorpProductinfoResponse getDevicecorpProductinfoEx(GetDevicecorpProductinfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.devicecorp.productinfo.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDevicecorpProductinfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-添加设备厂商设备属性
     * Summary: iotbasic-添加设备厂商设备属性</p>
     */
    public AddDevicecorpDeviceattributesResponse addDevicecorpDeviceattributes(AddDevicecorpDeviceattributesRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.addDevicecorpDeviceattributesEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-添加设备厂商设备属性
     * Summary: iotbasic-添加设备厂商设备属性</p>
     */
    public AddDevicecorpDeviceattributesResponse addDevicecorpDeviceattributesEx(AddDevicecorpDeviceattributesRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.devicecorp.deviceattributes.add", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AddDevicecorpDeviceattributesResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-指定设备上调用指定服务
     * Summary: iotbasic-指定设备上调用指定服务</p>
     */
    public ExecDeviceThingserviceResponse execDeviceThingservice(ExecDeviceThingserviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execDeviceThingserviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-指定设备上调用指定服务
     * Summary: iotbasic-指定设备上调用指定服务</p>
     */
    public ExecDeviceThingserviceResponse execDeviceThingserviceEx(ExecDeviceThingserviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.thingservice.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecDeviceThingserviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查看产品物模型功能定义
     * Summary: iotbasic-查看产品物模型功能定义</p>
     */
    public QueryDeviceThingmodelResponse queryDeviceThingmodel(QueryDeviceThingmodelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDeviceThingmodelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查看产品物模型功能定义
     * Summary: iotbasic-查看产品物模型功能定义</p>
     */
    public QueryDeviceThingmodelResponse queryDeviceThingmodelEx(QueryDeviceThingmodelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.thingmodel.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDeviceThingmodelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查询设备物模型数据
     * Summary: iotbasic-查询设备物模型数据</p>
     */
    public QueryDeviceModeldataResponse queryDeviceModeldata(QueryDeviceModeldataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDeviceModeldataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查询设备物模型数据
     * Summary: iotbasic-查询设备物模型数据</p>
     */
    public QueryDeviceModeldataResponse queryDeviceModeldataEx(QueryDeviceModeldataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.modeldata.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDeviceModeldataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商注册设备
     * Summary: iotbasic-设备厂商注册设备</p>
     */
    public CreateDevicecorpDeviceResponse createDevicecorpDevice(CreateDevicecorpDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDevicecorpDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商注册设备
     * Summary: iotbasic-设备厂商注册设备</p>
     */
    public CreateDevicecorpDeviceResponse createDevicecorpDeviceEx(CreateDevicecorpDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.devicecorp.device.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDevicecorpDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商批量注册设备
     * Summary: iotbasic-设备厂商批量注册设备</p>
     */
    public BatchcreateDevicecorpDeviceResponse batchcreateDevicecorpDevice(BatchcreateDevicecorpDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.batchcreateDevicecorpDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商批量注册设备
     * Summary: iotbasic-设备厂商批量注册设备</p>
     */
    public BatchcreateDevicecorpDeviceResponse batchcreateDevicecorpDeviceEx(BatchcreateDevicecorpDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.devicecorp.device.batchcreate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new BatchcreateDevicecorpDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查询设备厂商企业注册结果
     * Summary: 查询设备厂商企业注册结果</p>
     */
    public QueryDevicecorpCustomerregisterresultResponse queryDevicecorpCustomerregisterresult(QueryDevicecorpCustomerregisterresultRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDevicecorpCustomerregisterresultEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查询设备厂商企业注册结果
     * Summary: 查询设备厂商企业注册结果</p>
     */
    public QueryDevicecorpCustomerregisterresultResponse queryDevicecorpCustomerregisterresultEx(QueryDevicecorpCustomerregisterresultRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.devicecorp.customerregisterresult.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDevicecorpCustomerregisterresultResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-管控设备厂商设备
     * Summary: iotbasic-管控设备厂商设备</p>
     */
    public OperateDevicecorpDevicecontrolResponse operateDevicecorpDevicecontrol(OperateDevicecorpDevicecontrolRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operateDevicecorpDevicecontrolEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-管控设备厂商设备
     * Summary: iotbasic-管控设备厂商设备</p>
     */
    public OperateDevicecorpDevicecontrolResponse operateDevicecorpDevicecontrolEx(OperateDevicecorpDevicecontrolRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.devicecorp.devicecontrol.operate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperateDevicecorpDevicecontrolResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商创建物模型
     * Summary: iotbasic-设备厂商创建物模型</p>
     */
    public CreateDevicecorpThingmodelResponse createDevicecorpThingmodel(CreateDevicecorpThingmodelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDevicecorpThingmodelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商创建物模型
     * Summary: iotbasic-设备厂商创建物模型</p>
     */
    public CreateDevicecorpThingmodelResponse createDevicecorpThingmodelEx(CreateDevicecorpThingmodelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.devicecorp.thingmodel.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDevicecorpThingmodelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商修改物模型
     * Summary: iotbasic-设备厂商修改物模型</p>
     */
    public UpdateDevicecorpThingmodelResponse updateDevicecorpThingmodel(UpdateDevicecorpThingmodelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateDevicecorpThingmodelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商修改物模型
     * Summary: iotbasic-设备厂商修改物模型</p>
     */
    public UpdateDevicecorpThingmodelResponse updateDevicecorpThingmodelEx(UpdateDevicecorpThingmodelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.devicecorp.thingmodel.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateDevicecorpThingmodelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商删除物模型
     * Summary: iotbasic-设备厂商删除物模型</p>
     */
    public DeleteDevicecorpThingmodelResponse deleteDevicecorpThingmodel(DeleteDevicecorpThingmodelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteDevicecorpThingmodelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商删除物模型
     * Summary: iotbasic-设备厂商删除物模型</p>
     */
    public DeleteDevicecorpThingmodelResponse deleteDevicecorpThingmodelEx(DeleteDevicecorpThingmodelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.devicecorp.thingmodel.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteDevicecorpThingmodelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商发布物模型
     * Summary: iotbasic-设备厂商发布物模型</p>
     */
    public PublishDevicecorpThingmodelResponse publishDevicecorpThingmodel(PublishDevicecorpThingmodelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.publishDevicecorpThingmodelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商发布物模型
     * Summary: iotbasic-设备厂商发布物模型</p>
     */
    public PublishDevicecorpThingmodelResponse publishDevicecorpThingmodelEx(PublishDevicecorpThingmodelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.devicecorp.thingmodel.publish", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PublishDevicecorpThingmodelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣签约链接获取
     * Summary: 代扣签约链接获取</p>
     */
    public CreateDigitalkeyWithholdsignResponse createDigitalkeyWithholdsign(CreateDigitalkeyWithholdsignRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDigitalkeyWithholdsignEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣签约链接获取
     * Summary: 代扣签约链接获取</p>
     */
    public CreateDigitalkeyWithholdsignResponse createDigitalkeyWithholdsignEx(CreateDigitalkeyWithholdsignRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.withholdsign.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDigitalkeyWithholdsignResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣签约解除
     * Summary: 代扣签约解除</p>
     */
    public UnbindDigitalkeyWithholdsignResponse unbindDigitalkeyWithholdsign(UnbindDigitalkeyWithholdsignRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.unbindDigitalkeyWithholdsignEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣签约解除
     * Summary: 代扣签约解除</p>
     */
    public UnbindDigitalkeyWithholdsignResponse unbindDigitalkeyWithholdsignEx(UnbindDigitalkeyWithholdsignRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.withholdsign.unbind", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UnbindDigitalkeyWithholdsignResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 网约车代扣支付
     * Summary: 网约车代扣支付</p>
     */
    public PayDigitalkeyWithholdResponse payDigitalkeyWithhold(PayDigitalkeyWithholdRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.payDigitalkeyWithholdEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 网约车代扣支付
     * Summary: 网约车代扣支付</p>
     */
    public PayDigitalkeyWithholdResponse payDigitalkeyWithholdEx(PayDigitalkeyWithholdRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.withhold.pay", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PayDigitalkeyWithholdResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣支付交易退款 
     * Summary: 代扣支付交易退款 </p>
     */
    public RefuseDigitalkeyWithholdpayResponse refuseDigitalkeyWithholdpay(RefuseDigitalkeyWithholdpayRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.refuseDigitalkeyWithholdpayEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣支付交易退款 
     * Summary: 代扣支付交易退款 </p>
     */
    public RefuseDigitalkeyWithholdpayResponse refuseDigitalkeyWithholdpayEx(RefuseDigitalkeyWithholdpayRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.withholdpay.refuse", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RefuseDigitalkeyWithholdpayResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣协议查询
     * Summary: 代扣协议查询</p>
     */
    public QueryDigitalkeyWithholdsignResponse queryDigitalkeyWithholdsign(QueryDigitalkeyWithholdsignRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDigitalkeyWithholdsignEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣协议查询
     * Summary: 代扣协议查询</p>
     */
    public QueryDigitalkeyWithholdsignResponse queryDigitalkeyWithholdsignEx(QueryDigitalkeyWithholdsignRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.withholdsign.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDigitalkeyWithholdsignResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣支付撤销
     * Summary: 代扣支付撤销</p>
     */
    public CancelDigitalkeyWithholdpayResponse cancelDigitalkeyWithholdpay(CancelDigitalkeyWithholdpayRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.cancelDigitalkeyWithholdpayEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣支付撤销
     * Summary: 代扣支付撤销</p>
     */
    public CancelDigitalkeyWithholdpayResponse cancelDigitalkeyWithholdpayEx(CancelDigitalkeyWithholdpayRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.withholdpay.cancel", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CancelDigitalkeyWithholdpayResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣扣款前预通知
     * Summary: 代扣扣款前预通知</p>
     */
    public NotifyDigitalkeyWithholdpreResponse notifyDigitalkeyWithholdpre(NotifyDigitalkeyWithholdpreRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.notifyDigitalkeyWithholdpreEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣扣款前预通知
     * Summary: 代扣扣款前预通知</p>
     */
    public NotifyDigitalkeyWithholdpreResponse notifyDigitalkeyWithholdpreEx(NotifyDigitalkeyWithholdpreRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.withholdpre.notify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new NotifyDigitalkeyWithholdpreResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查询品类行业，场景列表
     * Summary: iotbasic-查询品类行业，场景列表</p>
     */
    public QueryCategoryIndustryscenelistResponse queryCategoryIndustryscenelist(QueryCategoryIndustryscenelistRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryCategoryIndustryscenelistEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查询品类行业，场景列表
     * Summary: iotbasic-查询品类行业，场景列表</p>
     */
    public QueryCategoryIndustryscenelistResponse queryCategoryIndustryscenelistEx(QueryCategoryIndustryscenelistRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.category.industryscenelist.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryCategoryIndustryscenelistResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-创建自定义品类
     * Summary: iotbasic-创建自定义品类</p>
     */
    public CreateCategoryCustomResponse createCategoryCustom(CreateCategoryCustomRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createCategoryCustomEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-创建自定义品类
     * Summary: iotbasic-创建自定义品类</p>
     */
    public CreateCategoryCustomResponse createCategoryCustomEx(CreateCategoryCustomRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.category.custom.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateCategoryCustomResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备模型创建
     * Summary: iotbasic-设备模型创建</p>
     */
    public CreateDeviceModelResponse createDeviceModel(CreateDeviceModelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDeviceModelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备模型创建
     * Summary: iotbasic-设备模型创建</p>
     */
    public CreateDeviceModelResponse createDeviceModelEx(CreateDeviceModelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.model.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDeviceModelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-创建iot产品
     * Summary: iotbasic-创建iot产品</p>
     */
    public CreateIotbasicProductResponse createIotbasicProduct(CreateIotbasicProductRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createIotbasicProductEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-创建iot产品
     * Summary: iotbasic-创建iot产品</p>
     */
    public CreateIotbasicProductResponse createIotbasicProductEx(CreateIotbasicProductRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.product.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateIotbasicProductResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣支付订单查询
     * Summary: 代扣支付订单查询</p>
     */
    public QueryDigitalkeyWithholdpayResponse queryDigitalkeyWithholdpay(QueryDigitalkeyWithholdpayRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDigitalkeyWithholdpayEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣支付订单查询
     * Summary: 代扣支付订单查询</p>
     */
    public QueryDigitalkeyWithholdpayResponse queryDigitalkeyWithholdpayEx(QueryDigitalkeyWithholdpayRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.withholdpay.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDigitalkeyWithholdpayResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣支付查询
     * Summary: 代扣支付查询</p>
     */
    public QueryDigitalkeyTradepayResponse queryDigitalkeyTradepay(QueryDigitalkeyTradepayRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDigitalkeyTradepayEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 代扣支付查询
     * Summary: 代扣支付查询</p>
     */
    public QueryDigitalkeyTradepayResponse queryDigitalkeyTradepayEx(QueryDigitalkeyTradepayRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.tradepay.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDigitalkeyTradepayResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查询数控设备信息
     * Summary: iotbasic-查询数控设备信息</p>
     */
    public GetDigitalkeyDeviceinfoResponse getDigitalkeyDeviceinfo(GetDigitalkeyDeviceinfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDigitalkeyDeviceinfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-查询数控设备信息
     * Summary: iotbasic-查询数控设备信息</p>
     */
    public GetDigitalkeyDeviceinfoResponse getDigitalkeyDeviceinfoEx(GetDigitalkeyDeviceinfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.deviceinfo.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDigitalkeyDeviceinfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-新增应用
     * Summary: iotbasic-新增应用</p>
     */
    public CreateIotlinkAppmanagerResponse createIotlinkAppmanager(CreateIotlinkAppmanagerRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createIotlinkAppmanagerEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-新增应用
     * Summary: iotbasic-新增应用</p>
     */
    public CreateIotlinkAppmanagerResponse createIotlinkAppmanagerEx(CreateIotlinkAppmanagerRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "blockchain.bot.iotlink.appmanager.create"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                CreateIotlinkAppmanagerResponse createIotlinkAppmanagerResponse = CreateIotlinkAppmanagerResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return createIotlinkAppmanagerResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.appmanager.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateIotlinkAppmanagerResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-获取应用模块列表
     * Summary: iotbasic-获取应用模块列表</p>
     */
    public ListIotlinkOtamoduleResponse listIotlinkOtamodule(ListIotlinkOtamoduleRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotlinkOtamoduleEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-获取应用模块列表
     * Summary: iotbasic-获取应用模块列表</p>
     */
    public ListIotlinkOtamoduleResponse listIotlinkOtamoduleEx(ListIotlinkOtamoduleRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.otamodule.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotlinkOtamoduleResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-分页查询应用列表
     * Summary: iotbasic-分页查询应用列表</p>
     */
    public PagequeryIotlinkAppmanagerResponse pagequeryIotlinkAppmanager(PagequeryIotlinkAppmanagerRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryIotlinkAppmanagerEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-分页查询应用列表
     * Summary: iotbasic-分页查询应用列表</p>
     */
    public PagequeryIotlinkAppmanagerResponse pagequeryIotlinkAppmanagerEx(PagequeryIotlinkAppmanagerRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.appmanager.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryIotlinkAppmanagerResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-获取应用下载地址
     * Summary: iotbasic-获取应用下载地址</p>
     */
    public GetIotlinkAppmanagerfileurlResponse getIotlinkAppmanagerfileurl(GetIotlinkAppmanagerfileurlRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getIotlinkAppmanagerfileurlEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-获取应用下载地址
     * Summary: iotbasic-获取应用下载地址</p>
     */
    public GetIotlinkAppmanagerfileurlResponse getIotlinkAppmanagerfileurlEx(GetIotlinkAppmanagerfileurlRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.appmanagerfileurl.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetIotlinkAppmanagerfileurlResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-分页查询发布批次列表
     * Summary: iotbasic-分页查询发布批次列表</p>
     */
    public PagequeryIotlinkAppreleaseorderResponse pagequeryIotlinkAppreleaseorder(PagequeryIotlinkAppreleaseorderRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryIotlinkAppreleaseorderEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-分页查询发布批次列表
     * Summary: iotbasic-分页查询发布批次列表</p>
     */
    public PagequeryIotlinkAppreleaseorderResponse pagequeryIotlinkAppreleaseorderEx(PagequeryIotlinkAppreleaseorderRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.appreleaseorder.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryIotlinkAppreleaseorderResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-分页查询设备升级列表
     * Summary: iotbasic-分页查询设备升级列表</p>
     */
    public PagequeryIotlinkAppreleasedeviceResponse pagequeryIotlinkAppreleasedevice(PagequeryIotlinkAppreleasedeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryIotlinkAppreleasedeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-分页查询设备升级列表
     * Summary: iotbasic-分页查询设备升级列表</p>
     */
    public PagequeryIotlinkAppreleasedeviceResponse pagequeryIotlinkAppreleasedeviceEx(PagequeryIotlinkAppreleasedeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.appreleasedevice.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryIotlinkAppreleasedeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-发布工单
     * Summary: iotbasic-发布工单</p>
     */
    public PublishIotlinkAppreleaseorderResponse publishIotlinkAppreleaseorder(PublishIotlinkAppreleaseorderRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.publishIotlinkAppreleaseorderEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-发布工单
     * Summary: iotbasic-发布工单</p>
     */
    public PublishIotlinkAppreleaseorderResponse publishIotlinkAppreleaseorderEx(PublishIotlinkAppreleaseorderRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.appreleaseorder.publish", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PublishIotlinkAppreleaseorderResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-取消工单发布
     * Summary: iotbasic-取消工单发布</p>
     */
    public CancelIotlinkAppreleaseorderResponse cancelIotlinkAppreleaseorder(CancelIotlinkAppreleaseorderRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.cancelIotlinkAppreleaseorderEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-取消工单发布
     * Summary: iotbasic-取消工单发布</p>
     */
    public CancelIotlinkAppreleaseorderResponse cancelIotlinkAppreleaseorderEx(CancelIotlinkAppreleaseorderRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.appreleaseorder.cancel", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CancelIotlinkAppreleaseorderResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-取消设备升级
     * Summary: iotbasic-取消设备升级</p>
     */
    public CancelIotlinkAppreleasedeviceResponse cancelIotlinkAppreleasedevice(CancelIotlinkAppreleasedeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.cancelIotlinkAppreleasedeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-取消设备升级
     * Summary: iotbasic-取消设备升级</p>
     */
    public CancelIotlinkAppreleasedeviceResponse cancelIotlinkAppreleasedeviceEx(CancelIotlinkAppreleasedeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.appreleasedevice.cancel", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CancelIotlinkAppreleasedeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-重试设备升级
     * Summary: iotbasic-重试设备升级</p>
     */
    public RetryIotlinkAppreleasedeviceResponse retryIotlinkAppreleasedevice(RetryIotlinkAppreleasedeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.retryIotlinkAppreleasedeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-重试设备升级
     * Summary: iotbasic-重试设备升级</p>
     */
    public RetryIotlinkAppreleasedeviceResponse retryIotlinkAppreleasedeviceEx(RetryIotlinkAppreleasedeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.appreleasedevice.retry", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RetryIotlinkAppreleasedeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-创建应用类型
     * Summary: iotbasic-创建应用类型</p>
     */
    public CreateIotlinkOtamoduleResponse createIotlinkOtamodule(CreateIotlinkOtamoduleRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createIotlinkOtamoduleEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-创建应用类型
     * Summary: iotbasic-创建应用类型</p>
     */
    public CreateIotlinkOtamoduleResponse createIotlinkOtamoduleEx(CreateIotlinkOtamoduleRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.otamodule.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateIotlinkOtamoduleResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-修改应用类型
     * Summary: iotbasic-修改应用类型</p>
     */
    public UpdateIotlinkOtamoduleResponse updateIotlinkOtamodule(UpdateIotlinkOtamoduleRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateIotlinkOtamoduleEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-修改应用类型
     * Summary: iotbasic-修改应用类型</p>
     */
    public UpdateIotlinkOtamoduleResponse updateIotlinkOtamoduleEx(UpdateIotlinkOtamoduleRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.otamodule.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateIotlinkOtamoduleResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-删除应用类型
     * Summary: iotbasic-删除应用类型</p>
     */
    public DeleteIotlinkOtamoduleResponse deleteIotlinkOtamodule(DeleteIotlinkOtamoduleRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteIotlinkOtamoduleEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-删除应用类型
     * Summary: iotbasic-删除应用类型</p>
     */
    public DeleteIotlinkOtamoduleResponse deleteIotlinkOtamoduleEx(DeleteIotlinkOtamoduleRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.otamodule.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteIotlinkOtamoduleResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商导入物模型
     * Summary: iotbasic-设备厂商导入物模型</p>
     */
    public ImportIotlinkThingmodeltslResponse importIotlinkThingmodeltsl(ImportIotlinkThingmodeltslRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.importIotlinkThingmodeltslEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-设备厂商导入物模型
     * Summary: iotbasic-设备厂商导入物模型</p>
     */
    public ImportIotlinkThingmodeltslResponse importIotlinkThingmodeltslEx(ImportIotlinkThingmodeltslRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotlink.thingmodeltsl.import", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ImportIotlinkThingmodeltslResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-重置设备认证秘钥
     * Summary: iotbasic-重置设备认证秘钥</p>
     */
    public ResetIotbasicDeviceseckeyResponse resetIotbasicDeviceseckey(ResetIotbasicDeviceseckeyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.resetIotbasicDeviceseckeyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-重置设备认证秘钥
     * Summary: iotbasic-重置设备认证秘钥</p>
     */
    public ResetIotbasicDeviceseckeyResponse resetIotbasicDeviceseckeyEx(ResetIotbasicDeviceseckeyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotbasic.deviceseckey.reset", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ResetIotbasicDeviceseckeyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 预授权支付订单创建
     * Summary: 预授权支付订单创建</p>
     */
    public CreateDigitalkeyPreauthpayResponse createDigitalkeyPreauthpay(CreateDigitalkeyPreauthpayRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDigitalkeyPreauthpayEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 预授权支付订单创建
     * Summary: 预授权支付订单创建</p>
     */
    public CreateDigitalkeyPreauthpayResponse createDigitalkeyPreauthpayEx(CreateDigitalkeyPreauthpayRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.preauthpay.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDigitalkeyPreauthpayResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 预授权资金撤销
     * Summary: 预授权资金撤销</p>
     */
    public CancelDigitalkeyPreauthpayResponse cancelDigitalkeyPreauthpay(CancelDigitalkeyPreauthpayRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.cancelDigitalkeyPreauthpayEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 预授权资金撤销
     * Summary: 预授权资金撤销</p>
     */
    public CancelDigitalkeyPreauthpayResponse cancelDigitalkeyPreauthpayEx(CancelDigitalkeyPreauthpayRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.preauthpay.cancel", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CancelDigitalkeyPreauthpayResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 预授权资金解冻
     * Summary: 预授权资金解冻</p>
     */
    public UnfreezeDigitalkeyPreauthpayResponse unfreezeDigitalkeyPreauthpay(UnfreezeDigitalkeyPreauthpayRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.unfreezeDigitalkeyPreauthpayEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 预授权资金解冻
     * Summary: 预授权资金解冻</p>
     */
    public UnfreezeDigitalkeyPreauthpayResponse unfreezeDigitalkeyPreauthpayEx(UnfreezeDigitalkeyPreauthpayRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.preauthpay.unfreeze", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UnfreezeDigitalkeyPreauthpayResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 预授权支付订单查询
     * Summary: 预授权支付订单查询</p>
     */
    public QueryDigitalkeyPreauthpayResponse queryDigitalkeyPreauthpay(QueryDigitalkeyPreauthpayRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDigitalkeyPreauthpayEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 预授权支付订单查询
     * Summary: 预授权支付订单查询</p>
     */
    public QueryDigitalkeyPreauthpayResponse queryDigitalkeyPreauthpayEx(QueryDigitalkeyPreauthpayRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.digitalkey.preauthpay.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDigitalkeyPreauthpayResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-客户指定设备调用服务
     * Summary: iotbasic-客户指定设备调用服务</p>
     */
    public ExecDeviceCustomerthingserviceResponse execDeviceCustomerthingservice(ExecDeviceCustomerthingserviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execDeviceCustomerthingserviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-客户指定设备调用服务
     * Summary: iotbasic-客户指定设备调用服务</p>
     */
    public ExecDeviceCustomerthingserviceResponse execDeviceCustomerthingserviceEx(ExecDeviceCustomerthingserviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.customerthingservice.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecDeviceCustomerthingserviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 在指定设备上对自定义topic 远程下发消息 
     * Summary: 自定义topic远程调用</p>
     */
    public ExecDeviceUsertopicResponse execDeviceUsertopic(ExecDeviceUsertopicRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execDeviceUsertopicEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 在指定设备上对自定义topic 远程下发消息 
     * Summary: 自定义topic远程调用</p>
     */
    public ExecDeviceUsertopicResponse execDeviceUsertopicEx(ExecDeviceUsertopicRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.usertopic.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecDeviceUsertopicResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 主动往设备下发消息，提供给数科上游业务系统使用
     * Summary: 主动往设备下发消息</p>
     */
    public PushDeviceMessageResponse pushDeviceMessage(PushDeviceMessageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushDeviceMessageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 主动往设备下发消息，提供给数科上游业务系统使用
     * Summary: 主动往设备下发消息</p>
     */
    public PushDeviceMessageResponse pushDeviceMessageEx(PushDeviceMessageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.message.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushDeviceMessageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-四轮车安全驾驶事件同步
     * Summary: iotbasic-四轮车安全驾驶事件同步</p>
     */
    public SyncFourwheelerCareventResponse syncFourwheelerCarevent(SyncFourwheelerCareventRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.syncFourwheelerCareventEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotbasic-四轮车安全驾驶事件同步
     * Summary: iotbasic-四轮车安全驾驶事件同步</p>
     */
    public SyncFourwheelerCareventResponse syncFourwheelerCareventEx(SyncFourwheelerCareventRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.fourwheeler.carevent.sync", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SyncFourwheelerCareventResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过指定字段查询车辆最新的信息
     * Summary: 二轮车车辆状态实时查询</p>
     */
    public QueryElectrocarRealtimedataResponse queryElectrocarRealtimedata(QueryElectrocarRealtimedataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarRealtimedataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过指定字段查询车辆最新的信息
     * Summary: 二轮车车辆状态实时查询</p>
     */
    public QueryElectrocarRealtimedataResponse queryElectrocarRealtimedataEx(QueryElectrocarRealtimedataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.realtimedata.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarRealtimedataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询一段时间范围的所有行程记录及明细 
     * Summary: 二轮车行程记录查询</p>
     */
    public QueryElectrocarTravelResponse queryElectrocarTravel(QueryElectrocarTravelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarTravelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询一段时间范围的所有行程记录及明细 
     * Summary: 二轮车行程记录查询</p>
     */
    public QueryElectrocarTravelResponse queryElectrocarTravelEx(QueryElectrocarTravelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.travel.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarTravelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 厂商注册接口
     * Summary: 车钥匙厂商注册</p>
     */
    public RegisterCarkeyscorpCustomerResponse registerCarkeyscorpCustomer(RegisterCarkeyscorpCustomerRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.registerCarkeyscorpCustomerEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 厂商注册接口
     * Summary: 车钥匙厂商注册</p>
     */
    public RegisterCarkeyscorpCustomerResponse registerCarkeyscorpCustomerEx(RegisterCarkeyscorpCustomerRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.carkeyscorp.customer.register", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RegisterCarkeyscorpCustomerResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 申请凭证
     * Summary: 申请凭证</p>
     */
    public CreateElectrocarApplycarkeycertificateResponse createElectrocarApplycarkeycertificate(CreateElectrocarApplycarkeycertificateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createElectrocarApplycarkeycertificateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 申请凭证
     * Summary: 申请凭证</p>
     */
    public CreateElectrocarApplycarkeycertificateResponse createElectrocarApplycarkeycertificateEx(CreateElectrocarApplycarkeycertificateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.applycarkeycertificate.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateElectrocarApplycarkeycertificateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 二轮车设备下发音频
     * Summary: 二轮车设备下发音频</p>
     */
    public PushDeviceAudioResponse pushDeviceAudio(PushDeviceAudioRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushDeviceAudioEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 二轮车设备下发音频
     * Summary: 二轮车设备下发音频</p>
     */
    public PushDeviceAudioResponse pushDeviceAudioEx(PushDeviceAudioRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.audio.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushDeviceAudioResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车行程统计接口
     * Summary: iotx二轮车行程统计接口</p>
     */
    public QueryElectrocarTripstatisticsResponse queryElectrocarTripstatistics(QueryElectrocarTripstatisticsRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarTripstatisticsEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车行程统计接口
     * Summary: iotx二轮车行程统计接口</p>
     */
    public QueryElectrocarTripstatisticsResponse queryElectrocarTripstatisticsEx(QueryElectrocarTripstatisticsRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.tripstatistics.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarTripstatisticsResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车行程列表接口
     * Summary: iotx二轮车行程列表接口</p>
     */
    public QueryElectrocarTriplistResponse queryElectrocarTriplist(QueryElectrocarTriplistRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarTriplistEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车行程列表接口
     * Summary: iotx二轮车行程列表接口</p>
     */
    public QueryElectrocarTriplistResponse queryElectrocarTriplistEx(QueryElectrocarTriplistRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.triplist.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarTriplistResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车行程定位
     * Summary: iotx二轮车行程定位</p>
     */
    public QueryElectrocarTrippointsResponse queryElectrocarTrippoints(QueryElectrocarTrippointsRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarTrippointsEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车行程定位
     * Summary: iotx二轮车行程定位</p>
     */
    public QueryElectrocarTrippointsResponse queryElectrocarTrippointsEx(QueryElectrocarTrippointsRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.trippoints.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarTrippointsResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车最近一段行程查询接口
     * Summary: iotx二轮车最近一段行程查询接口</p>
     */
    public QueryElectrocarTriplastResponse queryElectrocarTriplast(QueryElectrocarTriplastRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarTriplastEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车最近一段行程查询接口
     * Summary: iotx二轮车最近一段行程查询接口</p>
     */
    public QueryElectrocarTriplastResponse queryElectrocarTriplastEx(QueryElectrocarTriplastRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.triplast.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarTriplastResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车设备注册
     * Summary: iotx二轮车设备注册</p>
     */
    public RegisterElectrocarDeviceResponse registerElectrocarDevice(RegisterElectrocarDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.registerElectrocarDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车设备注册
     * Summary: iotx二轮车设备注册</p>
     */
    public RegisterElectrocarDeviceResponse registerElectrocarDeviceEx(RegisterElectrocarDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.device.register", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new RegisterElectrocarDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车设备属性
     * Summary: iotx二轮车设备属性</p>
     */
    public QueryElectrocarDevicehistorypropertiesResponse queryElectrocarDevicehistoryproperties(QueryElectrocarDevicehistorypropertiesRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarDevicehistorypropertiesEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车设备属性
     * Summary: iotx二轮车设备属性</p>
     */
    public QueryElectrocarDevicehistorypropertiesResponse queryElectrocarDevicehistorypropertiesEx(QueryElectrocarDevicehistorypropertiesRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.devicehistoryproperties.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarDevicehistorypropertiesResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车设备信息
     * Summary: iotx二轮车设备信息</p>
     */
    public QueryElectrocarDeviceinfosResponse queryElectrocarDeviceinfos(QueryElectrocarDeviceinfosRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarDeviceinfosEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: iotx二轮车设备信息
     * Summary: iotx二轮车设备信息</p>
     */
    public QueryElectrocarDeviceinfosResponse queryElectrocarDeviceinfosEx(QueryElectrocarDeviceinfosRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.deviceinfos.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarDeviceinfosResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 二轮车批量控车接口
     * Summary: 二轮车批量控车接口</p>
     */
    public ExecElectrocarBatchpubResponse execElectrocarBatchpub(ExecElectrocarBatchpubRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execElectrocarBatchpubEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 二轮车批量控车接口
     * Summary: 二轮车批量控车接口</p>
     */
    public ExecElectrocarBatchpubResponse execElectrocarBatchpubEx(ExecElectrocarBatchpubRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.batchpub.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecElectrocarBatchpubResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 批量定时控车-批次查询
     * Summary: 批量定时控车-批次查询</p>
     */
    public QueryElectrocarBatchpubjobsResponse queryElectrocarBatchpubjobs(QueryElectrocarBatchpubjobsRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarBatchpubjobsEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 批量定时控车-批次查询
     * Summary: 批量定时控车-批次查询</p>
     */
    public QueryElectrocarBatchpubjobsResponse queryElectrocarBatchpubjobsEx(QueryElectrocarBatchpubjobsRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.batchpubjobs.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarBatchpubjobsResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 批量定时控车任务查询
     * Summary: 批量定时控车任务查询</p>
     */
    public QueryElectrocarBatchpubtasksResponse queryElectrocarBatchpubtasks(QueryElectrocarBatchpubtasksRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarBatchpubtasksEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 批量定时控车任务查询
     * Summary: 批量定时控车任务查询</p>
     */
    public QueryElectrocarBatchpubtasksResponse queryElectrocarBatchpubtasksEx(QueryElectrocarBatchpubtasksRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.batchpubtasks.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarBatchpubtasksResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 设备信息分页
     * Summary: 设备信息分页</p>
     */
    public QueryElectrocarDeviceinfospageResponse queryElectrocarDeviceinfospage(QueryElectrocarDeviceinfospageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarDeviceinfospageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 设备信息分页
     * Summary: 设备信息分页</p>
     */
    public QueryElectrocarDeviceinfospageResponse queryElectrocarDeviceinfospageEx(QueryElectrocarDeviceinfospageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.deviceinfospage.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarDeviceinfospageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: OTA上报版本并查询升级状态
     * Summary: OTA上报版本并查询升级状态</p>
     */
    public QueryElectrocarOtaupgradecheckResponse queryElectrocarOtaupgradecheck(QueryElectrocarOtaupgradecheckRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarOtaupgradecheckEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: OTA上报版本并查询升级状态
     * Summary: OTA上报版本并查询升级状态</p>
     */
    public QueryElectrocarOtaupgradecheckResponse queryElectrocarOtaupgradecheckEx(QueryElectrocarOtaupgradecheckRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otaupgradecheck.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarOtaupgradecheckResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 取消OTA任务
     * Summary: 取消OTA任务</p>
     */
    public ExecElectrocarOtataskcancelResponse execElectrocarOtataskcancel(ExecElectrocarOtataskcancelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execElectrocarOtataskcancelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 取消OTA任务
     * Summary: 取消OTA任务</p>
     */
    public ExecElectrocarOtataskcancelResponse execElectrocarOtataskcancelEx(ExecElectrocarOtataskcancelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otataskcancel.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecElectrocarOtataskcancelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 重试OTA任务
     * Summary: 重试OTA任务</p>
     */
    public ExecElectrocarOtataskretryResponse execElectrocarOtataskretry(ExecElectrocarOtataskretryRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execElectrocarOtataskretryEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 重试OTA任务
     * Summary: 重试OTA任务</p>
     */
    public ExecElectrocarOtataskretryResponse execElectrocarOtataskretryEx(ExecElectrocarOtataskretryRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otataskretry.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecElectrocarOtataskretryResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 确认OTA升级任务
     * Summary: 确认OTA升级任务</p>
     */
    public ExecElectrocarOtataskconfirmResponse execElectrocarOtataskconfirm(ExecElectrocarOtataskconfirmRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execElectrocarOtataskconfirmEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 确认OTA升级任务
     * Summary: 确认OTA升级任务</p>
     */
    public ExecElectrocarOtataskconfirmResponse execElectrocarOtataskconfirmEx(ExecElectrocarOtataskconfirmRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otataskconfirm.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecElectrocarOtataskconfirmResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 永久取消OTA任务
     * Summary: 永久取消OTA任务</p>
     */
    public ExecElectrocarOtataskpermanentcancelResponse execElectrocarOtataskpermanentcancel(ExecElectrocarOtataskpermanentcancelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execElectrocarOtataskpermanentcancelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 永久取消OTA任务
     * Summary: 永久取消OTA任务</p>
     */
    public ExecElectrocarOtataskpermanentcancelResponse execElectrocarOtataskpermanentcancelEx(ExecElectrocarOtataskpermanentcancelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otataskpermanentcancel.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecElectrocarOtataskpermanentcancelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: OTA模块版本上报
     * Summary: OTA模块版本上报</p>
     */
    public PublishElectrocarModuleversionResponse publishElectrocarModuleversion(PublishElectrocarModuleversionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.publishElectrocarModuleversionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: OTA模块版本上报
     * Summary: OTA模块版本上报</p>
     */
    public PublishElectrocarModuleversionResponse publishElectrocarModuleversionEx(PublishElectrocarModuleversionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.moduleversion.publish", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PublishElectrocarModuleversionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询OTA任务状态
     * Summary: 查询OTA任务状态</p>
     */
    public QueryElectrocarTaskstatusResponse queryElectrocarTaskstatus(QueryElectrocarTaskstatusRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarTaskstatusEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询OTA任务状态
     * Summary: 查询OTA任务状态</p>
     */
    public QueryElectrocarTaskstatusResponse queryElectrocarTaskstatusEx(QueryElectrocarTaskstatusRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.taskstatus.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarTaskstatusResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询客户的产品分页列表
     * Summary: 查询客户的产品分页列表</p>
     */
    public QueryElectrocarProductcustomerpageResponse queryElectrocarProductcustomerpage(QueryElectrocarProductcustomerpageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarProductcustomerpageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询客户的产品分页列表
     * Summary: 查询客户的产品分页列表</p>
     */
    public QueryElectrocarProductcustomerpageResponse queryElectrocarProductcustomerpageEx(QueryElectrocarProductcustomerpageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.productcustomerpage.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarProductcustomerpageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建OTA升级任务
     * Summary: 创建OTA升级任务</p>
     */
    public PushElectrocarOtajobResponse pushElectrocarOtajob(PushElectrocarOtajobRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushElectrocarOtajobEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建OTA升级任务
     * Summary: 创建OTA升级任务</p>
     */
    public PushElectrocarOtajobResponse pushElectrocarOtajobEx(PushElectrocarOtajobRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otajob.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushElectrocarOtajobResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询OTA模块分页列表
     * Summary: 查询OTA模块分页列表</p>
     */
    public QueryElectrocarOtamodulepageResponse queryElectrocarOtamodulepage(QueryElectrocarOtamodulepageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarOtamodulepageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询OTA模块分页列表
     * Summary: 查询OTA模块分页列表</p>
     */
    public QueryElectrocarOtamodulepageResponse queryElectrocarOtamodulepageEx(QueryElectrocarOtamodulepageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otamodulepage.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarOtamodulepageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询固件升级包分页列表
     * Summary: 查询固件升级包分页列表</p>
     */
    public QueryElectrocarOtafirmwarepageResponse queryElectrocarOtafirmwarepage(QueryElectrocarOtafirmwarepageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarOtafirmwarepageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询固件升级包分页列表
     * Summary: 查询固件升级包分页列表</p>
     */
    public QueryElectrocarOtafirmwarepageResponse queryElectrocarOtafirmwarepageEx(QueryElectrocarOtafirmwarepageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otafirmwarepage.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarOtafirmwarepageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询固件包详情
     * Summary: 查询固件包详情</p>
     */
    public QueryElectrocarOtafirmwaredetailResponse queryElectrocarOtafirmwaredetail(QueryElectrocarOtafirmwaredetailRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarOtafirmwaredetailEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询固件包详情
     * Summary: 查询固件包详情</p>
     */
    public QueryElectrocarOtafirmwaredetailResponse queryElectrocarOtafirmwaredetailEx(QueryElectrocarOtafirmwaredetailRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otafirmwaredetail.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarOtafirmwaredetailResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询OTA固件升级批次分页列表
     * Summary: 查询OTA固件升级批次分页列表</p>
     */
    public QueryElectrocarOtajobpageResponse queryElectrocarOtajobpage(QueryElectrocarOtajobpageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarOtajobpageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询OTA固件升级批次分页列表
     * Summary: 查询OTA固件升级批次分页列表</p>
     */
    public QueryElectrocarOtajobpageResponse queryElectrocarOtajobpageEx(QueryElectrocarOtajobpageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otajobpage.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarOtajobpageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: OTA升级批次详情查询
     * Summary: OTA升级批次详情查询</p>
     */
    public QueryElectrocarOtajobdetailResponse queryElectrocarOtajobdetail(QueryElectrocarOtajobdetailRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarOtajobdetailEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: OTA升级批次详情查询
     * Summary: OTA升级批次详情查询</p>
     */
    public QueryElectrocarOtajobdetailResponse queryElectrocarOtajobdetailEx(QueryElectrocarOtajobdetailRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otajobdetail.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarOtajobdetailResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询OTA升级任务分页列表
     * Summary: 查询OTA升级任务分页列表</p>
     */
    public QueryElectrocarOtataskpageResponse queryElectrocarOtataskpage(QueryElectrocarOtataskpageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarOtataskpageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询OTA升级任务分页列表
     * Summary: 查询OTA升级任务分页列表</p>
     */
    public QueryElectrocarOtataskpageResponse queryElectrocarOtataskpageEx(QueryElectrocarOtataskpageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otataskpage.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarOtataskpageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 统一物联设备分页列表查询
     * Summary: 统一物联设备分页列表查询</p>
     */
    public QueryElectrocarDevicepageResponse queryElectrocarDevicepage(QueryElectrocarDevicepageRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarDevicepageEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 统一物联设备分页列表查询
     * Summary: 统一物联设备分页列表查询</p>
     */
    public QueryElectrocarDevicepageResponse queryElectrocarDevicepageEx(QueryElectrocarDevicepageRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.devicepage.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarDevicepageResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据设备模块创建定向OTA批次
     * Summary: 根据设备模块创建定向OTA批次</p>
     */
    public PushElectrocarOtajobbymoduleResponse pushElectrocarOtajobbymodule(PushElectrocarOtajobbymoduleRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushElectrocarOtajobbymoduleEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据设备模块创建定向OTA批次
     * Summary: 根据设备模块创建定向OTA批次</p>
     */
    public PushElectrocarOtajobbymoduleResponse pushElectrocarOtajobbymoduleEx(PushElectrocarOtajobbymoduleRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otajobbymodule.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushElectrocarOtajobbymoduleResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询产品下所有模块及版本号
     * Summary: 查询产品下所有模块及版本号</p>
     */
    public QueryElectrocarModuleversiontreeResponse queryElectrocarModuleversiontree(QueryElectrocarModuleversiontreeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarModuleversiontreeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询产品下所有模块及版本号
     * Summary: 查询产品下所有模块及版本号</p>
     */
    public QueryElectrocarModuleversiontreeResponse queryElectrocarModuleversiontreeEx(QueryElectrocarModuleversiontreeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.moduleversiontree.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarModuleversiontreeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询指定租户的连续推送总设置及全部产品策略
     * Summary: 查询指定租户的连续推送总设置及全部产品策略</p>
     */
    public QueryElectrocarOtacontinuouspushconfigResponse queryElectrocarOtacontinuouspushconfig(QueryElectrocarOtacontinuouspushconfigRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarOtacontinuouspushconfigEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询指定租户的连续推送总设置及全部产品策略
     * Summary: 查询指定租户的连续推送总设置及全部产品策略</p>
     */
    public QueryElectrocarOtacontinuouspushconfigResponse queryElectrocarOtacontinuouspushconfigEx(QueryElectrocarOtacontinuouspushconfigRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otacontinuouspushconfig.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarOtacontinuouspushconfigResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 独立启用或停用一条 READY 规则。
     * Summary: 独立启用或停用一条 READY 规则。</p>
     */
    public ExecElectrocarOtacontinuouspushrulesenabledResponse execElectrocarOtacontinuouspushrulesenabled(ExecElectrocarOtacontinuouspushrulesenabledRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execElectrocarOtacontinuouspushrulesenabledEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 独立启用或停用一条 READY 规则。
     * Summary: 独立启用或停用一条 READY 规则。</p>
     */
    public ExecElectrocarOtacontinuouspushrulesenabledResponse execElectrocarOtacontinuouspushrulesenabledEx(ExecElectrocarOtacontinuouspushrulesenabledRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otacontinuouspushrulesenabled.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecElectrocarOtacontinuouspushrulesenabledResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询设备最新模块版本号
     * Summary: 查询设备最新模块版本号</p>
     */
    public QueryElectrocarDeviceotamoduleversionResponse queryElectrocarDeviceotamoduleversion(QueryElectrocarDeviceotamoduleversionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarDeviceotamoduleversionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询设备最新模块版本号
     * Summary: 查询设备最新模块版本号</p>
     */
    public QueryElectrocarDeviceotamoduleversionResponse queryElectrocarDeviceotamoduleversionEx(QueryElectrocarDeviceotamoduleversionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.deviceotamoduleversion.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarDeviceotamoduleversionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 删除单条连续推送规则
     * Summary: 删除单条连续推送规则</p>
     */
    public DeleteElectrocarOtacontinuouspushrulesResponse deleteElectrocarOtacontinuouspushrules(DeleteElectrocarOtacontinuouspushrulesRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteElectrocarOtacontinuouspushrulesEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 删除单条连续推送规则
     * Summary: 删除单条连续推送规则</p>
     */
    public DeleteElectrocarOtacontinuouspushrulesResponse deleteElectrocarOtacontinuouspushrulesEx(DeleteElectrocarOtacontinuouspushrulesRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otacontinuouspushrules.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteElectrocarOtacontinuouspushrulesResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询产品模块版本号最高的已发布固件包
     * Summary: 查询产品模块版本号最高的已发布固件包</p>
     */
    public QueryElectrocarOtafirmwarelastestResponse queryElectrocarOtafirmwarelastest(QueryElectrocarOtafirmwarelastestRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryElectrocarOtafirmwarelastestEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询产品模块版本号最高的已发布固件包
     * Summary: 查询产品模块版本号最高的已发布固件包</p>
     */
    public QueryElectrocarOtafirmwarelastestResponse queryElectrocarOtafirmwarelastestEx(QueryElectrocarOtafirmwarelastestRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.otafirmwarelastest.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryElectrocarOtafirmwarelastestResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: AI仪表皮肤包下发
     * Summary: AI仪表皮肤包下发</p>
     */
    public PushElectrocarAipanelskinResponse pushElectrocarAipanelskin(PushElectrocarAipanelskinRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushElectrocarAipanelskinEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: AI仪表皮肤包下发
     * Summary: AI仪表皮肤包下发</p>
     */
    public PushElectrocarAipanelskinResponse pushElectrocarAipanelskinEx(PushElectrocarAipanelskinRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.electrocar.aipanelskin.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushElectrocarAipanelskinResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 发送短信验证码
     * Summary: 发送短信验证码</p>
     */
    public PublishUcAuthResponse publishUcAuth(PublishUcAuthRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.publishUcAuthEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 发送短信验证码
     * Summary: 发送短信验证码</p>
     */
    public PublishUcAuthResponse publishUcAuthEx(PublishUcAuthRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.uc.auth.publish", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PublishUcAuthResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 短信验证码登录
     * Summary: 短信验证码登录</p>
     */
    public LoginUcAuthResponse loginUcAuth(LoginUcAuthRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.loginUcAuthEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 短信验证码登录
     * Summary: 短信验证码登录</p>
     */
    public LoginUcAuthResponse loginUcAuthEx(LoginUcAuthRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.uc.auth.login", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new LoginUcAuthResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 合作方票据换会话
     * Summary: 合作方票据换会话</p>
     */
    public ExecUcAuthResponse execUcAuth(ExecUcAuthRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execUcAuthEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 合作方票据换会话
     * Summary: 合作方票据换会话</p>
     */
    public ExecUcAuthResponse execUcAuthEx(ExecUcAuthRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.uc.auth.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecUcAuthResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 退出登录
     * Summary: 退出登录</p>
     */
    public LogoutUcAuthResponse logoutUcAuth(LogoutUcAuthRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.logoutUcAuthEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 退出登录
     * Summary: 退出登录</p>
     */
    public LogoutUcAuthResponse logoutUcAuthEx(LogoutUcAuthRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.uc.auth.logout", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new LogoutUcAuthResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询设备 / 操作回执
     * Summary: 查询设备 / 操作回执</p>
     */
    public QueryIotxDevicesResponse queryIotxDevices(QueryIotxDevicesRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotxDevicesEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询设备 / 操作回执
     * Summary: 查询设备 / 操作回执</p>
     */
    public QueryIotxDevicesResponse queryIotxDevicesEx(QueryIotxDevicesRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotx.devices.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotxDevicesResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 绑定设备
     * Summary: 绑定设备</p>
     */
    public BindIotxDevicesResponse bindIotxDevices(BindIotxDevicesRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.bindIotxDevicesEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 绑定设备
     * Summary: 绑定设备</p>
     */
    public BindIotxDevicesResponse bindIotxDevicesEx(BindIotxDevicesRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotx.devices.bind", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new BindIotxDevicesResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 解绑设备
     * Summary: 解绑设备</p>
     */
    public UnbindIotxDevicesResponse unbindIotxDevices(UnbindIotxDevicesRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.unbindIotxDevicesEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 解绑设备
     * Summary: 解绑设备</p>
     */
    public UnbindIotxDevicesResponse unbindIotxDevicesEx(UnbindIotxDevicesRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotx.devices.unbind", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UnbindIotxDevicesResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 开通或续办客户
     * Summary: 开通或续办客户</p>
     */
    public CreateBadgeSubtenantResponse createBadgeSubtenant(CreateBadgeSubtenantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createBadgeSubtenantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 开通或续办客户
     * Summary: 开通或续办客户</p>
     */
    public CreateBadgeSubtenantResponse createBadgeSubtenantEx(CreateBadgeSubtenantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.subtenant.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateBadgeSubtenantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询客户开通回执
     * Summary: 查询客户开通回执</p>
     */
    public OperationBadgeSubtenantResponse operationBadgeSubtenant(OperationBadgeSubtenantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.operationBadgeSubtenantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询客户开通回执
     * Summary: 查询客户开通回执</p>
     */
    public OperationBadgeSubtenantResponse operationBadgeSubtenantEx(OperationBadgeSubtenantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.subtenant.operation", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OperationBadgeSubtenantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 直属客户分页
     * Summary: 直属客户分页</p>
     */
    public ListBadgeSubtenantResponse listBadgeSubtenant(ListBadgeSubtenantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listBadgeSubtenantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 直属客户分页
     * Summary: 直属客户分页</p>
     */
    public ListBadgeSubtenantResponse listBadgeSubtenantEx(ListBadgeSubtenantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.subtenant.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListBadgeSubtenantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 直属客户详情
     * Summary: 直属客户详情</p>
     */
    public DetailBadgeSubtenantResponse detailBadgeSubtenant(DetailBadgeSubtenantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailBadgeSubtenantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 直属客户详情
     * Summary: 直属客户详情</p>
     */
    public DetailBadgeSubtenantResponse detailBadgeSubtenantEx(DetailBadgeSubtenantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.subtenant.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailBadgeSubtenantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取设备分页
     * Summary: 获取设备分页</p>
     */
    public PageBadgeDevicesResponse pageBadgeDevices(PageBadgeDevicesRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pageBadgeDevicesEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取设备分页
     * Summary: 获取设备分页</p>
     */
    public PageBadgeDevicesResponse pageBadgeDevicesEx(PageBadgeDevicesRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.devices.page", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PageBadgeDevicesResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 设备详情或扫码预览
     * Summary: 设备详情或扫码预览</p>
     */
    public DetailBadgeDevicesResponse detailBadgeDevices(DetailBadgeDevicesRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailBadgeDevicesEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 设备详情或扫码预览
     * Summary: 设备详情或扫码预览</p>
     */
    public DetailBadgeDevicesResponse detailBadgeDevicesEx(DetailBadgeDevicesRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.devices.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailBadgeDevicesResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 员工领取或管理员代绑
     * Summary: 员工领取或管理员代绑</p>
     */
    public BindBadgeWearResponse bindBadgeWear(BindBadgeWearRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.bindBadgeWearEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 员工领取或管理员代绑
     * Summary: 员工领取或管理员代绑</p>
     */
    public BindBadgeWearResponse bindBadgeWearEx(BindBadgeWearRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.wear.bind", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new BindBadgeWearResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 员工退牌或管理员代退
     * Summary: 员工退牌或管理员代退</p>
     */
    public UnbindBadgeWearResponse unbindBadgeWear(UnbindBadgeWearRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.unbindBadgeWearEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 员工退牌或管理员代退
     * Summary: 员工退牌或管理员代退</p>
     */
    public UnbindBadgeWearResponse unbindBadgeWearEx(UnbindBadgeWearRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.wear.unbind", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UnbindBadgeWearResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 按离职截止时间批量退牌
     * Summary: 按离职截止时间批量退牌</p>
     */
    public ExpireBadgeWearResponse expireBadgeWear(ExpireBadgeWearRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.expireBadgeWearEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 按离职截止时间批量退牌
     * Summary: 按离职截止时间批量退牌</p>
     */
    public ExpireBadgeWearResponse expireBadgeWearEx(ExpireBadgeWearRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.wear.expire", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExpireBadgeWearResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询领退或离职回执
     * Summary: 查询领退或离职回执</p>
     */
    public DetailBadgeWearoperationsResponse detailBadgeWearoperations(DetailBadgeWearoperationsRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailBadgeWearoperationsEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询领退或离职回执
     * Summary: 查询领退或离职回执</p>
     */
    public DetailBadgeWearoperationsResponse detailBadgeWearoperationsEx(DetailBadgeWearoperationsRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.wearoperations.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailBadgeWearoperationsResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询设备佩戴历史
     * Summary: 查询设备佩戴历史</p>
     */
    public HistoryBadgeWearResponse historyBadgeWear(HistoryBadgeWearRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.historyBadgeWearEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询设备佩戴历史
     * Summary: 查询设备佩戴历史</p>
     */
    public HistoryBadgeWearResponse historyBadgeWearEx(HistoryBadgeWearRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.wear.history", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new HistoryBadgeWearResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询 IAM 成员候选
     * Summary: 查询 IAM 成员候选</p>
     */
    public CandidatesBadgeSubtenantmemberResponse candidatesBadgeSubtenantmember(CandidatesBadgeSubtenantmemberRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.candidatesBadgeSubtenantmemberEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询 IAM 成员候选
     * Summary: 查询 IAM 成员候选</p>
     */
    public CandidatesBadgeSubtenantmemberResponse candidatesBadgeSubtenantmemberEx(CandidatesBadgeSubtenantmemberRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.subtenantmember.candidates", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CandidatesBadgeSubtenantmemberResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询 UC 成员
     * Summary: 查询 UC 成员</p>
     */
    public ListBadgeSubtenantmemberResponse listBadgeSubtenantmember(ListBadgeSubtenantmemberRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listBadgeSubtenantmemberEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询 UC 成员
     * Summary: 查询 UC 成员</p>
     */
    public ListBadgeSubtenantmemberResponse listBadgeSubtenantmemberEx(ListBadgeSubtenantmemberRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.subtenantmember.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListBadgeSubtenantmemberResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 录入或复用成员
     * Summary: 录入或复用成员</p>
     */
    public OnboardBadgeSubtenantmemberResponse onboardBadgeSubtenantmember(OnboardBadgeSubtenantmemberRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.onboardBadgeSubtenantmemberEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 录入或复用成员
     * Summary: 录入或复用成员</p>
     */
    public OnboardBadgeSubtenantmemberResponse onboardBadgeSubtenantmemberEx(OnboardBadgeSubtenantmemberRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.subtenantmember.onboard", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OnboardBadgeSubtenantmemberResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 同步成员资料
     * Summary: 同步成员资料</p>
     */
    public SyncBadgeSubtenantmemberResponse syncBadgeSubtenantmember(SyncBadgeSubtenantmemberRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.syncBadgeSubtenantmemberEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 同步成员资料
     * Summary: 同步成员资料</p>
     */
    public SyncBadgeSubtenantmemberResponse syncBadgeSubtenantmemberEx(SyncBadgeSubtenantmemberRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.subtenantmember.sync", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SyncBadgeSubtenantmemberResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 启停成员工牌授权
     * Summary: 启停成员工牌授权</p>
     */
    public StatusBadgeSubtenantmemberResponse statusBadgeSubtenantmember(StatusBadgeSubtenantmemberRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.statusBadgeSubtenantmemberEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 启停成员工牌授权
     * Summary: 启停成员工牌授权</p>
     */
    public StatusBadgeSubtenantmemberResponse statusBadgeSubtenantmemberEx(StatusBadgeSubtenantmemberRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.badge.subtenantmember.status", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StatusBadgeSubtenantmemberResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据设备串号查询采购设备
     * Summary: 根据设备串号查询采购设备</p>
     */
    public QueryIotplatformPurchaseorderResponse queryIotplatformPurchaseorder(QueryIotplatformPurchaseorderRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotplatformPurchaseorderEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据设备串号查询采购设备
     * Summary: 根据设备串号查询采购设备</p>
     */
    public QueryIotplatformPurchaseorderResponse queryIotplatformPurchaseorderEx(QueryIotplatformPurchaseorderRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotplatform.purchaseorder.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotplatformPurchaseorderResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 设备租赁业务中在PC设备出厂时进行MeshId及SN号的关联绑定
     * Summary: 绑定MeshId及设备SN</p>
     */
    public ImportIotplatformMeshidResponse importIotplatformMeshid(ImportIotplatformMeshidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.importIotplatformMeshidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 设备租赁业务中在PC设备出厂时进行MeshId及SN号的关联绑定
     * Summary: 绑定MeshId及设备SN</p>
     */
    public ImportIotplatformMeshidResponse importIotplatformMeshidEx(ImportIotplatformMeshidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotplatform.meshid.import", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ImportIotplatformMeshidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 与租赁宝对接采购订单导入的接口
     * Summary: 与租赁宝对接采购订单导入的接口</p>
     */
    public ImportPurchaseorderThirdpartyResponse importPurchaseorderThirdparty(ImportPurchaseorderThirdpartyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.importPurchaseorderThirdpartyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 与租赁宝对接采购订单导入的接口
     * Summary: 与租赁宝对接采购订单导入的接口</p>
     */
    public ImportPurchaseorderThirdpartyResponse importPurchaseorderThirdpartyEx(ImportPurchaseorderThirdpartyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.purchaseorder.thirdparty.import", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ImportPurchaseorderThirdpartyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 采购平台新增供应商角色
     * Summary: 采购平台新增供应商角色</p>
     */
    public AddUserRoleResponse addUserRole(AddUserRoleRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.addUserRoleEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 采购平台新增供应商角色
     * Summary: 采购平台新增供应商角色</p>
     */
    public AddUserRoleResponse addUserRoleEx(AddUserRoleRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.user.role.add", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AddUserRoleResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 采购平台新增SKU
     * Summary: 采购平台新增SKU</p>
     */
    public AddGoodsSkuResponse addGoodsSku(AddGoodsSkuRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.addGoodsSkuEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 采购平台新增SKU
     * Summary: 采购平台新增SKU</p>
     */
    public AddGoodsSkuResponse addGoodsSkuEx(AddGoodsSkuRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.goods.sku.add", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AddGoodsSkuResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: Iotplatform-设备订单计费上传
     * Summary: Iotplatform-设备订单计费上传</p>
     */
    public PushMeterdataOrderResponse pushMeterdataOrder(PushMeterdataOrderRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushMeterdataOrderEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: Iotplatform-设备订单计费上传
     * Summary: Iotplatform-设备订单计费上传</p>
     */
    public PushMeterdataOrderResponse pushMeterdataOrderEx(PushMeterdataOrderRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.meterdata.order.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushMeterdataOrderResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 3c商品开通消息转发
     * Summary: 3c商品开通消息转发</p>
     */
    public OpenIotplantformProductResponse openIotplantformProduct(OpenIotplantformProductRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.openIotplantformProductEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 3c商品开通消息转发
     * Summary: 3c商品开通消息转发</p>
     */
    public OpenIotplantformProductResponse openIotplantformProductEx(OpenIotplantformProductRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotplantform.product.open", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OpenIotplantformProductResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 3c商品停止消息转发
     * Summary: 3c商品停止消息转发</p>
     */
    public StopIotplantformProductResponse stopIotplantformProduct(StopIotplantformProductRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.stopIotplantformProductEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 3c商品停止消息转发
     * Summary: 3c商品停止消息转发</p>
     */
    public StopIotplantformProductResponse stopIotplantformProductEx(StopIotplantformProductRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotplantform.product.stop", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StopIotplantformProductResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 3c商品恢复消息转发
     * Summary: 3c商品恢复消息转发</p>
     */
    public ResumeIotplantformProductResponse resumeIotplantformProduct(ResumeIotplantformProductRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.resumeIotplantformProductEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 3c商品恢复消息转发
     * Summary: 3c商品恢复消息转发</p>
     */
    public ResumeIotplantformProductResponse resumeIotplantformProductEx(ResumeIotplantformProductRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotplantform.product.resume", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ResumeIotplantformProductResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: P01 创建产品，一次性返回明文产品密钥
     * Summary: P01 创建产品，一次性返回明文产品密钥</p>
     */
    public CreateIotsuccessProductResponse createIotsuccessProduct(CreateIotsuccessProductRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createIotsuccessProductEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: P01 创建产品，一次性返回明文产品密钥
     * Summary: P01 创建产品，一次性返回明文产品密钥</p>
     */
    public CreateIotsuccessProductResponse createIotsuccessProductEx(CreateIotsuccessProductRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateIotsuccessProductResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: P02 产品详情，不含产品密钥
     * Summary: P02 产品详情，不含产品密钥</p>
     */
    public DetailIotsuccessProductResponse detailIotsuccessProduct(DetailIotsuccessProductRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailIotsuccessProductEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: P02 产品详情，不含产品密钥
     * Summary: P02 产品详情，不含产品密钥</p>
     */
    public DetailIotsuccessProductResponse detailIotsuccessProductEx(DetailIotsuccessProductRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailIotsuccessProductResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: P03 更新产品，至少一个可更新字段
     * Summary: P03 更新产品，至少一个可更新字段</p>
     */
    public UpdateIotsuccessProductResponse updateIotsuccessProduct(UpdateIotsuccessProductRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateIotsuccessProductEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: P03 更新产品，至少一个可更新字段
     * Summary: P03 更新产品，至少一个可更新字段</p>
     */
    public UpdateIotsuccessProductResponse updateIotsuccessProductEx(UpdateIotsuccessProductRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateIotsuccessProductResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: P04 当前租户产品列表
     * Summary: P04 当前租户产品列表</p>
     */
    public ListIotsuccessProductResponse listIotsuccessProduct(ListIotsuccessProductRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessProductEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: P04 当前租户产品列表
     * Summary: P04 当前租户产品列表</p>
     */
    public ListIotsuccessProductResponse listIotsuccessProductEx(ListIotsuccessProductRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessProductResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: P05 可选品类与服务形态、入网及激活组合
     * Summary: P05 可选品类与服务形态、入网及激活组合</p>
     */
    public ListIotsuccessProductCategoryResponse listIotsuccessProductCategory(ListIotsuccessProductCategoryRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessProductCategoryEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: P05 可选品类与服务形态、入网及激活组合
     * Summary: P05 可选品类与服务形态、入网及激活组合</p>
     */
    public ListIotsuccessProductCategoryResponse listIotsuccessProductCategoryEx(ListIotsuccessProductCategoryRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.category.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessProductCategoryResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: T01 只读全局模板基线
     * Summary: T01 只读全局模板基线</p>
     */
    public ListIotsuccessProductTemplateGlobalResponse listIotsuccessProductTemplateGlobal(ListIotsuccessProductTemplateGlobalRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessProductTemplateGlobalEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: T01 只读全局模板基线
     * Summary: T01 只读全局模板基线</p>
     */
    public ListIotsuccessProductTemplateGlobalResponse listIotsuccessProductTemplateGlobalEx(ListIotsuccessProductTemplateGlobalRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.global.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessProductTemplateGlobalResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: T02 从零或全局模板创建产品模板
     * Summary: T02 从零或全局模板创建产品模板</p>
     */
    public CreateIotsuccessProductTemplateResponse createIotsuccessProductTemplate(CreateIotsuccessProductTemplateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createIotsuccessProductTemplateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: T02 从零或全局模板创建产品模板
     * Summary: T02 从零或全局模板创建产品模板</p>
     */
    public CreateIotsuccessProductTemplateResponse createIotsuccessProductTemplateEx(CreateIotsuccessProductTemplateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateIotsuccessProductTemplateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: T03 产品模板列表与默认标记
     * Summary: T03 产品模板列表与默认标记</p>
     */
    public ListIotsuccessProductTemplateResponse listIotsuccessProductTemplate(ListIotsuccessProductTemplateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessProductTemplateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: T03 产品模板列表与默认标记
     * Summary: T03 产品模板列表与默认标记</p>
     */
    public ListIotsuccessProductTemplateResponse listIotsuccessProductTemplateEx(ListIotsuccessProductTemplateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessProductTemplateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: T04 模板全部配置
     * Summary: T04 模板全部配置</p>
     */
    public DetailIotsuccessProductTemplateResponse detailIotsuccessProductTemplate(DetailIotsuccessProductTemplateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailIotsuccessProductTemplateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: T04 模板全部配置
     * Summary: T04 模板全部配置</p>
     */
    public DetailIotsuccessProductTemplateResponse detailIotsuccessProductTemplateEx(DetailIotsuccessProductTemplateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailIotsuccessProductTemplateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: T05 更新模板语言、音色、角色、模型及语音参数
     * Summary: T05 更新模板语言、音色、角色、模型及语音参数</p>
     */
    public UpdateIotsuccessProductTemplateResponse updateIotsuccessProductTemplate(UpdateIotsuccessProductTemplateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateIotsuccessProductTemplateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: T05 更新模板语言、音色、角色、模型及语音参数
     * Summary: T05 更新模板语言、音色、角色、模型及语音参数</p>
     */
    public UpdateIotsuccessProductTemplateResponse updateIotsuccessProductTemplateEx(UpdateIotsuccessProductTemplateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateIotsuccessProductTemplateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: T06 默认模板需先切换，最后一个模板不可删
     * Summary: T06 默认模板需先切换，最后一个模板不可删</p>
     */
    public DeleteIotsuccessProductTemplateResponse deleteIotsuccessProductTemplate(DeleteIotsuccessProductTemplateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteIotsuccessProductTemplateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: T06 默认模板需先切换，最后一个模板不可删
     * Summary: T06 默认模板需先切换，最后一个模板不可删</p>
     */
    public DeleteIotsuccessProductTemplateResponse deleteIotsuccessProductTemplateEx(DeleteIotsuccessProductTemplateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteIotsuccessProductTemplateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: T07 设置唯一默认，只影响新激活设备
     * Summary: T07 设置唯一默认，只影响新激活设备</p>
     */
    public DefaultIotsuccessProductTemplateResponse defaultIotsuccessProductTemplate(DefaultIotsuccessProductTemplateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.defaultIotsuccessProductTemplateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: T07 设置唯一默认，只影响新激活设备
     * Summary: T07 设置唯一默认，只影响新激活设备</p>
     */
    public DefaultIotsuccessProductTemplateResponse defaultIotsuccessProductTemplateEx(DefaultIotsuccessProductTemplateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.template.default", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DefaultIotsuccessProductTemplateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: T08 按语言筛选可选音色
     * Summary: T08 按语言筛选可选音色</p>
     */
    public ListIotsuccessProductVoiceResponse listIotsuccessProductVoice(ListIotsuccessProductVoiceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessProductVoiceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: T08 按语言筛选可选音色
     * Summary: T08 按语言筛选可选音色</p>
     */
    public ListIotsuccessProductVoiceResponse listIotsuccessProductVoiceEx(ListIotsuccessProductVoiceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.voice.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessProductVoiceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: T09 按产品授权和地区筛选模型
     * Summary: T09 按产品授权和地区筛选模型</p>
     */
    public ListIotsuccessProductModelResponse listIotsuccessProductModel(ListIotsuccessProductModelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessProductModelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: T09 按产品授权和地区筛选模型
     * Summary: T09 按产品授权和地区筛选模型</p>
     */
    public ListIotsuccessProductModelResponse listIotsuccessProductModelEx(ListIotsuccessProductModelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.model.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessProductModelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: G01 官方、本租户及显式授权插件目录
     * Summary: G01 官方、本租户及显式授权插件目录</p>
     */
    public ListIotsuccessProductPluginStoreResponse listIotsuccessProductPluginStore(ListIotsuccessProductPluginStoreRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessProductPluginStoreEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: G01 官方、本租户及显式授权插件目录
     * Summary: G01 官方、本租户及显式授权插件目录</p>
     */
    public ListIotsuccessProductPluginStoreResponse listIotsuccessProductPluginStoreEx(ListIotsuccessProductPluginStoreRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.plugin.store.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessProductPluginStoreResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: G02 产品已绑定插件与生效状态
     * Summary: G02 产品已绑定插件与生效状态</p>
     */
    public ListIotsuccessProductPluginBindingResponse listIotsuccessProductPluginBinding(ListIotsuccessProductPluginBindingRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessProductPluginBindingEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: G02 产品已绑定插件与生效状态
     * Summary: G02 产品已绑定插件与生效状态</p>
     */
    public ListIotsuccessProductPluginBindingResponse listIotsuccessProductPluginBindingEx(ListIotsuccessProductPluginBindingRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.plugin.binding.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessProductPluginBindingResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
     * Summary: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds</p>
     */
    public BindIotsuccessProductPluginResponse bindIotsuccessProductPlugin(BindIotsuccessProductPluginRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.bindIotsuccessProductPluginEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
     * Summary: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds</p>
     */
    public BindIotsuccessProductPluginResponse bindIotsuccessProductPluginEx(BindIotsuccessProductPluginRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.plugin.bind", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new BindIotsuccessProductPluginResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: G04 高风险解绑，必须显式confirm=true
     * Summary: G04 高风险解绑，必须显式confirm=true</p>
     */
    public UnbindIotsuccessProductPluginResponse unbindIotsuccessProductPlugin(UnbindIotsuccessProductPluginRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.unbindIotsuccessProductPluginEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: G04 高风险解绑，必须显式confirm=true
     * Summary: G04 高风险解绑，必须显式confirm=true</p>
     */
    public UnbindIotsuccessProductPluginResponse unbindIotsuccessProductPluginEx(UnbindIotsuccessProductPluginRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.plugin.unbind", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UnbindIotsuccessProductPluginResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: G05 上传并解析Skill包，返回现有插件创建结果
     * Summary: G05 上传并解析Skill包，返回现有插件创建结果</p>
     */
    public UploadIotsuccessProductSkillResponse uploadIotsuccessProductSkill(UploadIotsuccessProductSkillRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadIotsuccessProductSkillEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: G05 上传并解析Skill包，返回现有插件创建结果
     * Summary: G05 上传并解析Skill包，返回现有插件创建结果</p>
     */
    public UploadIotsuccessProductSkillResponse uploadIotsuccessProductSkillEx(UploadIotsuccessProductSkillRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.skill.upload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadIotsuccessProductSkillResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: G06 按pluginId查询已有Skill资产状态
     * Summary: G06 按pluginId查询已有Skill资产状态</p>
     */
    public StatusIotsuccessProductSkillResponse statusIotsuccessProductSkill(StatusIotsuccessProductSkillRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.statusIotsuccessProductSkillEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: G06 按pluginId查询已有Skill资产状态
     * Summary: G06 按pluginId查询已有Skill资产状态</p>
     */
    public StatusIotsuccessProductSkillResponse statusIotsuccessProductSkillEx(StatusIotsuccessProductSkillRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.skill.status", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StatusIotsuccessProductSkillResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: G07 创建MCP站点，保存前校验
     * Summary: G07 创建MCP站点，保存前校验</p>
     */
    public CreateIotsuccessProductMcpResponse createIotsuccessProductMcp(CreateIotsuccessProductMcpRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createIotsuccessProductMcpEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: G07 创建MCP站点，保存前校验
     * Summary: G07 创建MCP站点，保存前校验</p>
     */
    public CreateIotsuccessProductMcpResponse createIotsuccessProductMcpEx(CreateIotsuccessProductMcpRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.mcp.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateIotsuccessProductMcpResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: G08 更新本租户MCP，headers整体替换，省略保持
     * Summary: G08 更新本租户MCP，headers整体替换，省略保持</p>
     */
    public UpdateIotsuccessProductMcpResponse updateIotsuccessProductMcp(UpdateIotsuccessProductMcpRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateIotsuccessProductMcpEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: G08 更新本租户MCP，headers整体替换，省略保持
     * Summary: G08 更新本租户MCP，headers整体替换，省略保持</p>
     */
    public UpdateIotsuccessProductMcpResponse updateIotsuccessProductMcpEx(UpdateIotsuccessProductMcpRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.mcp.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateIotsuccessProductMcpResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: G09 被产品或智能体引用不可删除
     * Summary: G09 被产品或智能体引用不可删除</p>
     */
    public DeleteIotsuccessProductMcpResponse deleteIotsuccessProductMcp(DeleteIotsuccessProductMcpRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteIotsuccessProductMcpEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: G09 被产品或智能体引用不可删除
     * Summary: G09 被产品或智能体引用不可删除</p>
     */
    public DeleteIotsuccessProductMcpResponse deleteIotsuccessProductMcpEx(DeleteIotsuccessProductMcpRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.mcp.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteIotsuccessProductMcpResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: G10 校验wss可达与鉴权，不持久化输入
     * Summary: G10 校验wss可达与鉴权，不持久化输入</p>
     */
    public ValidateIotsuccessProductMcpResponse validateIotsuccessProductMcp(ValidateIotsuccessProductMcpRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.validateIotsuccessProductMcpEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: G10 校验wss可达与鉴权，不持久化输入
     * Summary: G10 校验wss可达与鉴权，不持久化输入</p>
     */
    public ValidateIotsuccessProductMcpResponse validateIotsuccessProductMcpEx(ValidateIotsuccessProductMcpRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.mcp.validate", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ValidateIotsuccessProductMcpResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: D01 调用已有设备导入，返回成功/已有/无效名单
     * Summary: D01 调用已有设备导入，返回成功/已有/无效名单</p>
     */
    public ImportIotsuccessProductDeviceResponse importIotsuccessProductDevice(ImportIotsuccessProductDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.importIotsuccessProductDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: D01 调用已有设备导入，返回成功/已有/无效名单
     * Summary: D01 调用已有设备导入，返回成功/已有/无效名单</p>
     */
    public ImportIotsuccessProductDeviceResponse importIotsuccessProductDeviceEx(ImportIotsuccessProductDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.device.import", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ImportIotsuccessProductDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: D02 按产品和MAC查询当前注册状态
     * Summary: D02 按产品和MAC查询当前注册状态</p>
     */
    public StatusIotsuccessProductDeviceImportResponse statusIotsuccessProductDeviceImport(StatusIotsuccessProductDeviceImportRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.statusIotsuccessProductDeviceImportEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: D02 按产品和MAC查询当前注册状态
     * Summary: D02 按产品和MAC查询当前注册状态</p>
     */
    public StatusIotsuccessProductDeviceImportResponse statusIotsuccessProductDeviceImportEx(StatusIotsuccessProductDeviceImportRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.device.import.status", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StatusIotsuccessProductDeviceImportResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: K01 创建知识库
     * Summary: K01 创建知识库</p>
     */
    public CreateIotsuccessProductKnowledgebaseResponse createIotsuccessProductKnowledgebase(CreateIotsuccessProductKnowledgebaseRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createIotsuccessProductKnowledgebaseEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: K01 创建知识库
     * Summary: K01 创建知识库</p>
     */
    public CreateIotsuccessProductKnowledgebaseResponse createIotsuccessProductKnowledgebaseEx(CreateIotsuccessProductKnowledgebaseRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateIotsuccessProductKnowledgebaseResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: K02 按名称类型分页
     * Summary: K02 按名称类型分页</p>
     */
    public ListIotsuccessProductKnowledgebaseResponse listIotsuccessProductKnowledgebase(ListIotsuccessProductKnowledgebaseRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessProductKnowledgebaseEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: K02 按名称类型分页
     * Summary: K02 按名称类型分页</p>
     */
    public ListIotsuccessProductKnowledgebaseResponse listIotsuccessProductKnowledgebaseEx(ListIotsuccessProductKnowledgebaseRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessProductKnowledgebaseResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: K03 基本信息、内容统计、关联产品
     * Summary: K03 基本信息、内容统计、关联产品</p>
     */
    public DetailIotsuccessProductKnowledgebaseResponse detailIotsuccessProductKnowledgebase(DetailIotsuccessProductKnowledgebaseRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailIotsuccessProductKnowledgebaseEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: K03 基本信息、内容统计、关联产品
     * Summary: K03 基本信息、内容统计、关联产品</p>
     */
    public DetailIotsuccessProductKnowledgebaseResponse detailIotsuccessProductKnowledgebaseEx(DetailIotsuccessProductKnowledgebaseRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailIotsuccessProductKnowledgebaseResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: K04 更新名称描述
     * Summary: K04 更新名称描述</p>
     */
    public UpdateIotsuccessProductKnowledgebaseResponse updateIotsuccessProductKnowledgebase(UpdateIotsuccessProductKnowledgebaseRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateIotsuccessProductKnowledgebaseEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: K04 更新名称描述
     * Summary: K04 更新名称描述</p>
     */
    public UpdateIotsuccessProductKnowledgebaseResponse updateIotsuccessProductKnowledgebaseEx(UpdateIotsuccessProductKnowledgebaseRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateIotsuccessProductKnowledgebaseResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: K05 被产品绑定不可删
     * Summary: K05 被产品绑定不可删</p>
     */
    public DeleteIotsuccessProductKnowledgebaseResponse deleteIotsuccessProductKnowledgebase(DeleteIotsuccessProductKnowledgebaseRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteIotsuccessProductKnowledgebaseEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: K05 被产品绑定不可删
     * Summary: K05 被产品绑定不可删</p>
     */
    public DeleteIotsuccessProductKnowledgebaseResponse deleteIotsuccessProductKnowledgebaseEx(DeleteIotsuccessProductKnowledgebaseRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteIotsuccessProductKnowledgebaseResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: K06 创建已有知识文档并交给现有解析链
     * Summary: K06 创建已有知识文档并交给现有解析链</p>
     */
    public UploadIotsuccessProductKnowledgebaseContentResponse uploadIotsuccessProductKnowledgebaseContent(UploadIotsuccessProductKnowledgebaseContentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadIotsuccessProductKnowledgebaseContentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: K06 创建已有知识文档并交给现有解析链
     * Summary: K06 创建已有知识文档并交给现有解析链</p>
     */
    public UploadIotsuccessProductKnowledgebaseContentResponse uploadIotsuccessProductKnowledgebaseContentEx(UploadIotsuccessProductKnowledgebaseContentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.content.upload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadIotsuccessProductKnowledgebaseContentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: K07 按kbId/docId查询已有文档解析状态
     * Summary: K07 按kbId/docId查询已有文档解析状态</p>
     */
    public StatusIotsuccessProductKnowledgebaseContentResponse statusIotsuccessProductKnowledgebaseContent(StatusIotsuccessProductKnowledgebaseContentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.statusIotsuccessProductKnowledgebaseContentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: K07 按kbId/docId查询已有文档解析状态
     * Summary: K07 按kbId/docId查询已有文档解析状态</p>
     */
    public StatusIotsuccessProductKnowledgebaseContentResponse statusIotsuccessProductKnowledgebaseContentEx(StatusIotsuccessProductKnowledgebaseContentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.content.status", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StatusIotsuccessProductKnowledgebaseContentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: K08 调用已有文档删除与索引清理
     * Summary: K08 调用已有文档删除与索引清理</p>
     */
    public DeleteIotsuccessProductKnowledgebaseContentResponse deleteIotsuccessProductKnowledgebaseContent(DeleteIotsuccessProductKnowledgebaseContentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteIotsuccessProductKnowledgebaseContentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: K08 调用已有文档删除与索引清理
     * Summary: K08 调用已有文档删除与索引清理</p>
     */
    public DeleteIotsuccessProductKnowledgebaseContentResponse deleteIotsuccessProductKnowledgebaseContentEx(DeleteIotsuccessProductKnowledgebaseContentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.content.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteIotsuccessProductKnowledgebaseContentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: K09 关键词、意图、实体组合触发
     * Summary: K09 关键词、意图、实体组合触发</p>
     */
    public SetIotsuccessProductKnowledgebaseTriggerResponse setIotsuccessProductKnowledgebaseTrigger(SetIotsuccessProductKnowledgebaseTriggerRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.setIotsuccessProductKnowledgebaseTriggerEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: K09 关键词、意图、实体组合触发
     * Summary: K09 关键词、意图、实体组合触发</p>
     */
    public SetIotsuccessProductKnowledgebaseTriggerResponse setIotsuccessProductKnowledgebaseTriggerEx(SetIotsuccessProductKnowledgebaseTriggerRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.trigger.set", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SetIotsuccessProductKnowledgebaseTriggerResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: K10 已生效版本召回测试
     * Summary: K10 已生效版本召回测试</p>
     */
    public TestIotsuccessProductKnowledgebaseRecallResponse testIotsuccessProductKnowledgebaseRecall(TestIotsuccessProductKnowledgebaseRecallRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.testIotsuccessProductKnowledgebaseRecallEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: K10 已生效版本召回测试
     * Summary: K10 已生效版本召回测试</p>
     */
    public TestIotsuccessProductKnowledgebaseRecallResponse testIotsuccessProductKnowledgebaseRecallEx(TestIotsuccessProductKnowledgebaseRecallRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.recall.test", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new TestIotsuccessProductKnowledgebaseRecallResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: Q01 License码、激活状态、设备、消耗与剩余
     * Summary: Q01 License码、激活状态、设备、消耗与剩余</p>
     */
    public ListIotsuccessProductLicenseResponse listIotsuccessProductLicense(ListIotsuccessProductLicenseRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessProductLicenseEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: Q01 License码、激活状态、设备、消耗与剩余
     * Summary: Q01 License码、激活状态、设备、消耗与剩余</p>
     */
    public ListIotsuccessProductLicenseResponse listIotsuccessProductLicenseEx(ListIotsuccessProductLicenseRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.license.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessProductLicenseResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: Q02 额度总览，带单位和数据时间
     * Summary: Q02 额度总览，带单位和数据时间</p>
     */
    public OverviewIotsuccessProductQuotaResponse overviewIotsuccessProductQuota(OverviewIotsuccessProductQuotaRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.overviewIotsuccessProductQuotaEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: Q02 额度总览，带单位和数据时间
     * Summary: Q02 额度总览，带单位和数据时间</p>
     */
    public OverviewIotsuccessProductQuotaResponse overviewIotsuccessProductQuotaEx(OverviewIotsuccessProductQuotaRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.quota.overview", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OverviewIotsuccessProductQuotaResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
     * Summary: Q03 UTC+8日周月聚合，范围左闭右开不超过366天</p>
     */
    public ListIotsuccessProductQuotaConsumptionResponse listIotsuccessProductQuotaConsumption(ListIotsuccessProductQuotaConsumptionRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessProductQuotaConsumptionEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
     * Summary: Q03 UTC+8日周月聚合，范围左闭右开不超过366天</p>
     */
    public ListIotsuccessProductQuotaConsumptionResponse listIotsuccessProductQuotaConsumptionEx(ListIotsuccessProductQuotaConsumptionRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.quota.consumption.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessProductQuotaConsumptionResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: D02 按产品和MAC查询当前注册状态
     * Summary: D02 按产品和MAC查询当前注册状态</p>
     */
    public StatusIoaProductDeviceImportResponse statusIoaProductDeviceImport(StatusIoaProductDeviceImportRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.statusIoaProductDeviceImportEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: D02 按产品和MAC查询当前注册状态
     * Summary: D02 按产品和MAC查询当前注册状态</p>
     */
    public StatusIoaProductDeviceImportResponse statusIoaProductDeviceImportEx(StatusIoaProductDeviceImportRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.ioa.product.device.import.status", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StatusIoaProductDeviceImportResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: K10 按知识库分页查询文档列表（含解析状态）
     * Summary: K10 按知识库分页查询文档列表（含解析状态）</p>
     */
    public ListIotsuccessProductKnowledgebaseContentResponse listIotsuccessProductKnowledgebaseContent(ListIotsuccessProductKnowledgebaseContentRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessProductKnowledgebaseContentEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: K10 按知识库分页查询文档列表（含解析状态）
     * Summary: K10 按知识库分页查询文档列表（含解析状态）</p>
     */
    public ListIotsuccessProductKnowledgebaseContentResponse listIotsuccessProductKnowledgebaseContentEx(ListIotsuccessProductKnowledgebaseContentRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.product.knowledgebase.content.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessProductKnowledgebaseContentResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 专家定义分页列表（本客户可维护）
     * Summary: I-0166 专家定义分页列表（本客户可维护）</p>
     */
    public ListIotsuccessExpertResponse listIotsuccessExpert(ListIotsuccessExpertRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessExpertEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 专家定义分页列表（本客户可维护）
     * Summary: I-0166 专家定义分页列表（本客户可维护）</p>
     */
    public ListIotsuccessExpertResponse listIotsuccessExpertEx(ListIotsuccessExpertRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.expert.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessExpertResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 专家定义详情
     * Summary: I-0166 专家定义详情</p>
     */
    public DetailIotsuccessExpertResponse detailIotsuccessExpert(DetailIotsuccessExpertRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailIotsuccessExpertEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 专家定义详情
     * Summary: I-0166 专家定义详情</p>
     */
    public DetailIotsuccessExpertResponse detailIotsuccessExpertEx(DetailIotsuccessExpertRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.expert.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailIotsuccessExpertResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 可纳入专家的资产分页列表
     * Summary: I-0166 可纳入专家的资产分页列表</p>
     */
    public ListIotsuccessExpertAssetResponse listIotsuccessExpertAsset(ListIotsuccessExpertAssetRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listIotsuccessExpertAssetEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 可纳入专家的资产分页列表
     * Summary: I-0166 可纳入专家的资产分页列表</p>
     */
    public ListIotsuccessExpertAssetResponse listIotsuccessExpertAssetEx(ListIotsuccessExpertAssetRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.expert.asset.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListIotsuccessExpertAssetResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 创建专家定义
     * Summary: I-0166 创建专家定义</p>
     */
    public CreateIotsuccessExpertResponse createIotsuccessExpert(CreateIotsuccessExpertRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createIotsuccessExpertEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 创建专家定义
     * Summary: I-0166 创建专家定义</p>
     */
    public CreateIotsuccessExpertResponse createIotsuccessExpertEx(CreateIotsuccessExpertRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.expert.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateIotsuccessExpertResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 按修订号整体更新专家定义
     * Summary: I-0166 按修订号整体更新专家定义</p>
     */
    public UpdateIotsuccessExpertResponse updateIotsuccessExpert(UpdateIotsuccessExpertRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateIotsuccessExpertEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 按修订号整体更新专家定义
     * Summary: I-0166 按修订号整体更新专家定义</p>
     */
    public UpdateIotsuccessExpertResponse updateIotsuccessExpertEx(UpdateIotsuccessExpertRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.expert.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateIotsuccessExpertResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 启用或停用专家
     * Summary: I-0166 启用或停用专家</p>
     */
    public SetenabledIotsuccessExpertResponse setenabledIotsuccessExpert(SetenabledIotsuccessExpertRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.setenabledIotsuccessExpertEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 启用或停用专家
     * Summary: I-0166 启用或停用专家</p>
     */
    public SetenabledIotsuccessExpertResponse setenabledIotsuccessExpertEx(SetenabledIotsuccessExpertRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.expert.setenabled", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SetenabledIotsuccessExpertResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 申请专家包临时上传地址
     * Summary: I-0166 申请专家包临时上传地址</p>
     */
    public UploadIotsuccessExpertImportResponse uploadIotsuccessExpertImport(UploadIotsuccessExpertImportRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.uploadIotsuccessExpertImportEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 申请专家包临时上传地址
     * Summary: I-0166 申请专家包临时上传地址</p>
     */
    public UploadIotsuccessExpertImportResponse uploadIotsuccessExpertImportEx(UploadIotsuccessExpertImportRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.expert.import.upload", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UploadIotsuccessExpertImportResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 导入专家包（同请求号幂等）
     * Summary: I-0166 导入专家包（同请求号幂等）</p>
     */
    public ImportIotsuccessExpertResponse importIotsuccessExpert(ImportIotsuccessExpertRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.importIotsuccessExpertEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 导入专家包（同请求号幂等）
     * Summary: I-0166 导入专家包（同请求号幂等）</p>
     */
    public ImportIotsuccessExpertResponse importIotsuccessExpertEx(ImportIotsuccessExpertRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.expert.import", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ImportIotsuccessExpertResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 删除客户专家及其自有内置资产
     * Summary: I-0166 删除客户专家及其自有内置资产</p>
     */
    public DeleteIotsuccessExpertResponse deleteIotsuccessExpert(DeleteIotsuccessExpertRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteIotsuccessExpertEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: I-0166 删除客户专家及其自有内置资产
     * Summary: I-0166 删除客户专家及其自有内置资产</p>
     */
    public DeleteIotsuccessExpertResponse deleteIotsuccessExpertEx(DeleteIotsuccessExpertRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotsuccess.expert.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteIotsuccessExpertResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建数据模型
     * Summary: 创建数据模型</p>
     */
    public CreateDeviceDatamodelResponse createDeviceDatamodel(CreateDeviceDatamodelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDeviceDatamodelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建数据模型
     * Summary: 创建数据模型</p>
     */
    public CreateDeviceDatamodelResponse createDeviceDatamodelEx(CreateDeviceDatamodelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.datamodel.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDeviceDatamodelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取数据模型
     * Summary: 获取数据模型</p>
     */
    public GetDeviceDatamodelResponse getDeviceDatamodel(GetDeviceDatamodelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDeviceDatamodelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取数据模型
     * Summary: 获取数据模型</p>
     */
    public GetDeviceDatamodelResponse getDeviceDatamodelEx(GetDeviceDatamodelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.datamodel.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDeviceDatamodelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 注册设备
     * Summary: 注册设备</p>
     */
    public ImportDeviceResponse importDevice(ImportDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.importDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 注册设备
     * Summary: 注册设备</p>
     */
    public ImportDeviceResponse importDeviceEx(ImportDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.import", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ImportDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过chainId获取设备详情
     * Summary: 通过chainId获取设备详情</p>
     */
    public GetDeviceBychainidResponse getDeviceBychainid(GetDeviceBychainidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDeviceBychainidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过chainId获取设备详情
     * Summary: 通过chainId获取设备详情</p>
     */
    public GetDeviceBychainidResponse getDeviceBychainidEx(GetDeviceBychainidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.bychainid.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDeviceBychainidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过deviceId获取设备详情
     * Summary: 通过deviceId获取设备详情</p>
     */
    public GetDeviceBydeviceidResponse getDeviceBydeviceid(GetDeviceBydeviceidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDeviceBydeviceidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过deviceId获取设备详情
     * Summary: 通过deviceId获取设备详情</p>
     */
    public GetDeviceBydeviceidResponse getDeviceBydeviceidEx(GetDeviceBydeviceidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.bydeviceid.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDeviceBydeviceidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过场景码列举设备
     * Summary: 通过场景码列举设备</p>
     */
    public ListDeviceBysceneResponse listDeviceByscene(ListDeviceBysceneRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listDeviceBysceneEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过场景码列举设备
     * Summary: 通过场景码列举设备</p>
     */
    public ListDeviceBysceneResponse listDeviceBysceneEx(ListDeviceBysceneRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.byscene.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListDeviceBysceneResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新设备信息
     * Summary: 更新设备信息</p>
     */
    public UpdateDeviceInfoResponse updateDeviceInfo(UpdateDeviceInfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateDeviceInfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新设备信息
     * Summary: 更新设备信息</p>
     */
    public UpdateDeviceInfoResponse updateDeviceInfoEx(UpdateDeviceInfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.info.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateDeviceInfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 免签名注册设备
     * Summary: 免签名注册设备</p>
     */
    public CreateDistributedeviceBydeviceidResponse createDistributedeviceBydeviceid(CreateDistributedeviceBydeviceidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDistributedeviceBydeviceidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 免签名注册设备
     * Summary: 免签名注册设备</p>
     */
    public CreateDistributedeviceBydeviceidResponse createDistributedeviceBydeviceidEx(CreateDistributedeviceBydeviceidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.bydeviceid.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDistributedeviceBydeviceidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过链上设备Id发行
     * Summary: 通过链上设备Id发行</p>
     */
    public CreateDistributedeviceBychainidResponse createDistributedeviceBychainid(CreateDistributedeviceBychainidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDistributedeviceBychainidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过链上设备Id发行
     * Summary: 通过链上设备Id发行</p>
     */
    public CreateDistributedeviceBychainidResponse createDistributedeviceBychainidEx(CreateDistributedeviceBychainidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.bychainid.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDistributedeviceBychainidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 替换发行设备
     * Summary: 替换发行设备</p>
     */
    public ReplaceDistributedeviceBychainidResponse replaceDistributedeviceBychainid(ReplaceDistributedeviceBychainidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.replaceDistributedeviceBychainidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 替换发行设备
     * Summary: 替换发行设备</p>
     */
    public ReplaceDistributedeviceBychainidResponse replaceDistributedeviceBychainidEx(ReplaceDistributedeviceBychainidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.bychainid.replace", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ReplaceDistributedeviceBychainidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传单个设备所产生的设备数据 
     * Summary: 上传设备数据</p>
     */
    public SendCollectorBychainidResponse sendCollectorBychainid(SendCollectorBychainidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.sendCollectorBychainidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传单个设备所产生的设备数据 
     * Summary: 上传设备数据</p>
     */
    public SendCollectorBychainidResponse sendCollectorBychainidEx(SendCollectorBychainidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.collector.bychainid.send", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SendCollectorBychainidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过Id获取发行设备
     * Summary: 通过Id获取发行设备</p>
     */
    public GetDistributedeviceBychainidResponse getDistributedeviceBychainid(GetDistributedeviceBychainidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDistributedeviceBychainidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过Id获取发行设备
     * Summary: 通过Id获取发行设备</p>
     */
    public GetDistributedeviceBychainidResponse getDistributedeviceBychainidEx(GetDistributedeviceBychainidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.bychainid.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDistributedeviceBychainidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过场景码列举发行设备
     * Summary: 通过场景码列举发行设备</p>
     */
    public ListDistributedeviceBysceneResponse listDistributedeviceByscene(ListDistributedeviceBysceneRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listDistributedeviceBysceneEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过场景码列举发行设备
     * Summary: 通过场景码列举发行设备</p>
     */
    public ListDistributedeviceBysceneResponse listDistributedeviceBysceneEx(ListDistributedeviceBysceneRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.byscene.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListDistributedeviceBysceneResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建消费者
     * Summary: 创建消费者</p>
     */
    public CreateConsumerResponse createConsumer(CreateConsumerRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createConsumerEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建消费者
     * Summary: 创建消费者</p>
     */
    public CreateConsumerResponse createConsumerEx(CreateConsumerRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.consumer.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateConsumerResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 消费者订阅
     * Summary: 消费者订阅</p>
     */
    public SetConsumerSubscribeResponse setConsumerSubscribe(SetConsumerSubscribeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.setConsumerSubscribeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 消费者订阅
     * Summary: 消费者订阅</p>
     */
    public SetConsumerSubscribeResponse setConsumerSubscribeEx(SetConsumerSubscribeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.consumer.subscribe.set", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SetConsumerSubscribeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 消费者取消订阅设备
     * Summary: 消费者取消订阅设备</p>
     */
    public SetConsumerUnsubscribeResponse setConsumerUnsubscribe(SetConsumerUnsubscribeRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.setConsumerUnsubscribeEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 消费者取消订阅设备
     * Summary: 消费者取消订阅设备</p>
     */
    public SetConsumerUnsubscribeResponse setConsumerUnsubscribeEx(SetConsumerUnsubscribeRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.consumer.unsubscribe.set", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SetConsumerUnsubscribeResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 消费者获取数据
     * Summary: 消费者获取数据</p>
     */
    public PullConsumerDatasourceResponse pullConsumerDatasource(PullConsumerDatasourceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pullConsumerDatasourceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 消费者获取数据
     * Summary: 消费者获取数据</p>
     */
    public PullConsumerDatasourceResponse pullConsumerDatasourceEx(PullConsumerDatasourceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.consumer.datasource.pull", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PullConsumerDatasourceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过设备id获取发行设备详情
     * Summary: 通过设备id获取发行设备详情</p>
     */
    public GetDistributedeviceBydeviceidResponse getDistributedeviceBydeviceid(GetDistributedeviceBydeviceidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDistributedeviceBydeviceidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过设备id获取发行设备详情
     * Summary: 通过设备id获取发行设备详情</p>
     */
    public GetDistributedeviceBydeviceidResponse getDistributedeviceBydeviceidEx(GetDistributedeviceBydeviceidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.bydeviceid.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDistributedeviceBydeviceidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过发行id获取设备
     * Summary: 通过发行id获取设备</p>
     */
    public GetDistributedeviceBydisidResponse getDistributedeviceBydisid(GetDistributedeviceBydisidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDistributedeviceBydisidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过发行id获取设备
     * Summary: 通过发行id获取设备</p>
     */
    public GetDistributedeviceBydisidResponse getDistributedeviceBydisidEx(GetDistributedeviceBydisidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.bydisid.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDistributedeviceBydisidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 注册外围设备
     * Summary: 注册外围设备</p>
     */
    public ImportPeripheralResponse importPeripheral(ImportPeripheralRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.importPeripheralEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 注册外围设备
     * Summary: 注册外围设备</p>
     */
    public ImportPeripheralResponse importPeripheralEx(ImportPeripheralRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.peripheral.import", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ImportPeripheralResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过链上外围设备ID获取详情
     * Summary: 通过链上外围设备ID获取详情</p>
     */
    public GetPeripheralBychainperipheralidResponse getPeripheralBychainperipheralid(GetPeripheralBychainperipheralidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getPeripheralBychainperipheralidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过链上外围设备ID获取详情
     * Summary: 通过链上外围设备ID获取详情</p>
     */
    public GetPeripheralBychainperipheralidResponse getPeripheralBychainperipheralidEx(GetPeripheralBychainperipheralidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.peripheral.bychainperipheralid.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetPeripheralBychainperipheralidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过外围设备ID获取详情
     * Summary: 通过外围设备ID获取详情</p>
     */
    public GetPeripheralByperipheralidResponse getPeripheralByperipheralid(GetPeripheralByperipheralidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getPeripheralByperipheralidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过外围设备ID获取详情
     * Summary: 通过外围设备ID获取详情</p>
     */
    public GetPeripheralByperipheralidResponse getPeripheralByperipheralidEx(GetPeripheralByperipheralidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.peripheral.byperipheralid.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetPeripheralByperipheralidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据场景列举外围设备
     * Summary: 根据场景列举外围设备</p>
     */
    public ListPeripheralBysceneResponse listPeripheralByscene(ListPeripheralBysceneRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listPeripheralBysceneEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据场景列举外围设备
     * Summary: 根据场景列举外围设备</p>
     */
    public ListPeripheralBysceneResponse listPeripheralBysceneEx(ListPeripheralBysceneRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.peripheral.byscene.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListPeripheralBysceneResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过外围设备Id发行
     * Summary: 通过外围设备Id发行</p>
     */
    public CreateDistributedeviceByperipheralidResponse createDistributedeviceByperipheralid(CreateDistributedeviceByperipheralidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDistributedeviceByperipheralidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过外围设备Id发行
     * Summary: 通过外围设备Id发行</p>
     */
    public CreateDistributedeviceByperipheralidResponse createDistributedeviceByperipheralidEx(CreateDistributedeviceByperipheralidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.byperipheralid.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDistributedeviceByperipheralidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过链上外围设备Id发行
     * Summary: 通过链上外围设备Id发行</p>
     */
    public CreateDistributedeviceBychainperipheralidResponse createDistributedeviceBychainperipheralid(CreateDistributedeviceBychainperipheralidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDistributedeviceBychainperipheralidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过链上外围设备Id发行
     * Summary: 通过链上外围设备Id发行</p>
     */
    public CreateDistributedeviceBychainperipheralidResponse createDistributedeviceBychainperipheralidEx(CreateDistributedeviceBychainperipheralidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.bychainperipheralid.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDistributedeviceBychainperipheralidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 替换发行外围设备 by 链上外围设备ID
     * Summary: 替换发行外围设备 by 链上外围设备ID</p>
     */
    public ReplaceDistributedeviceBychainperipheralidResponse replaceDistributedeviceBychainperipheralid(ReplaceDistributedeviceBychainperipheralidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.replaceDistributedeviceBychainperipheralidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 替换发行外围设备 by 链上外围设备ID
     * Summary: 替换发行外围设备 by 链上外围设备ID</p>
     */
    public ReplaceDistributedeviceBychainperipheralidResponse replaceDistributedeviceBychainperipheralidEx(ReplaceDistributedeviceBychainperipheralidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.bychainperipheralid.replace", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ReplaceDistributedeviceBychainperipheralidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据场景列举发行外围设备
     * Summary: 根据场景列举发行外围设备</p>
     */
    public ListDistributedeviceByperipheralsceneResponse listDistributedeviceByperipheralscene(ListDistributedeviceByperipheralsceneRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listDistributedeviceByperipheralsceneEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据场景列举发行外围设备
     * Summary: 根据场景列举发行外围设备</p>
     */
    public ListDistributedeviceByperipheralsceneResponse listDistributedeviceByperipheralsceneEx(ListDistributedeviceByperipheralsceneRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.byperipheralscene.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListDistributedeviceByperipheralsceneResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过外围设备ID获取发行外围设备信息
     * Summary: 通过外围设备ID获取发行外围设备信息</p>
     */
    public GetDistributedeviceByperipheralidResponse getDistributedeviceByperipheralid(GetDistributedeviceByperipheralidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getDistributedeviceByperipheralidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过外围设备ID获取发行外围设备信息
     * Summary: 通过外围设备ID获取发行外围设备信息</p>
     */
    public GetDistributedeviceByperipheralidResponse getDistributedeviceByperipheralidEx(GetDistributedeviceByperipheralidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.byperipheralid.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetDistributedeviceByperipheralidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 发行设备by_devcie
     * Summary: 发行设备by_devcie</p>
     */
    public CreateDistributedeviceBydeviceResponse createDistributedeviceBydevice(CreateDistributedeviceBydeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDistributedeviceBydeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 发行设备by_devcie
     * Summary: 发行设备by_devcie</p>
     */
    public CreateDistributedeviceBydeviceResponse createDistributedeviceBydeviceEx(CreateDistributedeviceBydeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.bydevice.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDistributedeviceBydeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 远程任务创建
     * Summary: 远程任务创建</p>
     */
    public CreateTaskResponse createTask(CreateTaskRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createTaskEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 远程任务创建
     * Summary: 远程任务创建</p>
     */
    public CreateTaskResponse createTaskEx(CreateTaskRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.task.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateTaskResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 远程任务查询
     * Summary: 远程任务查询</p>
     */
    public QueryTaskResponse queryTask(QueryTaskRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryTaskEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 远程任务查询
     * Summary: 远程任务查询</p>
     */
    public QueryTaskResponse queryTaskEx(QueryTaskRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.task.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryTaskResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 分析数据查询
     * Summary: 分析数据查询</p>
     */
    public QueryAnalysisResponse queryAnalysis(QueryAnalysisRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAnalysisEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 分析数据查询
     * Summary: 分析数据查询</p>
     */
    public QueryAnalysisResponse queryAnalysisEx(QueryAnalysisRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.analysis.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAnalysisResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传数据mul（可能是多个不同的设备分别产生的多条数据）
     * Summary: 上传设备数据mul</p>
     */
    public SendCollectorBychainidmulResponse sendCollectorBychainidmul(SendCollectorBychainidmulRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.sendCollectorBychainidmulEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传数据mul（可能是多个不同的设备分别产生的多条数据）
     * Summary: 上传设备数据mul</p>
     */
    public SendCollectorBychainidmulResponse sendCollectorBychainidmulEx(SendCollectorBychainidmulRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.collector.bychainidmul.send", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SendCollectorBychainidmulResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传设备业务数据
     * Summary: 上传设备业务数据</p>
     */
    public SendCollectorDevicebizdataResponse sendCollectorDevicebizdata(SendCollectorDevicebizdataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.sendCollectorDevicebizdataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传设备业务数据
     * Summary: 上传设备业务数据</p>
     */
    public SendCollectorDevicebizdataResponse sendCollectorDevicebizdataEx(SendCollectorDevicebizdataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.collector.devicebizdata.send", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SendCollectorDevicebizdataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新设备信息by_devcie
     * Summary: 更新设备信息by_devcie</p>
     */
    public UpdateDeviceInfobydeviceResponse updateDeviceInfobydevice(UpdateDeviceInfobydeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateDeviceInfobydeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新设备信息by_devcie
     * Summary: 更新设备信息by_devcie</p>
     */
    public UpdateDeviceInfobydeviceResponse updateDeviceInfobydeviceEx(UpdateDeviceInfobydeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.infobydevice.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateDeviceInfobydeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 下线设备
     * Summary: 下线设备</p>
     */
    public OfflineDeviceResponse offlineDevice(OfflineDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.offlineDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 下线设备
     * Summary: 下线设备</p>
     */
    public OfflineDeviceResponse offlineDeviceEx(OfflineDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.offline", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OfflineDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 申请MQTT token
     * Summary: 申请MQTT token</p>
     */
    public ApplyMqtokenResponse applyMqtoken(ApplyMqtokenRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.applyMqtokenEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 申请MQTT token
     * Summary: 申请MQTT token</p>
     */
    public ApplyMqtokenResponse applyMqtokenEx(ApplyMqtokenRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.mqtoken.apply", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ApplyMqtokenResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询设备所注册的公钥是否正确
     * Summary: 查询注册信息</p>
     */
    public QueryDeviceRegistrationResponse queryDeviceRegistration(QueryDeviceRegistrationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDeviceRegistrationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询设备所注册的公钥是否正确
     * Summary: 查询注册信息</p>
     */
    public QueryDeviceRegistrationResponse queryDeviceRegistrationEx(QueryDeviceRegistrationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.registration.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDeviceRegistrationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 设备异常上报
     * Summary: 设备异常上报</p>
     */
    public AddAbnormalResponse addAbnormal(AddAbnormalRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.addAbnormalEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 设备异常上报
     * Summary: 设备异常上报</p>
     */
    public AddAbnormalResponse addAbnormalEx(AddAbnormalRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.abnormal.add", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AddAbnormalResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 设备下线后，可通过此接口重新上线
     * Summary: 设置设备状态为上线</p>
     */
    public OnlineDeviceResponse onlineDevice(OnlineDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.onlineDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 设备下线后，可通过此接口重新上线
     * Summary: 设置设备状态为上线</p>
     */
    public OnlineDeviceResponse onlineDeviceEx(OnlineDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.online", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OnlineDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 注销设备
     * Summary: 注销设备</p>
     */
    public OfflineDeviceByunregisterResponse offlineDeviceByunregister(OfflineDeviceByunregisterRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.offlineDeviceByunregisterEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 注销设备
     * Summary: 注销设备</p>
     */
    public OfflineDeviceByunregisterResponse offlineDeviceByunregisterEx(OfflineDeviceByunregisterRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.byunregister.offline", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new OfflineDeviceByunregisterResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 标签状态查询
     * Summary: 标签状态查询</p>
     */
    public QueryLabelTraceResponse queryLabelTrace(QueryLabelTraceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryLabelTraceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 标签状态查询
     * Summary: 标签状态查询</p>
     */
    public QueryLabelTraceResponse queryLabelTraceEx(QueryLabelTraceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.label.trace.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryLabelTraceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 标签流转状态同步
     * Summary: 标签流转状态同步</p>
     */
    public SyncLabelTransferResponse syncLabelTransfer(SyncLabelTransferRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.syncLabelTransferEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 标签流转状态同步
     * Summary: 标签流转状态同步</p>
     */
    public SyncLabelTransferResponse syncLabelTransferEx(SyncLabelTransferRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.label.transfer.sync", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SyncLabelTransferResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 标签资产绑定
     * Summary: 标签资产绑定</p>
     */
    public AddLabelAssetResponse addLabelAsset(AddLabelAssetRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.addLabelAssetEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 标签资产绑定
     * Summary: 标签资产绑定</p>
     */
    public AddLabelAssetResponse addLabelAssetEx(AddLabelAssetRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.label.asset.add", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AddLabelAssetResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过tx_hash查询上链信息
     * Summary: 链上信息查询</p>
     */
    public QueryDataBytxhashResponse queryDataBytxhash(QueryDataBytxhashRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDataBytxhashEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过tx_hash查询上链信息
     * Summary: 链上信息查询</p>
     */
    public QueryDataBytxhashResponse queryDataBytxhashEx(QueryDataBytxhashRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.data.bytxhash.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDataBytxhashResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据taskId 执行未处理的任务
     * Summary: 执行未处理的任务</p>
     */
    public ExecUnprocessedTaskResponse execUnprocessedTask(ExecUnprocessedTaskRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execUnprocessedTaskEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据taskId 执行未处理的任务
     * Summary: 执行未处理的任务</p>
     */
    public ExecUnprocessedTaskResponse execUnprocessedTaskEx(ExecUnprocessedTaskRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.unprocessed.task.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecUnprocessedTaskResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传汇总数据
     * Summary: 上传汇总数据</p>
     */
    public SendCollectorSummarydataResponse sendCollectorSummarydata(SendCollectorSummarydataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.sendCollectorSummarydataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上传汇总数据
     * Summary: 上传汇总数据</p>
     */
    public SendCollectorSummarydataResponse sendCollectorSummarydataEx(SendCollectorSummarydataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.collector.summarydata.send", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SendCollectorSummarydataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据请求体内容保存密钥
     * Summary: 保存公钥</p>
     */
    public AddCertificateResponse addCertificate(AddCertificateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.addCertificateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据请求体内容保存密钥
     * Summary: 保存公钥</p>
     */
    public AddCertificateResponse addCertificateEx(AddCertificateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.certificate.add", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AddCertificateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 新增租户
     * Summary: 新增租户</p>
     */
    public AddTenantResponse addTenant(AddTenantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.addTenantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 新增租户
     * Summary: 新增租户</p>
     */
    public AddTenantResponse addTenantEx(AddTenantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.tenant.add", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AddTenantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 新增场景码
     * Summary: 新增场景码</p>
     */
    public AddSceneResponse addScene(AddSceneRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.addSceneEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 新增场景码
     * Summary: 新增场景码</p>
     */
    public AddSceneResponse addSceneEx(AddSceneRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.scene.add", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AddSceneResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 部署场景合同
     * Summary: 部署场景合同</p>
     */
    public DeploySceneResponse deployScene(DeploySceneRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deploySceneEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 部署场景合同
     * Summary: 部署场景合同</p>
     */
    public DeploySceneResponse deploySceneEx(DeploySceneRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.scene.deploy", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeploySceneResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 新增sdk
     * Summary: 新增sdk</p>
     */
    public AddSdkResponse addSdk(AddSdkRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.addSdkEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 新增sdk
     * Summary: 新增sdk</p>
     */
    public AddSdkResponse addSdkEx(AddSdkRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.sdk.add", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AddSdkResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新sdk
     * Summary: 更新sdk</p>
     */
    public UpdateSdkResponse updateSdk(UpdateSdkRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateSdkEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新sdk
     * Summary: 更新sdk</p>
     */
    public UpdateSdkResponse updateSdkEx(UpdateSdkRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.sdk.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateSdkResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 新增productKey
     * Summary: 新增productKey</p>
     */
    public AddProductkeyResponse addProductkey(AddProductkeyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.addProductkeyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 新增productKey
     * Summary: 新增productKey</p>
     */
    public AddProductkeyResponse addProductkeyEx(AddProductkeyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.productkey.add", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AddProductkeyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新productKey
     * Summary: 更新productKey</p>
     */
    public UpdateProductkeyResponse updateProductkey(UpdateProductkeyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateProductkeyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新productKey
     * Summary: 更新productKey</p>
     */
    public UpdateProductkeyResponse updateProductkeyEx(UpdateProductkeyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.productkey.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateProductkeyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新租户
     * Summary: 更新租户</p>
     */
    public UpdateTenantResponse updateTenant(UpdateTenantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateTenantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新租户
     * Summary: 更新租户</p>
     */
    public UpdateTenantResponse updateTenantEx(UpdateTenantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.tenant.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateTenantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新场景码
     * Summary: 更新场景码</p>
     */
    public UpdateSceneResponse updateScene(UpdateSceneRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateSceneEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新场景码
     * Summary: 更新场景码</p>
     */
    public UpdateSceneResponse updateSceneEx(UpdateSceneRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.scene.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateSceneResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 上报标签流转的异步接口，是 blockchain.bot.label.transfer.sync的异步接口版本
     * Summary: 上报标签流转的异步接口</p>
     */
    public SendLabelTransferonasyncResponse sendLabelTransferonasync(SendLabelTransferonasyncRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.sendLabelTransferonasyncEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上报标签流转的异步接口，是 blockchain.bot.label.transfer.sync的异步接口版本
     * Summary: 上报标签流转的异步接口</p>
     */
    public SendLabelTransferonasyncResponse sendLabelTransferonasyncEx(SendLabelTransferonasyncRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.label.transferonasync.send", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SendLabelTransferonasyncResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 调用异步接口后，在reponsePeriod 天内，可调用此接口查询异步接口的执行结果 
     * Summary: 异步接口结果查询</p>
     */
    public QueryAsyncRequestResponse queryAsyncRequest(QueryAsyncRequestRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAsyncRequestEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 调用异步接口后，在reponsePeriod 天内，可调用此接口查询异步接口的执行结果 
     * Summary: 异步接口结果查询</p>
     */
    public QueryAsyncRequestResponse queryAsyncRequestEx(QueryAsyncRequestRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.async.request.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAsyncRequestResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询租户
     * Summary: 分页查询租户</p>
     */
    public PagequeryTenantResponse pagequeryTenant(PagequeryTenantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryTenantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询租户
     * Summary: 分页查询租户</p>
     */
    public PagequeryTenantResponse pagequeryTenantEx(PagequeryTenantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.tenant.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryTenantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询场景码
     * Summary: 分页查询场景码</p>
     */
    public PagequerySceneResponse pagequeryScene(PagequerySceneRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequerySceneEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询场景码
     * Summary: 分页查询场景码</p>
     */
    public PagequerySceneResponse pagequerySceneEx(PagequerySceneRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.scene.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequerySceneResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询sdk
     * Summary: 分页查询sdk</p>
     */
    public PagequerySdkResponse pagequerySdk(PagequerySdkRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequerySdkEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询sdk
     * Summary: 分页查询sdk</p>
     */
    public PagequerySdkResponse pagequerySdkEx(PagequerySdkRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.sdk.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequerySdkResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询productKey
     * Summary: 分页查询productKey</p>
     */
    public PagequeryProductkeyResponse pagequeryProductkey(PagequeryProductkeyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryProductkeyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询productKey
     * Summary: 分页查询productKey</p>
     */
    public PagequeryProductkeyResponse pagequeryProductkeyEx(PagequeryProductkeyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.productkey.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryProductkeyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询校验失败的数据
     * Summary: 分页查询校验失败的数据</p>
     */
    public PagequeryDataverifyFailureResponse pagequeryDataverifyFailure(PagequeryDataverifyFailureRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryDataverifyFailureEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询校验失败的数据
     * Summary: 分页查询校验失败的数据</p>
     */
    public PagequeryDataverifyFailureResponse pagequeryDataverifyFailureEx(PagequeryDataverifyFailureRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.dataverify.failure.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryDataverifyFailureResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description:  新增告警策略
     * Summary:  新增告警策略</p>
     */
    public AddAlertStrategyResponse addAlertStrategy(AddAlertStrategyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.addAlertStrategyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description:  新增告警策略
     * Summary:  新增告警策略</p>
     */
    public AddAlertStrategyResponse addAlertStrategyEx(AddAlertStrategyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.alert.strategy.add", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new AddAlertStrategyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新告警策略接口
     * Summary: 更新告警策略接口</p>
     */
    public UpdateAlertStrategyResponse updateAlertStrategy(UpdateAlertStrategyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateAlertStrategyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新告警策略接口
     * Summary: 更新告警策略接口</p>
     */
    public UpdateAlertStrategyResponse updateAlertStrategyEx(UpdateAlertStrategyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.alert.strategy.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateAlertStrategyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询告警策略接口
     * Summary: 分页查询告警策略接口</p>
     */
    public PagequeryAlertStrategyResponse pagequeryAlertStrategy(PagequeryAlertStrategyRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryAlertStrategyEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询告警策略接口
     * Summary: 分页查询告警策略接口</p>
     */
    public PagequeryAlertStrategyResponse pagequeryAlertStrategyEx(PagequeryAlertStrategyRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.alert.strategy.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryAlertStrategyResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 标签流转状态同步（元数据，无签名）
     * Summary: 标签流转状态同步（元数据，无签名）</p>
     */
    public SyncLabelTransferrawResponse syncLabelTransferraw(SyncLabelTransferrawRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.syncLabelTransferrawEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 标签流转状态同步（元数据，无签名）
     * Summary: 标签流转状态同步（元数据，无签名）</p>
     */
    public SyncLabelTransferrawResponse syncLabelTransferrawEx(SyncLabelTransferrawRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.label.transferraw.sync", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SyncLabelTransferrawResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 上报标签流转的异步接口（元数据，无签名），是 blockchain.bot.label.transferraw.sync的异步接口版本
     * Summary: 上报标签流转的异步接口（元数据，无签名）</p>
     */
    public SendLabelTransferrawonasyncResponse sendLabelTransferrawonasync(SendLabelTransferrawonasyncRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.sendLabelTransferrawonasyncEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 上报标签流转的异步接口（元数据，无签名），是 blockchain.bot.label.transferraw.sync的异步接口版本
     * Summary: 上报标签流转的异步接口（元数据，无签名）</p>
     */
    public SendLabelTransferrawonasyncResponse sendLabelTransferrawonasyncEx(SendLabelTransferrawonasyncRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.label.transferrawonasync.send", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SendLabelTransferrawonasyncResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据接口名和关键key（deviceId等）, 查询验收已对接的数据
     * Summary: 查询验收已对接的数据</p>
     */
    public QueryDockedDataResponse queryDockedData(QueryDockedDataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDockedDataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据接口名和关键key（deviceId等）, 查询验收已对接的数据
     * Summary: 查询验收已对接的数据</p>
     */
    public QueryDockedDataResponse queryDockedDataEx(QueryDockedDataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.docked.data.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDockedDataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建实体关联关系
     * Summary: 创建实体关联关系</p>
     */
    public CreateDeviceRelationResponse createDeviceRelation(CreateDeviceRelationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDeviceRelationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建实体关联关系
     * Summary: 创建实体关联关系</p>
     */
    public CreateDeviceRelationResponse createDeviceRelationEx(CreateDeviceRelationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.relation.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDeviceRelationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 删除实体关联关系
     * Summary: 删除实体关联关系</p>
     */
    public DeleteDeviceRelationResponse deleteDeviceRelation(DeleteDeviceRelationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deleteDeviceRelationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 删除实体关联关系
     * Summary: 删除实体关联关系</p>
     */
    public DeleteDeviceRelationResponse deleteDeviceRelationEx(DeleteDeviceRelationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.relation.delete", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeleteDeviceRelationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 推送单个设备所产生的设备数据
     * Summary: 推送设备数据</p>
     */
    public PushCollectotBychainidResponse pushCollectotBychainid(PushCollectotBychainidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pushCollectotBychainidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 推送单个设备所产生的设备数据
     * Summary: 推送设备数据</p>
     */
    public PushCollectotBychainidResponse pushCollectotBychainidEx(PushCollectotBychainidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.collectot.bychainid.push", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PushCollectotBychainidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 推送设备状态变更信息
     * Summary: 推送设备状态变更信息</p>
     */
    public NotifyPullstrategyChangestatusResponse notifyPullstrategyChangestatus(NotifyPullstrategyChangestatusRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.notifyPullstrategyChangestatusEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 推送设备状态变更信息
     * Summary: 推送设备状态变更信息</p>
     */
    public NotifyPullstrategyChangestatusResponse notifyPullstrategyChangestatusEx(NotifyPullstrategyChangestatusRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.pullstrategy.changestatus.notify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new NotifyPullstrategyChangestatusResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 推送订单信息
     * Summary: 推送订单信息</p>
     */
    public NotifyPullstrategyChargeorderinfoResponse notifyPullstrategyChargeorderinfo(NotifyPullstrategyChargeorderinfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.notifyPullstrategyChargeorderinfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 推送订单信息
     * Summary: 推送订单信息</p>
     */
    public NotifyPullstrategyChargeorderinfoResponse notifyPullstrategyChargeorderinfoEx(NotifyPullstrategyChargeorderinfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.pullstrategy.chargeorderinfo.notify", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new NotifyPullstrategyChargeorderinfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 菜鸟设备监控信息获取
     * Summary: 菜鸟设备监控信息获取</p>
     */
    public QueryScfleaseEqpinfoResponse queryScfleaseEqpinfo(QueryScfleaseEqpinfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryScfleaseEqpinfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 菜鸟设备监控信息获取
     * Summary: 菜鸟设备监控信息获取</p>
     */
    public QueryScfleaseEqpinfoResponse queryScfleaseEqpinfoEx(QueryScfleaseEqpinfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.scflease.eqpinfo.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryScfleaseEqpinfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建自定义的实体数据
     * Summary: 创建自定义实体</p>
     */
    public CreateCustomerEntityResponse createCustomerEntity(CreateCustomerEntityRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createCustomerEntityEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建自定义的实体数据
     * Summary: 创建自定义实体</p>
     */
    public CreateCustomerEntityResponse createCustomerEntityEx(CreateCustomerEntityRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.customer.entity.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateCustomerEntityResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新自定义实体，通过场景码+实体ID来更新 实体内容或实体名称
     * Summary: 更新自定义实体</p>
     */
    public UpdateCustomerEntityResponse updateCustomerEntity(UpdateCustomerEntityRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateCustomerEntityEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新自定义实体，通过场景码+实体ID来更新 实体内容或实体名称
     * Summary: 更新自定义实体</p>
     */
    public UpdateCustomerEntityResponse updateCustomerEntityEx(UpdateCustomerEntityRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.customer.entity.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateCustomerEntityResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 为租户创建物模型
     * Summary: 为租户创建物模型</p>
     */
    public CreateThingmodelResponse createThingmodel(CreateThingmodelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createThingmodelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 为租户创建物模型
     * Summary: 为租户创建物模型</p>
     */
    public CreateThingmodelResponse createThingmodelEx(CreateThingmodelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingmodel.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateThingmodelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询租户的物模型
     * Summary: 查询租户的物模型</p>
     */
    public QueryThingmodelResponse queryThingmodel(QueryThingmodelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryThingmodelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询租户的物模型
     * Summary: 查询租户的物模型</p>
     */
    public QueryThingmodelResponse queryThingmodelEx(QueryThingmodelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingmodel.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryThingmodelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过设备异步批量发行设备
     * Summary: 通过设备异步批量发行设备</p>
     */
    public CreateDistributedeviceBydevicemulResponse createDistributedeviceBydevicemul(CreateDistributedeviceBydevicemulRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDistributedeviceBydevicemulEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过设备异步批量发行设备
     * Summary: 通过设备异步批量发行设备</p>
     */
    public CreateDistributedeviceBydevicemulResponse createDistributedeviceBydevicemulEx(CreateDistributedeviceBydevicemulRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.bydevicemul.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDistributedeviceBydevicemulResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过设备ID异步批量发行设备
     * Summary: 通过设备ID异步批量发行设备</p>
     */
    public CreateDistributedeviceBydeviceidmulResponse createDistributedeviceBydeviceidmul(CreateDistributedeviceBydeviceidmulRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createDistributedeviceBydeviceidmulEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过设备ID异步批量发行设备
     * Summary: 通过设备ID异步批量发行设备</p>
     */
    public CreateDistributedeviceBydeviceidmulResponse createDistributedeviceBydeviceidmulEx(CreateDistributedeviceBydeviceidmulRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.distributedevice.bydeviceidmul.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateDistributedeviceBydeviceidmulResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 绑定实体关系
     * Summary: 绑定实体关系</p>
     */
    public BindEntityrelationResponse bindEntityrelation(BindEntityrelationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.bindEntityrelationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 绑定实体关系
     * Summary: 绑定实体关系</p>
     */
    public BindEntityrelationResponse bindEntityrelationEx(BindEntityrelationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.entityrelation.bind", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new BindEntityrelationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 批量解绑实体关系
     * Summary: 批量解绑实体关系</p>
     */
    public UnbindEntityrelationResponse unbindEntityrelation(UnbindEntityrelationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.unbindEntityrelationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 批量解绑实体关系
     * Summary: 批量解绑实体关系</p>
     */
    public UnbindEntityrelationResponse unbindEntityrelationEx(UnbindEntityrelationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.entityrelation.unbind", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UnbindEntityrelationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询物模型设备详情
     * Summary: 查询物模型设备详情</p>
     */
    public DetailThingmodelDeviceResponse detailThingmodelDevice(DetailThingmodelDeviceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.detailThingmodelDeviceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询物模型设备详情
     * Summary: 查询物模型设备详情</p>
     */
    public DetailThingmodelDeviceResponse detailThingmodelDeviceEx(DetailThingmodelDeviceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingmodel.device.detail", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DetailThingmodelDeviceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过CSV文件上报数据时，需要先通过这个接口获取上报地址URL
     * Summary: 创建上传文件URL</p>
     */
    public CreateCollectorUploadfileurlResponse createCollectorUploadfileurl(CreateCollectorUploadfileurlRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createCollectorUploadfileurlEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过CSV文件上报数据时，需要先通过这个接口获取上报地址URL
     * Summary: 创建上传文件URL</p>
     */
    public CreateCollectorUploadfileurlResponse createCollectorUploadfileurlEx(CreateCollectorUploadfileurlRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.collector.uploadfileurl.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateCollectorUploadfileurlResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过文件上报数据流程，先获取上报文件URL，然后向目标URL中上传文件，最后调用此接口进行确认
     * Summary: 通过文件上报数据，上传完毕后确认</p>
     */
    public ConfirmCollectorUploadfileResponse confirmCollectorUploadfile(ConfirmCollectorUploadfileRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.confirmCollectorUploadfileEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过文件上报数据流程，先获取上报文件URL，然后向目标URL中上传文件，最后调用此接口进行确认
     * Summary: 通过文件上报数据，上传完毕后确认</p>
     */
    public ConfirmCollectorUploadfileResponse confirmCollectorUploadfileEx(ConfirmCollectorUploadfileRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.collector.uploadfile.confirm", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ConfirmCollectorUploadfileResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建物模型事件
     * Summary: 创建物模型事件</p>
     */
    public CreateThingmodelEventResponse createThingmodelEvent(CreateThingmodelEventRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createThingmodelEventEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 创建物模型事件
     * Summary: 创建物模型事件</p>
     */
    public CreateThingmodelEventResponse createThingmodelEventEx(CreateThingmodelEventRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingmodel.event.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateThingmodelEventResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询物模型事件
     * Summary: 查询物模型事件</p>
     */
    public QueryThingmodelEventResponse queryThingmodelEvent(QueryThingmodelEventRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryThingmodelEventEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询物模型事件
     * Summary: 查询物模型事件</p>
     */
    public QueryThingmodelEventResponse queryThingmodelEventEx(QueryThingmodelEventRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingmodel.event.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryThingmodelEventResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过车辆车牌的颜色+号码+场景码，查询关联的部标设备对应的IoT可信平台唯一ID
     * Summary: 车辆关联的部标设备列表查询</p>
     */
    public QueryEntityrelationJtdevicebycarResponse queryEntityrelationJtdevicebycar(QueryEntityrelationJtdevicebycarRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryEntityrelationJtdevicebycarEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过车辆车牌的颜色+号码+场景码，查询关联的部标设备对应的IoT可信平台唯一ID
     * Summary: 车辆关联的部标设备列表查询</p>
     */
    public QueryEntityrelationJtdevicebycarResponse queryEntityrelationJtdevicebycarEx(QueryEntityrelationJtdevicebycarRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.entityrelation.jtdevicebycar.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryEntityrelationJtdevicebycarResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 部标设备位置/轨迹/异常数据查询
     * Summary: 部标设备位置/轨迹/异常数据查询</p>
     */
    public QueryCollectorJtfluxResponse queryCollectorJtflux(QueryCollectorJtfluxRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryCollectorJtfluxEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 部标设备位置/轨迹/异常数据查询
     * Summary: 部标设备位置/轨迹/异常数据查询</p>
     */
    public QueryCollectorJtfluxResponse queryCollectorJtfluxEx(QueryCollectorJtfluxRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.collector.jtflux.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryCollectorJtfluxResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过异常事件ID查询部标多媒体文件地址
     * Summary: 通过异常事件ID查询部标多媒体文件地址</p>
     */
    public QueryCollectorJtmediaResponse queryCollectorJtmedia(QueryCollectorJtmediaRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryCollectorJtmediaEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过异常事件ID查询部标多媒体文件地址
     * Summary: 通过异常事件ID查询部标多媒体文件地址</p>
     */
    public QueryCollectorJtmediaResponse queryCollectorJtmediaEx(QueryCollectorJtmediaRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.collector.jtmedia.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryCollectorJtmediaResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询产线压测任务
     * Summary: 查询项目关联的产线压测任务</p>
     */
    public QueryOnlinepressuretestResponse queryOnlinepressuretest(QueryOnlinepressuretestRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryOnlinepressuretestEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询产线压测任务
     * Summary: 查询项目关联的产线压测任务</p>
     */
    public QueryOnlinepressuretestResponse queryOnlinepressuretestEx(QueryOnlinepressuretestRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.onlinepressuretest.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryOnlinepressuretestResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description:  【自主联调平台】创建产线压测任务
     * Summary:  【自主联调平台】创建产线压测任务</p>
     */
    public CreateOnlinepressuretestResponse createOnlinepressuretest(CreateOnlinepressuretestRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createOnlinepressuretestEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description:  【自主联调平台】创建产线压测任务
     * Summary:  【自主联调平台】创建产线压测任务</p>
     */
    public CreateOnlinepressuretestResponse createOnlinepressuretestEx(CreateOnlinepressuretestRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.onlinepressuretest.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateOnlinepressuretestResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新客户侧的压测报告
     * Summary: 更新客户侧的压测报告</p>
     */
    public UpdateOnlinepressuretestCustomerreportResponse updateOnlinepressuretestCustomerreport(UpdateOnlinepressuretestCustomerreportRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateOnlinepressuretestCustomerreportEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 更新客户侧的压测报告
     * Summary: 更新客户侧的压测报告</p>
     */
    public UpdateOnlinepressuretestCustomerreportResponse updateOnlinepressuretestCustomerreportEx(UpdateOnlinepressuretestCustomerreportRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.onlinepressuretest.customerreport.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateOnlinepressuretestCustomerreportResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询客户的物模型事件
     * Summary: 查询客户的物模型事件列表</p>
     */
    public QueryThingmodeleventBycustomertenantResponse queryThingmodeleventBycustomertenant(QueryThingmodeleventBycustomertenantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryThingmodeleventBycustomertenantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询客户的物模型事件
     * Summary: 查询客户的物模型事件列表</p>
     */
    public QueryThingmodeleventBycustomertenantResponse queryThingmodeleventBycustomertenantEx(QueryThingmodeleventBycustomertenantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingmodelevent.bycustomertenant.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryThingmodeleventBycustomertenantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 从联调环境部署物模型UDF到生产环境
     * Summary: 从联调环境部署物模型UDF到生产环境</p>
     */
    public DeployThingudfResponse deployThingudf(DeployThingudfRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.deployThingudfEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 从联调环境部署物模型UDF到生产环境
     * Summary: 从联调环境部署物模型UDF到生产环境</p>
     */
    public DeployThingudfResponse deployThingudfEx(DeployThingudfRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingudf.deploy", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new DeployThingudfResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询二轮车操作日志
     * Summary: 分页查询二轮车操作日志</p>
     */
    public PagequeryEbikeOperationlogResponse pagequeryEbikeOperationlog(PagequeryEbikeOperationlogRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryEbikeOperationlogEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 分页查询二轮车操作日志
     * Summary: 分页查询二轮车操作日志</p>
     */
    public PagequeryEbikeOperationlogResponse pagequeryEbikeOperationlogEx(PagequeryEbikeOperationlogRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.ebike.operationlog.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryEbikeOperationlogResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 客户实体拓展功能查询
     * Summary: 客户实体拓展功能查询</p>
     */
    public QueryCustomerentityServiceResponse queryCustomerentityService(QueryCustomerentityServiceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryCustomerentityServiceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 客户实体拓展功能查询
     * Summary: 客户实体拓展功能查询</p>
     */
    public QueryCustomerentityServiceResponse queryCustomerentityServiceEx(QueryCustomerentityServiceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.customerentity.service.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryCustomerentityServiceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付芯证书申请
     * Summary: 支付芯证书申请</p>
     */
    public ApplyTechintegrationSkushipResponse applyTechintegrationSkuship(ApplyTechintegrationSkushipRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.applyTechintegrationSkushipEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付芯证书申请
     * Summary: 支付芯证书申请</p>
     */
    public ApplyTechintegrationSkushipResponse applyTechintegrationSkushipEx(ApplyTechintegrationSkushipRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.techintegration.skuship.apply", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ApplyTechintegrationSkushipResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付芯证书申请接口，适用于唯一编码软件接入形式
     * Summary: 支付芯证书申请接口，唯一编码软件接入形式</p>
     */
    public ApplyTechintegrationSkushipbyuidResponse applyTechintegrationSkushipbyuid(ApplyTechintegrationSkushipbyuidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.applyTechintegrationSkushipbyuidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付芯证书申请接口，适用于唯一编码软件接入形式
     * Summary: 支付芯证书申请接口，唯一编码软件接入形式</p>
     */
    public ApplyTechintegrationSkushipbyuidResponse applyTechintegrationSkushipbyuidEx(ApplyTechintegrationSkushipbyuidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.techintegration.skushipbyuid.apply", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ApplyTechintegrationSkushipbyuidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询压测任务所关联的实体的最新上链数据列表
     * Summary: 查询压测任务的上链数据列表</p>
     */
    public QueryOnlinepressuretestDataResponse queryOnlinepressuretestData(QueryOnlinepressuretestDataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryOnlinepressuretestDataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询压测任务所关联的实体的最新上链数据列表
     * Summary: 查询压测任务的上链数据列表</p>
     */
    public QueryOnlinepressuretestDataResponse queryOnlinepressuretestDataEx(QueryOnlinepressuretestDataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.onlinepressuretest.data.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryOnlinepressuretestDataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 物模型服务调用
     * Summary: 物模型服务调用</p>
     */
    public ExecThingServiceResponse execThingService(ExecThingServiceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execThingServiceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 物模型服务调用
     * Summary: 物模型服务调用</p>
     */
    public ExecThingServiceResponse execThingServiceEx(ExecThingServiceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thing.service.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecThingServiceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 物模型服务回复接口，通过场景码、数据模型ID等作为回复标识
     * Summary: 物模型服务回复接口</p>
     */
    public CallbackThingServicebyeventResponse callbackThingServicebyevent(CallbackThingServicebyeventRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.callbackThingServicebyeventEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 物模型服务回复接口，通过场景码、数据模型ID等作为回复标识
     * Summary: 物模型服务回复接口</p>
     */
    public CallbackThingServicebyeventResponse callbackThingServicebyeventEx(CallbackThingServicebyeventRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thing.servicebyevent.callback", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CallbackThingServicebyeventResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 添加SKU授权白名单
     * Summary: 添加SKU授权白名单</p>
     */
    public ImportTechintegrationSkugrantwhitelistResponse importTechintegrationSkugrantwhitelist(ImportTechintegrationSkugrantwhitelistRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.importTechintegrationSkugrantwhitelistEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 添加SKU授权白名单
     * Summary: 添加SKU授权白名单</p>
     */
    public ImportTechintegrationSkugrantwhitelistResponse importTechintegrationSkugrantwhitelistEx(ImportTechintegrationSkugrantwhitelistRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.techintegration.skugrantwhitelist.import", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ImportTechintegrationSkugrantwhitelistResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 物模型数据上报
     * Summary: 物模型数据上报</p>
     */
    public SendThingDataResponse sendThingData(SendThingDataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.sendThingDataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 物模型数据上报
     * Summary: 物模型数据上报</p>
     */
    public SendThingDataResponse sendThingDataEx(SendThingDataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thing.data.send", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SendThingDataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付芯证书授权信息查询
     * Summary: 支付芯证书授权信息查询</p>
     */
    public QueryTechintegrationSkugrantstockinfoResponse queryTechintegrationSkugrantstockinfo(QueryTechintegrationSkugrantstockinfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryTechintegrationSkugrantstockinfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付芯证书授权信息查询
     * Summary: 支付芯证书授权信息查询</p>
     */
    public QueryTechintegrationSkugrantstockinfoResponse queryTechintegrationSkugrantstockinfoEx(QueryTechintegrationSkugrantstockinfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.techintegration.skugrantstockinfo.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryTechintegrationSkugrantstockinfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 整合目前的设备数据、汇总数据、业务数据、无主体数据、标签数据上报接口
     * Summary: 事件数据上报整合接口</p>
     */
    public SendEventDataResponse sendEventData(SendEventDataRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.sendEventDataEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 整合目前的设备数据、汇总数据、业务数据、无主体数据、标签数据上报接口
     * Summary: 事件数据上报整合接口</p>
     */
    public SendEventDataResponse sendEventDataEx(SendEventDataRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.event.data.send", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SendEventDataResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取定时任务保存至oss的文件链接
     * Summary: 获取定时任务保存至oss的文件链接</p>
     */
    public QueryOssDownloadjoburlResponse queryOssDownloadjoburl(QueryOssDownloadjoburlRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryOssDownloadjoburlEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取定时任务保存至oss的文件链接
     * Summary: 获取定时任务保存至oss的文件链接</p>
     */
    public QueryOssDownloadjoburlResponse queryOssDownloadjoburlEx(QueryOssDownloadjoburlRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.oss.downloadjoburl.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryOssDownloadjoburlResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 要素项目同步
     * Summary: 要素项目同步</p>
     */
    public SyncAssetelementProjectResponse syncAssetelementProject(SyncAssetelementProjectRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.syncAssetelementProjectEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 要素项目同步
     * Summary: 要素项目同步</p>
     */
    public SyncAssetelementProjectResponse syncAssetelementProjectEx(SyncAssetelementProjectRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.assetelement.project.sync", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SyncAssetelementProjectResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据deviceId更新设备
     * Summary: 根据deviceId更新设备</p>
     */
    public UpdateDeviceBydeviceidResponse updateDeviceBydeviceid(UpdateDeviceBydeviceidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateDeviceBydeviceidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据deviceId更新设备
     * Summary: 根据deviceId更新设备</p>
     */
    public UpdateDeviceBydeviceidResponse updateDeviceBydeviceidEx(UpdateDeviceBydeviceidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.bydeviceid.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateDeviceBydeviceidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 时序异常检测任务扫描
     * Summary: 任务扫描</p>
     */
    public QueryTaskscanResponse queryTaskscan(QueryTaskscanRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryTaskscanEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 时序异常检测任务扫描
     * Summary: 任务扫描</p>
     */
    public QueryTaskscanResponse queryTaskscanEx(QueryTaskscanRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.taskscan.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryTaskscanResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 时序异常检测检测到任务后，发出告警通知
     * Summary: 异常检测任务告警</p>
     */
    public SendTaskalarmResponse sendTaskalarm(SendTaskalarmRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.sendTaskalarmEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 时序异常检测检测到任务后，发出告警通知
     * Summary: 异常检测任务告警</p>
     */
    public SendTaskalarmResponse sendTaskalarmEx(SendTaskalarmRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.taskalarm.send", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SendTaskalarmResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付芯非SE方案空发接口
     * Summary: 支付芯非SE方案空发接口</p>
     */
    public ApplyTechintegrationSkushipemptymodelbyuidResponse applyTechintegrationSkushipemptymodelbyuid(ApplyTechintegrationSkushipemptymodelbyuidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.applyTechintegrationSkushipemptymodelbyuidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 支付芯非SE方案空发接口
     * Summary: 支付芯非SE方案空发接口</p>
     */
    public ApplyTechintegrationSkushipemptymodelbyuidResponse applyTechintegrationSkushipemptymodelbyuidEx(ApplyTechintegrationSkushipemptymodelbyuidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.techintegration.skushipemptymodelbyuid.apply", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ApplyTechintegrationSkushipemptymodelbyuidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 流式链路测试
     * Summary: 流式链路测试</p>
     */
    public QueryAiStreamtestResponse queryAiStreamtest(QueryAiStreamtestRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAiStreamtestEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 流式链路测试
     * Summary: 流式链路测试</p>
     */
    public QueryAiStreamtestResponse queryAiStreamtestEx(QueryAiStreamtestRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.ai.streamtest.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAiStreamtestResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体流式对话接口
     * Summary: 智能体流式对话接口</p>
     */
    public StartIotagentChatResponse startIotagentChat(StartIotagentChatRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.startIotagentChatEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体流式对话接口
     * Summary: 智能体流式对话接口</p>
     */
    public StartIotagentChatResponse startIotagentChatEx(StartIotagentChatRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.chat.start", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StartIotagentChatResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体流式物模型上报接口
     * Summary: 智能体流式物模型上报接口</p>
     */
    public StartIotagentThingmodelResponse startIotagentThingmodel(StartIotagentThingmodelRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.startIotagentThingmodelEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体流式物模型上报接口
     * Summary: 智能体流式物模型上报接口</p>
     */
    public StartIotagentThingmodelResponse startIotagentThingmodelEx(StartIotagentThingmodelRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.thingmodel.start", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StartIotagentThingmodelResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体设备标识导入接口
     * Summary: 智能体设备标识导入接口</p>
     */
    public ImportIotagentClientResponse importIotagentClient(ImportIotagentClientRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.importIotagentClientEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能体设备标识导入接口
     * Summary: 智能体设备标识导入接口</p>
     */
    public ImportIotagentClientResponse importIotagentClientEx(ImportIotagentClientRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.client.import", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ImportIotagentClientResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 订单数据核对
     * Summary: 订单数据核对</p>
     */
    public ExecPullstrategyOrdercheckResponse execPullstrategyOrdercheck(ExecPullstrategyOrdercheckRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execPullstrategyOrdercheckEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 订单数据核对
     * Summary: 订单数据核对</p>
     */
    public ExecPullstrategyOrdercheckResponse execPullstrategyOrdercheckEx(ExecPullstrategyOrdercheckRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.pullstrategy.ordercheck.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecPullstrategyOrdercheckResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 资产信息核对
     * Summary: 资产信息核对</p>
     */
    public ExecPullstrategyStationcheckResponse execPullstrategyStationcheck(ExecPullstrategyStationcheckRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execPullstrategyStationcheckEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 资产信息核对
     * Summary: 资产信息核对</p>
     */
    public ExecPullstrategyStationcheckResponse execPullstrategyStationcheckEx(ExecPullstrategyStationcheckRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.pullstrategy.stationcheck.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecPullstrategyStationcheckResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询mcp服务连接点
     * Summary: 查询mcp服务连接点</p>
     */
    public QueryMcpEndpointResponse queryMcpEndpoint(QueryMcpEndpointRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryMcpEndpointEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询mcp服务连接点
     * Summary: 查询mcp服务连接点</p>
     */
    public QueryMcpEndpointResponse queryMcpEndpointEx(QueryMcpEndpointRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.mcp.endpoint.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryMcpEndpointResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 自主联调平台数据授权接口
     * Summary: 自主联调平台数据授权接口</p>
     */
    public GrantDeviceEmpowerResponse grantDeviceEmpower(GrantDeviceEmpowerRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.grantDeviceEmpowerEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 自主联调平台数据授权接口
     * Summary: 自主联调平台数据授权接口</p>
     */
    public GrantDeviceEmpowerResponse grantDeviceEmpowerEx(GrantDeviceEmpowerRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.empower.grant", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GrantDeviceEmpowerResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询授权列表
     * Summary: 查询授权列表</p>
     */
    public QueryDeivceEmpowerResponse queryDeivceEmpower(QueryDeivceEmpowerRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDeivceEmpowerEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询授权列表
     * Summary: 查询授权列表</p>
     */
    public QueryDeivceEmpowerResponse queryDeivceEmpowerEx(QueryDeivceEmpowerRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.deivce.empower.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDeivceEmpowerResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询授权记录
     * Summary: 查询授权记录</p>
     */
    public QueryDeviceEmpowerResponse queryDeviceEmpower(QueryDeviceEmpowerRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDeviceEmpowerEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询授权记录
     * Summary: 查询授权记录</p>
     */
    public QueryDeviceEmpowerResponse queryDeviceEmpowerEx(QueryDeviceEmpowerRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.device.empower.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDeviceEmpowerResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取id2 provision信息
     * Summary: 获取id2 provision信息</p>
     */
    public GetIdsquaredOtpResponse getIdsquaredOtp(GetIdsquaredOtpRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getIdsquaredOtpEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 获取id2 provision信息
     * Summary: 获取id2 provision信息</p>
     */
    public GetIdsquaredOtpResponse getIdsquaredOtpEx(GetIdsquaredOtpRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.idsquared.otp.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetIdsquaredOtpResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: id2鉴权加密服务
     * Summary: id2鉴权加密服务</p>
     */
    public EncryptIdsquaredAuthResponse encryptIdsquaredAuth(EncryptIdsquaredAuthRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.encryptIdsquaredAuthEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: id2鉴权加密服务
     * Summary: id2鉴权加密服务</p>
     */
    public EncryptIdsquaredAuthResponse encryptIdsquaredAuthEx(EncryptIdsquaredAuthRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.idsquared.auth.encrypt", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new EncryptIdsquaredAuthResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 可信上链小程序跳转链接查询接口
     * Summary: 可信上链小程序跳转链接查询接口</p>
     */
    public QueryTrustiotMiniappResponse queryTrustiotMiniapp(QueryTrustiotMiniappRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryTrustiotMiniappEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 可信上链小程序跳转链接查询接口
     * Summary: 可信上链小程序跳转链接查询接口</p>
     */
    public QueryTrustiotMiniappResponse queryTrustiotMiniappEx(QueryTrustiotMiniappRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.trustiot.miniapp.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryTrustiotMiniappResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询租户下的userid
     * Summary: 查询租户下的userid</p>
     */
    public QueryIotagentUseridsResponse queryIotagentUserids(QueryIotagentUseridsRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryIotagentUseridsEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询租户下的userid
     * Summary: 查询租户下的userid</p>
     */
    public QueryIotagentUseridsResponse queryIotagentUseridsEx(QueryIotagentUseridsRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.userids.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryIotagentUseridsResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 测试用
     * Summary: 测试用</p>
     */
    public TestIotagentPluginResponse testIotagentPlugin(TestIotagentPluginRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.testIotagentPluginEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 测试用
     * Summary: 测试用</p>
     */
    public TestIotagentPluginResponse testIotagentPluginEx(TestIotagentPluginRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        if (!com.aliyun.teautil.Common.isUnset(request.fileObject)) {
            CreateAntcloudGatewayxFileUploadRequest uploadReq = CreateAntcloudGatewayxFileUploadRequest.build(TeaConverter.buildMap(
                new TeaPair("authToken", request.authToken),
                new TeaPair("apiCode", "blockchain.bot.iotagent.plugin.test"),
                new TeaPair("fileName", request.fileObjectName)
            ));
            CreateAntcloudGatewayxFileUploadResponse uploadResp = this.createAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
            if (!com.antgroup.antchain.openapi.antchain.util.AntchainUtils.isSuccess(uploadResp.resultCode, "ok")) {
                TestIotagentPluginResponse testIotagentPluginResponse = TestIotagentPluginResponse.build(TeaConverter.buildMap(
                    new TeaPair("reqMsgId", uploadResp.reqMsgId),
                    new TeaPair("resultCode", uploadResp.resultCode),
                    new TeaPair("resultMsg", uploadResp.resultMsg)
                ));
                return testIotagentPluginResponse;
            }

            java.util.Map<String, String> uploadHeaders = com.antgroup.antchain.openapi.antchain.util.AntchainUtils.parseUploadHeaders(uploadResp.uploadHeaders);
            com.antgroup.antchain.openapi.antchain.util.AntchainUtils.putObject(request.fileObject, uploadHeaders, uploadResp.uploadUrl);
            request.fileId = uploadResp.fileId;
            request.fileObject = null;
        }

        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.iotagent.plugin.test", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new TestIotagentPluginResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能问数执行查询OB/STARROCKS 接口
     * Summary: 智能问数执行查询OB/STARROCKS 接口</p>
     */
    public ExecDatalinkSourceResponse execDatalinkSource(ExecDatalinkSourceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execDatalinkSourceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能问数执行查询OB/STARROCKS 接口
     * Summary: 智能问数执行查询OB/STARROCKS 接口</p>
     */
    public ExecDatalinkSourceResponse execDatalinkSourceEx(ExecDatalinkSourceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.datalink.source.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecDatalinkSourceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 问数查询数据信息
     * Summary: 问数查询数据信息</p>
     */
    public QueryDatalinkSourceResponse queryDatalinkSource(QueryDatalinkSourceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryDatalinkSourceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 问数查询数据信息
     * Summary: 问数查询数据信息</p>
     */
    public QueryDatalinkSourceResponse queryDatalinkSourceEx(QueryDatalinkSourceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.datalink.source.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryDatalinkSourceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询已加白SN
     * Summary: 查询已加白SN</p>
     */
    public QueryTrustiotSkugrantwhitelistResponse queryTrustiotSkugrantwhitelist(QueryTrustiotSkugrantwhitelistRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryTrustiotSkugrantwhitelistEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询已加白SN
     * Summary: 查询已加白SN</p>
     */
    public QueryTrustiotSkugrantwhitelistResponse queryTrustiotSkugrantwhitelistEx(QueryTrustiotSkugrantwhitelistRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.trustiot.skugrantwhitelist.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryTrustiotSkugrantwhitelistResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询支付芯已加白SN
     * Summary: 查询支付芯已加白SN</p>
     */
    public QueryTechintegrationSkugrantwhitelistResponse queryTechintegrationSkugrantwhitelist(QueryTechintegrationSkugrantwhitelistRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryTechintegrationSkugrantwhitelistEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询支付芯已加白SN
     * Summary: 查询支付芯已加白SN</p>
     */
    public QueryTechintegrationSkugrantwhitelistResponse queryTechintegrationSkugrantwhitelistEx(QueryTechintegrationSkugrantwhitelistRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.techintegration.skugrantwhitelist.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryTechintegrationSkugrantwhitelistResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能问数数据导出提交接口
     * Summary: 智能问数数据导出提交接口</p>
     */
    public SubmitDatalinkExportResponse submitDatalinkExport(SubmitDatalinkExportRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.submitDatalinkExportEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能问数数据导出提交接口
     * Summary: 智能问数数据导出提交接口</p>
     */
    public SubmitDatalinkExportResponse submitDatalinkExportEx(SubmitDatalinkExportRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.datalink.export.submit", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SubmitDatalinkExportResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能问数数据导出结果接口
     * Summary: 智能问数数据导出结果接口</p>
     */
    public ResultDatalinkExportResponse resultDatalinkExport(ResultDatalinkExportRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.resultDatalinkExportEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能问数数据导出结果接口
     * Summary: 智能问数数据导出结果接口</p>
     */
    public ResultDatalinkExportResponse resultDatalinkExportEx(ResultDatalinkExportRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.datalink.export.result", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ResultDatalinkExportResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: AI设备批次重置
     * Summary: AI设备批次重置</p>
     */
    public ResetAideviceBatchResponse resetAideviceBatch(ResetAideviceBatchRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.resetAideviceBatchEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: AI设备批次重置
     * Summary: AI设备批次重置</p>
     */
    public ResetAideviceBatchResponse resetAideviceBatchEx(ResetAideviceBatchRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aidevice.batch.reset", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ResetAideviceBatchResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: AI设备批次重置状态查询
     * Summary: AI设备批次重置状态查询</p>
     */
    public QueryAideviceBatchresetResponse queryAideviceBatchreset(QueryAideviceBatchresetRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAideviceBatchresetEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: AI设备批次重置状态查询
     * Summary: AI设备批次重置状态查询</p>
     */
    public QueryAideviceBatchresetResponse queryAideviceBatchresetEx(QueryAideviceBatchresetRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.aidevice.batchreset.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAideviceBatchresetResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链oneapi
     * Summary: 信物链oneapi</p>
     */
    public ExecThingsdidOneapiResponse execThingsdidOneapi(ExecThingsdidOneapiRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.execThingsdidOneapiEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链oneapi
     * Summary: 信物链oneapi</p>
     */
    public ExecThingsdidOneapiResponse execThingsdidOneapiEx(ExecThingsdidOneapiRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingsdid.oneapi.exec", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ExecThingsdidOneapiResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链存证
     * Summary: 信物链存证</p>
     */
    public StartEvidenceStoreResponse startEvidenceStore(StartEvidenceStoreRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.startEvidenceStoreEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链存证
     * Summary: 信物链存证</p>
     */
    public StartEvidenceStoreResponse startEvidenceStoreEx(StartEvidenceStoreRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.evidence.store.start", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StartEvidenceStoreResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链存证查询
     * Summary: 信物链存证查询</p>
     */
    public StartEvidenceQueryResponse startEvidenceQuery(StartEvidenceQueryRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.startEvidenceQueryEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链存证查询
     * Summary: 信物链存证查询</p>
     */
    public StartEvidenceQueryResponse startEvidenceQueryEx(StartEvidenceQueryRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.evidence.query.start", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StartEvidenceQueryResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链实体身份注册
     * Summary: 信物链实体身份注册</p>
     */
    public StartThingsdidRegisterResponse startThingsdidRegister(StartThingsdidRegisterRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.startThingsdidRegisterEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链实体身份注册
     * Summary: 信物链实体身份注册</p>
     */
    public StartThingsdidRegisterResponse startThingsdidRegisterEx(StartThingsdidRegisterRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingsdid.register.start", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StartThingsdidRegisterResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链异步操作查询
     * 智能合约操作由于比较耗时，因此内部实现通过异步实现，调用完exectuted返回是false的API后，需要调用此api来轮询原先操作是否完成。
     * Summary: 信物链异步操作查询</p>
     */
    public QueryThingsdidAsyncprocessResponse queryThingsdidAsyncprocess(QueryThingsdidAsyncprocessRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryThingsdidAsyncprocessEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链异步操作查询
     * 智能合约操作由于比较耗时，因此内部实现通过异步实现，调用完exectuted返回是false的API后，需要调用此api来轮询原先操作是否完成。
     * Summary: 信物链异步操作查询</p>
     */
    public QueryThingsdidAsyncprocessResponse queryThingsdidAsyncprocessEx(QueryThingsdidAsyncprocessRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingsdid.asyncprocess.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryThingsdidAsyncprocessResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链身份状态更新，此API目前仅支持设备状态更新
     * Summary: 信物链身份状态更新</p>
     */
    public UpdateThingsdidStatusResponse updateThingsdidStatus(UpdateThingsdidStatusRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateThingsdidStatusEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链身份状态更新，此API目前仅支持设备状态更新
     * Summary: 信物链身份状态更新</p>
     */
    public UpdateThingsdidStatusResponse updateThingsdidStatusEx(UpdateThingsdidStatusRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingsdid.status.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateThingsdidStatusResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链设备空间关联更新，完成设备和空间关联绑定
     * Summary: 信物链设备空间关联更新</p>
     */
    public UpdateThingsdidDevicespaceResponse updateThingsdidDevicespace(UpdateThingsdidDevicespaceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateThingsdidDevicespaceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链设备空间关联更新，完成设备和空间关联绑定
     * Summary: 信物链设备空间关联更新</p>
     */
    public UpdateThingsdidDevicespaceResponse updateThingsdidDevicespaceEx(UpdateThingsdidDevicespaceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingsdid.devicespace.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateThingsdidDevicespaceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链实体did查询，根据dataFilter过滤输出
     * Summary: 信物链实体did查询</p>
     */
    public QueryThingsdidDidResponse queryThingsdidDid(QueryThingsdidDidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryThingsdidDidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链实体did查询，根据dataFilter过滤输出
     * Summary: 信物链实体did查询</p>
     */
    public QueryThingsdidDidResponse queryThingsdidDidEx(QueryThingsdidDidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingsdid.did.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryThingsdidDidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链实体身份更新，字段空则不更新。
     * Summary: 信物链实体身份更新</p>
     */
    public UpdateThingsdidDidResponse updateThingsdidDid(UpdateThingsdidDidRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateThingsdidDidEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链实体身份更新，字段空则不更新。
     * Summary: 信物链实体身份更新</p>
     */
    public UpdateThingsdidDidResponse updateThingsdidDidEx(UpdateThingsdidDidRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingsdid.did.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateThingsdidDidResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链租户信息关联
     * Summary: 信物链租户信息关联</p>
     */
    public StartTenantBindinfoResponse startTenantBindinfo(StartTenantBindinfoRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.startTenantBindinfoEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链租户信息关联
     * Summary: 信物链租户信息关联</p>
     */
    public StartTenantBindinfoResponse startTenantBindinfoEx(StartTenantBindinfoRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.tenant.bindinfo.start", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StartTenantBindinfoResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链租户项目创建，项目可以用来管理同一租户不同业务的存证
     * Summary: 信物链租户项目创建</p>
     */
    public CreateTenantProjectResponse createTenantProject(CreateTenantProjectRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createTenantProjectEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链租户项目创建，项目可以用来管理同一租户不同业务的存证
     * Summary: 信物链租户项目创建</p>
     */
    public CreateTenantProjectResponse createTenantProjectEx(CreateTenantProjectRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.tenant.project.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateTenantProjectResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链实体访问权限更新
     * 所有者/使用者/观察者权限更新
     * Summary: 信物链实体访问权限更新</p>
     */
    public UpdateThingsdidTenantResponse updateThingsdidTenant(UpdateThingsdidTenantRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateThingsdidTenantEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 信物链实体访问权限更新
     * 所有者/使用者/观察者权限更新
     * Summary: 信物链实体访问权限更新</p>
     */
    public UpdateThingsdidTenantResponse updateThingsdidTenantEx(UpdateThingsdidTenantRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.thingsdid.tenant.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateThingsdidTenantResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: LoadCertificateTSMCmd，仅限内部使用api
     * Summary: TSM迁移内部使用 </p>
     */
    public LoadTsmCertificatetsmResponse loadTsmCertificatetsm(LoadTsmCertificatetsmRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.loadTsmCertificatetsmEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: LoadCertificateTSMCmd，仅限内部使用api
     * Summary: TSM迁移内部使用 </p>
     */
    public LoadTsmCertificatetsmResponse loadTsmCertificatetsmEx(LoadTsmCertificatetsmRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.tsm.certificatetsm.load", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new LoadTsmCertificatetsmResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: TSM迁移内部使用
     * Summary: loadResourceFile</p>
     */
    public LoadTsmResourcefileResponse loadTsmResourcefile(LoadTsmResourcefileRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.loadTsmResourcefileEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: TSM迁移内部使用
     * Summary: loadResourceFile</p>
     */
    public LoadTsmResourcefileResponse loadTsmResourcefileEx(LoadTsmResourcefileRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.tsm.resourcefile.load", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new LoadTsmResourcefileResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 触发tlsnotary文件认证任务
     * Summary: 触发tlsnotary文件认证任务</p>
     */
    public StartTlsnotaryTaskResponse startTlsnotaryTask(StartTlsnotaryTaskRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.startTlsnotaryTaskEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 触发tlsnotary文件认证任务
     * Summary: 触发tlsnotary文件认证任务</p>
     */
    public StartTlsnotaryTaskResponse startTlsnotaryTaskEx(StartTlsnotaryTaskRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.tlsnotary.task.start", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new StartTlsnotaryTaskResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询tlsnotary文件认证任务结果
     * Summary: 查询tlsnotary文件认证任务结果</p>
     */
    public QueryTlsnotaryTaskResponse queryTlsnotaryTask(QueryTlsnotaryTaskRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryTlsnotaryTaskEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 查询tlsnotary文件认证任务结果
     * Summary: 查询tlsnotary文件认证任务结果</p>
     */
    public QueryTlsnotaryTaskResponse queryTlsnotaryTaskEx(QueryTlsnotaryTaskRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "blockchain.bot.tlsnotary.task.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryTlsnotaryTaskResponse());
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
