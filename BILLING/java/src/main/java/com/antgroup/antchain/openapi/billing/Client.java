// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.billing;

import com.aliyun.tea.*;
import com.aliyun.tea.interceptor.InterceptorChain;
import com.aliyun.tea.interceptor.RuntimeOptionsInterceptor;
import com.aliyun.tea.interceptor.RequestInterceptor;
import com.aliyun.tea.interceptor.ResponseInterceptor;
import com.antgroup.antchain.openapi.billing.models.*;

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
                    new TeaPair("sdk_version", "1.5.0"),
                    new TeaPair("_prod_code", "BILLING"),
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
     * <p>Description: 提供金融云账户余额、可用余额查询接口
     * Summary: 金融云账户余额查询</p>
     */
    public GetAccountBalanceResponse getAccountBalance(GetAccountBalanceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getAccountBalanceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 提供金融云账户余额、可用余额查询接口
     * Summary: 金融云账户余额查询</p>
     */
    public GetAccountBalanceResponse getAccountBalanceEx(GetAccountBalanceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.account.balance.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetAccountBalanceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能科技资金帐号充值参数，返回唤起收银台充值参数
     * Summary: 智能科技资金帐号充值参数组装</p>
     */
    public ChargeAccountBalanceResponse chargeAccountBalance(ChargeAccountBalanceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.chargeAccountBalanceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 智能科技资金帐号充值参数，返回唤起收银台充值参数
     * Summary: 智能科技资金帐号充值参数组装</p>
     */
    public ChargeAccountBalanceResponse chargeAccountBalanceEx(ChargeAccountBalanceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.account.balance.charge", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ChargeAccountBalanceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据托管子户ID查询租户信息
     * Summary: 根据托管子户ID查询租户信息</p>
     */
    public GetAccountUserResponse getAccountUser(GetAccountUserRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.getAccountUserEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据托管子户ID查询租户信息
     * Summary: 根据托管子户ID查询租户信息</p>
     */
    public GetAccountUserResponse getAccountUserEx(GetAccountUserRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.account.user.get", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new GetAccountUserResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 线下环境调用线上环境发起审批流
     * Summary: 创建审批流</p>
     */
    public CreateAcfeewebInstanceResponse createAcfeewebInstance(CreateAcfeewebInstanceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createAcfeewebInstanceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 线下环境调用线上环境发起审批流
     * Summary: 创建审批流</p>
     */
    public CreateAcfeewebInstanceResponse createAcfeewebInstanceEx(CreateAcfeewebInstanceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.acfeeweb.instance.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateAcfeewebInstanceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 同步线下接口(同步出账验证审批流状态)
     * Summary: 同步线下接口(同步出账验证审批流状态)</p>
     */
    public UpdateAcfeewebStateResponse updateAcfeewebState(UpdateAcfeewebStateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.updateAcfeewebStateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 同步线下接口(同步出账验证审批流状态)
     * Summary: 同步线下接口(同步出账验证审批流状态)</p>
     */
    public UpdateAcfeewebStateResponse updateAcfeewebStateEx(UpdateAcfeewebStateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.acfeeweb.state.update", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new UpdateAcfeewebStateResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 确认账单，线上环境使用(同步数据、创建审批流)
     * Summary: 确认账单线上使用(同步数据、创建审批流)</p>
     */
    public CreateAccountVerificationResponse createAccountVerification(CreateAccountVerificationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.createAccountVerificationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 确认账单，线上环境使用(同步数据、创建审批流)
     * Summary: 确认账单线上使用(同步数据、创建审批流)</p>
     */
    public CreateAccountVerificationResponse createAccountVerificationEx(CreateAccountVerificationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.account.verification.create", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CreateAccountVerificationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 同步线下接口(同步出账验证审批流状态)
     * Summary: 同步线下接口(同步出账验证审批流状态)</p>
     */
    public SyncAccountVerificationResponse syncAccountVerification(SyncAccountVerificationRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.syncAccountVerificationEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 同步线下接口(同步出账验证审批流状态)
     * Summary: 同步线下接口(同步出账验证审批流状态)</p>
     */
    public SyncAccountVerificationResponse syncAccountVerificationEx(SyncAccountVerificationRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.account.verification.sync", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new SyncAccountVerificationResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据租户ID、实例ID等条件查询实例月账单
     * Summary: 实例月账单查询</p>
     */
    public QueryBillInstanceResponse queryBillInstance(QueryBillInstanceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryBillInstanceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据租户ID、实例ID等条件查询实例月账单
     * Summary: 实例月账单查询</p>
     */
    public QueryBillInstanceResponse queryBillInstanceEx(QueryBillInstanceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.bill.instance.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryBillInstanceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据租户ID、实例ID、时间查询一个月内明细账单
     * Summary: 根据租户ID、实例ID、时间查询一个月内明细账单</p>
     */
    public PagequeryBillInstanceResponse pagequeryBillInstance(PagequeryBillInstanceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryBillInstanceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据租户ID、实例ID、时间查询一个月内明细账单
     * Summary: 根据租户ID、实例ID、时间查询一个月内明细账单</p>
     */
    public PagequeryBillInstanceResponse pagequeryBillInstanceEx(PagequeryBillInstanceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.bill.instance.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryBillInstanceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据明细账单ID、租户ID、渠道产品编码查询费用项详单
     * Summary: 费用项详单查询</p>
     */
    public ListBillInstanceResponse listBillInstance(ListBillInstanceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.listBillInstanceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据明细账单ID、租户ID、渠道产品编码查询费用项详单
     * Summary: 费用项详单查询</p>
     */
    public ListBillInstanceResponse listBillInstanceEx(ListBillInstanceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.bill.instance.list", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ListBillInstanceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 资源包实例分页查询服务
     * Summary: 资源包实例分页查询服务</p>
     */
    public PagequeryAcrespackagecoreInstanceResponse pagequeryAcrespackagecoreInstance(PagequeryAcrespackagecoreInstanceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.pagequeryAcrespackagecoreInstanceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 资源包实例分页查询服务
     * Summary: 资源包实例分页查询服务</p>
     */
    public PagequeryAcrespackagecoreInstanceResponse pagequeryAcrespackagecoreInstanceEx(PagequeryAcrespackagecoreInstanceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.acrespackagecore.instance.pagequery", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new PagequeryAcrespackagecoreInstanceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 资源包操作日志查询服务
     * Summary: 资源包操作日志查询服务</p>
     */
    public QueryAcrespackagecoreInstanceResponse queryAcrespackagecoreInstance(QueryAcrespackagecoreInstanceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryAcrespackagecoreInstanceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 资源包操作日志查询服务
     * Summary: 资源包操作日志查询服务</p>
     */
    public QueryAcrespackagecoreInstanceResponse queryAcrespackagecoreInstanceEx(QueryAcrespackagecoreInstanceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.acrespackagecore.instance.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryAcrespackagecoreInstanceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 由外部业务系统来调用触发抵扣接口
     * Summary: 由外部业务系统来调用触发抵扣接口</p>
     */
    public ApplyRespackageCountResponse applyRespackageCount(ApplyRespackageCountRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.applyRespackageCountEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 由外部业务系统来调用触发抵扣接口
     * Summary: 由外部业务系统来调用触发抵扣接口</p>
     */
    public ApplyRespackageCountResponse applyRespackageCountEx(ApplyRespackageCountRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.respackage.count.apply", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ApplyRespackageCountResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过预留id回调
     * Summary: 通过预留id回调</p>
     */
    public CallbackRespackageCountResponse callbackRespackageCount(CallbackRespackageCountRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.callbackRespackageCountEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 通过预留id回调
     * Summary: 通过预留id回调</p>
     */
    public CallbackRespackageCountResponse callbackRespackageCountEx(CallbackRespackageCountRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.respackage.count.callback", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CallbackRespackageCountResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据租户、抵扣的量价商品查询资源包余量
     * Summary: 根据租户、抵扣的量价商品查询资源包余量</p>
     */
    public QueryRespackageBalanceResponse queryRespackageBalance(QueryRespackageBalanceRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.queryRespackageBalanceEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 根据租户、抵扣的量价商品查询资源包余量
     * Summary: 根据租户、抵扣的量价商品查询资源包余量</p>
     */
    public QueryRespackageBalanceResponse queryRespackageBalanceEx(QueryRespackageBalanceRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.respackage.balance.query", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new QueryRespackageBalanceResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 线上对比线下计量计费资源包配置接口
     * Summary: 线上对比线下计量计费资源包配置接口</p>
     */
    public CheckConfigPreResponse checkConfigPre(CheckConfigPreRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.checkConfigPreEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 线上对比线下计量计费资源包配置接口
     * Summary: 线上对比线下计量计费资源包配置接口</p>
     */
    public CheckConfigPreResponse checkConfigPreEx(CheckConfigPreRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.config.pre.check", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CheckConfigPreResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 预占型抵扣资源包的场景下，提前取消预占
     * Summary: 预占取消</p>
     */
    public CancelRespackageCountResponse cancelRespackageCount(CancelRespackageCountRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.cancelRespackageCountEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 预占型抵扣资源包的场景下，提前取消预占
     * Summary: 预占取消</p>
     */
    public CancelRespackageCountResponse cancelRespackageCountEx(CancelRespackageCountRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.respackage.count.cancel", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new CancelRespackageCountResponse());
    }

    /**
     * <b>description</b> :
     * <p>Description: 导入资源包模板，用作Sit到线上一键上线
     * Summary: 导入资源包模板</p>
     */
    public ImportRespackageTemplateResponse importRespackageTemplate(ImportRespackageTemplateRequest request) throws Exception {
        com.aliyun.teautil.models.RuntimeOptions runtime = new com.aliyun.teautil.models.RuntimeOptions();
        java.util.Map<String, String> headers = new java.util.HashMap<>();
        return this.importRespackageTemplateEx(request, headers, runtime);
    }

    /**
     * <b>description</b> :
     * <p>Description: 导入资源包模板，用作Sit到线上一键上线
     * Summary: 导入资源包模板</p>
     */
    public ImportRespackageTemplateResponse importRespackageTemplateEx(ImportRespackageTemplateRequest request, java.util.Map<String, String> headers, com.aliyun.teautil.models.RuntimeOptions runtime) throws Exception {
        com.aliyun.teautil.Common.validateModel(request);
        return TeaModel.toModel(this.doRequest("1.0", "antcloud.billing.respackage.template.import", "HTTPS", "POST", "/gateway.do", TeaModel.buildMap(request), headers, runtime), new ImportRespackageTemplateResponse());
    }
}
