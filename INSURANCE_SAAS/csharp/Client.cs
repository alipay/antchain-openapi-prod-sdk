// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections;
using System.Collections.Generic;
using System.IO;
using System.Threading.Tasks;

using Tea;
using Tea.Utils;

using AntChain.SDK.INSURANCE_SAAS.Models;

namespace AntChain.SDK.INSURANCE_SAAS
{
    public class Client 
    {
        protected string _endpoint;
        protected string _regionId;
        protected string _accessKeyId;
        protected string _accessKeySecret;
        protected string _protocol;
        protected string _userAgent;
        protected int? _readTimeout;
        protected int? _connectTimeout;
        protected string _httpProxy;
        protected string _httpsProxy;
        protected string _socks5Proxy;
        protected string _socks5NetWork;
        protected string _noProxy;
        protected int? _maxIdleConns;
        protected string _securityToken;
        protected int? _maxIdleTimeMillis;
        protected int? _keepAliveDurationMillis;
        protected int? _maxRequests;
        protected int? _maxRequestsPerHost;

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Init client with Config</para>
        /// </description>
        /// 
        /// <param name="config">
        /// config contains the necessary information to create a client
        /// </param>
        public Client(Config config)
        {
            if (AlibabaCloud.TeaUtil.Common.IsUnset(config))
            {
                throw new TeaException(new Dictionary<string, string>
                {
                    {"code", "ParameterMissing"},
                    {"message", "'config' can not be unset"},
                });
            }
            this._accessKeyId = config.AccessKeyId;
            this._accessKeySecret = config.AccessKeySecret;
            this._securityToken = config.SecurityToken;
            this._endpoint = config.Endpoint;
            this._protocol = config.Protocol;
            this._userAgent = config.UserAgent;
            this._readTimeout = AlibabaCloud.TeaUtil.Common.DefaultNumber(config.ReadTimeout, 20000);
            this._connectTimeout = AlibabaCloud.TeaUtil.Common.DefaultNumber(config.ConnectTimeout, 20000);
            this._httpProxy = config.HttpProxy;
            this._httpsProxy = config.HttpsProxy;
            this._noProxy = config.NoProxy;
            this._socks5Proxy = config.Socks5Proxy;
            this._socks5NetWork = config.Socks5NetWork;
            this._maxIdleConns = AlibabaCloud.TeaUtil.Common.DefaultNumber(config.MaxIdleConns, 60000);
            this._maxIdleTimeMillis = AlibabaCloud.TeaUtil.Common.DefaultNumber(config.MaxIdleTimeMillis, 5);
            this._keepAliveDurationMillis = AlibabaCloud.TeaUtil.Common.DefaultNumber(config.KeepAliveDurationMillis, 5000);
            this._maxRequests = AlibabaCloud.TeaUtil.Common.DefaultNumber(config.MaxRequests, 100);
            this._maxRequestsPerHost = AlibabaCloud.TeaUtil.Common.DefaultNumber(config.MaxRequestsPerHost, 100);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Encapsulate the request and invoke the network</para>
        /// </description>
        /// 
        /// <param name="action">
        /// api name
        /// </param>
        /// <param name="protocol">
        /// http or https
        /// </param>
        /// <param name="method">
        /// e.g. GET
        /// </param>
        /// <param name="pathname">
        /// pathname of every api
        /// </param>
        /// <param name="request">
        /// which contains request params
        /// </param>
        /// <param name="runtime">
        /// which controls some details of call api, such as retry times
        /// </param>
        /// 
        /// <returns>
        /// the response
        /// </returns>
        public Dictionary<string, object> DoRequest(string version, string action, string protocol, string method, string pathname, Dictionary<string, object> request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            Dictionary<string, object> runtime_ = new Dictionary<string, object>
            {
                {"timeouted", "retry"},
                {"readTimeout", AlibabaCloud.TeaUtil.Common.DefaultNumber(runtime.ReadTimeout, _readTimeout)},
                {"connectTimeout", AlibabaCloud.TeaUtil.Common.DefaultNumber(runtime.ConnectTimeout, _connectTimeout)},
                {"httpProxy", AlibabaCloud.TeaUtil.Common.DefaultString(runtime.HttpProxy, _httpProxy)},
                {"httpsProxy", AlibabaCloud.TeaUtil.Common.DefaultString(runtime.HttpsProxy, _httpsProxy)},
                {"noProxy", AlibabaCloud.TeaUtil.Common.DefaultString(runtime.NoProxy, _noProxy)},
                {"maxIdleConns", AlibabaCloud.TeaUtil.Common.DefaultNumber(runtime.MaxIdleConns, _maxIdleConns)},
                {"maxIdleTimeMillis", _maxIdleTimeMillis},
                {"keepAliveDuration", _keepAliveDurationMillis},
                {"maxRequests", _maxRequests},
                {"maxRequestsPerHost", _maxRequestsPerHost},
                {"retry", new Dictionary<string, object>
                {
                    {"retryable", runtime.Autoretry},
                    {"maxAttempts", AlibabaCloud.TeaUtil.Common.DefaultNumber(runtime.MaxAttempts, 3)},
                }},
                {"backoff", new Dictionary<string, object>
                {
                    {"policy", AlibabaCloud.TeaUtil.Common.DefaultString(runtime.BackoffPolicy, "no")},
                    {"period", AlibabaCloud.TeaUtil.Common.DefaultNumber(runtime.BackoffPeriod, 1)},
                }},
                {"ignoreSSL", runtime.IgnoreSSL},
            };

            TeaRequest _lastRequest = null;
            Exception _lastException = null;
            long _now = System.DateTime.Now.Millisecond;
            int _retryTimes = 0;
            while (TeaCore.AllowRetry((IDictionary) runtime_["retry"], _retryTimes, _now))
            {
                if (_retryTimes > 0)
                {
                    int backoffTime = TeaCore.GetBackoffTime((IDictionary)runtime_["backoff"], _retryTimes);
                    if (backoffTime > 0)
                    {
                        TeaCore.Sleep(backoffTime);
                    }
                }
                _retryTimes = _retryTimes + 1;
                try
                {
                    TeaRequest request_ = new TeaRequest();
                    request_.Protocol = AlibabaCloud.TeaUtil.Common.DefaultString(_protocol, protocol);
                    request_.Method = method;
                    request_.Pathname = pathname;
                    request_.Query = new Dictionary<string, string>
                    {
                        {"method", action},
                        {"version", version},
                        {"sign_type", "HmacSHA1"},
                        {"req_time", AntChain.AlipayUtil.AntchainUtils.GetTimestamp()},
                        {"req_msg_id", AntChain.AlipayUtil.AntchainUtils.GetNonce()},
                        {"access_key", _accessKeyId},
                        {"base_sdk_version", "TeaSDK-2.0"},
                        {"sdk_version", "1.13.10"},
                        {"_prod_code", "INSURANCE_SAAS"},
                        {"_prod_channel", "undefined"},
                    };
                    if (!AlibabaCloud.TeaUtil.Common.Empty(_securityToken))
                    {
                        request_.Query["security_token"] = _securityToken;
                    }
                    request_.Headers = TeaConverter.merge<string>
                    (
                        new Dictionary<string, string>()
                        {
                            {"host", AlibabaCloud.TeaUtil.Common.DefaultString(_endpoint, "openapi.antchain.antgroup.com")},
                            {"user-agent", AlibabaCloud.TeaUtil.Common.GetUserAgent(_userAgent)},
                        },
                        headers
                    );
                    Dictionary<string, object> tmp = AlibabaCloud.TeaUtil.Common.AnyifyMapValue(AlibabaCloud.Commons.Common.Query(request));
                    request_.Body = TeaCore.BytesReadable(AlibabaCloud.TeaUtil.Common.ToFormString(tmp));
                    request_.Headers["content-type"] = "application/x-www-form-urlencoded";
                    Dictionary<string, string> signedParam = TeaConverter.merge<string>
                    (
                        request_.Query,
                        AlibabaCloud.Commons.Common.Query(request)
                    );
                    request_.Query["sign"] = AntChain.AlipayUtil.AntchainUtils.GetSignature(signedParam, _accessKeySecret);
                    _lastRequest = request_;
                    TeaResponse response_ = TeaCore.DoAction(request_, runtime_);

                    string raw = AlibabaCloud.TeaUtil.Common.ReadAsString(response_.Body);
                    object obj = AlibabaCloud.TeaUtil.Common.ParseJSON(raw);
                    Dictionary<string, object> res = AlibabaCloud.TeaUtil.Common.AssertAsMap(obj);
                    Dictionary<string, object> resp = AlibabaCloud.TeaUtil.Common.AssertAsMap(res.Get("response"));
                    if (AntChain.AlipayUtil.AntchainUtils.HasError(raw, _accessKeySecret))
                    {
                        throw new TeaException(new Dictionary<string, object>
                        {
                            {"message", resp.Get("result_msg")},
                            {"data", resp},
                            {"code", resp.Get("result_code")},
                        });
                    }
                    return resp;
                }
                catch (Exception e)
                {
                    if (TeaCore.IsRetryable(e))
                    {
                        _lastException = e;
                        continue;
                    }
                    throw e;
                }
            }

            throw new TeaUnretryableException(_lastRequest, _lastException);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Encapsulate the request and invoke the network</para>
        /// </description>
        /// 
        /// <param name="action">
        /// api name
        /// </param>
        /// <param name="protocol">
        /// http or https
        /// </param>
        /// <param name="method">
        /// e.g. GET
        /// </param>
        /// <param name="pathname">
        /// pathname of every api
        /// </param>
        /// <param name="request">
        /// which contains request params
        /// </param>
        /// <param name="runtime">
        /// which controls some details of call api, such as retry times
        /// </param>
        /// 
        /// <returns>
        /// the response
        /// </returns>
        public async Task<Dictionary<string, object>> DoRequestAsync(string version, string action, string protocol, string method, string pathname, Dictionary<string, object> request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            Dictionary<string, object> runtime_ = new Dictionary<string, object>
            {
                {"timeouted", "retry"},
                {"readTimeout", AlibabaCloud.TeaUtil.Common.DefaultNumber(runtime.ReadTimeout, _readTimeout)},
                {"connectTimeout", AlibabaCloud.TeaUtil.Common.DefaultNumber(runtime.ConnectTimeout, _connectTimeout)},
                {"httpProxy", AlibabaCloud.TeaUtil.Common.DefaultString(runtime.HttpProxy, _httpProxy)},
                {"httpsProxy", AlibabaCloud.TeaUtil.Common.DefaultString(runtime.HttpsProxy, _httpsProxy)},
                {"noProxy", AlibabaCloud.TeaUtil.Common.DefaultString(runtime.NoProxy, _noProxy)},
                {"maxIdleConns", AlibabaCloud.TeaUtil.Common.DefaultNumber(runtime.MaxIdleConns, _maxIdleConns)},
                {"maxIdleTimeMillis", _maxIdleTimeMillis},
                {"keepAliveDuration", _keepAliveDurationMillis},
                {"maxRequests", _maxRequests},
                {"maxRequestsPerHost", _maxRequestsPerHost},
                {"retry", new Dictionary<string, object>
                {
                    {"retryable", runtime.Autoretry},
                    {"maxAttempts", AlibabaCloud.TeaUtil.Common.DefaultNumber(runtime.MaxAttempts, 3)},
                }},
                {"backoff", new Dictionary<string, object>
                {
                    {"policy", AlibabaCloud.TeaUtil.Common.DefaultString(runtime.BackoffPolicy, "no")},
                    {"period", AlibabaCloud.TeaUtil.Common.DefaultNumber(runtime.BackoffPeriod, 1)},
                }},
                {"ignoreSSL", runtime.IgnoreSSL},
            };

            TeaRequest _lastRequest = null;
            Exception _lastException = null;
            long _now = System.DateTime.Now.Millisecond;
            int _retryTimes = 0;
            while (TeaCore.AllowRetry((IDictionary) runtime_["retry"], _retryTimes, _now))
            {
                if (_retryTimes > 0)
                {
                    int backoffTime = TeaCore.GetBackoffTime((IDictionary)runtime_["backoff"], _retryTimes);
                    if (backoffTime > 0)
                    {
                        TeaCore.Sleep(backoffTime);
                    }
                }
                _retryTimes = _retryTimes + 1;
                try
                {
                    TeaRequest request_ = new TeaRequest();
                    request_.Protocol = AlibabaCloud.TeaUtil.Common.DefaultString(_protocol, protocol);
                    request_.Method = method;
                    request_.Pathname = pathname;
                    request_.Query = new Dictionary<string, string>
                    {
                        {"method", action},
                        {"version", version},
                        {"sign_type", "HmacSHA1"},
                        {"req_time", AntChain.AlipayUtil.AntchainUtils.GetTimestamp()},
                        {"req_msg_id", AntChain.AlipayUtil.AntchainUtils.GetNonce()},
                        {"access_key", _accessKeyId},
                        {"base_sdk_version", "TeaSDK-2.0"},
                        {"sdk_version", "1.13.10"},
                        {"_prod_code", "INSURANCE_SAAS"},
                        {"_prod_channel", "undefined"},
                    };
                    if (!AlibabaCloud.TeaUtil.Common.Empty(_securityToken))
                    {
                        request_.Query["security_token"] = _securityToken;
                    }
                    request_.Headers = TeaConverter.merge<string>
                    (
                        new Dictionary<string, string>()
                        {
                            {"host", AlibabaCloud.TeaUtil.Common.DefaultString(_endpoint, "openapi.antchain.antgroup.com")},
                            {"user-agent", AlibabaCloud.TeaUtil.Common.GetUserAgent(_userAgent)},
                        },
                        headers
                    );
                    Dictionary<string, object> tmp = AlibabaCloud.TeaUtil.Common.AnyifyMapValue(AlibabaCloud.Commons.Common.Query(request));
                    request_.Body = TeaCore.BytesReadable(AlibabaCloud.TeaUtil.Common.ToFormString(tmp));
                    request_.Headers["content-type"] = "application/x-www-form-urlencoded";
                    Dictionary<string, string> signedParam = TeaConverter.merge<string>
                    (
                        request_.Query,
                        AlibabaCloud.Commons.Common.Query(request)
                    );
                    request_.Query["sign"] = AntChain.AlipayUtil.AntchainUtils.GetSignature(signedParam, _accessKeySecret);
                    _lastRequest = request_;
                    TeaResponse response_ = await TeaCore.DoActionAsync(request_, runtime_);

                    string raw = AlibabaCloud.TeaUtil.Common.ReadAsString(response_.Body);
                    object obj = AlibabaCloud.TeaUtil.Common.ParseJSON(raw);
                    Dictionary<string, object> res = AlibabaCloud.TeaUtil.Common.AssertAsMap(obj);
                    Dictionary<string, object> resp = AlibabaCloud.TeaUtil.Common.AssertAsMap(res.Get("response"));
                    if (AntChain.AlipayUtil.AntchainUtils.HasError(raw, _accessKeySecret))
                    {
                        throw new TeaException(new Dictionary<string, object>
                        {
                            {"message", resp.Get("result_msg")},
                            {"data", resp},
                            {"code", resp.Get("result_code")},
                        });
                    }
                    return resp;
                }
                catch (Exception e)
                {
                    if (TeaCore.IsRetryable(e))
                    {
                        _lastException = e;
                        continue;
                    }
                    throw e;
                }
            }

            throw new TeaUnretryableException(_lastRequest, _lastException);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 客户查询会话记录
        /// Summary: 客户查询会话记录</para>
        /// </description>
        public QueryAasButleragentSessionResponse QueryAasButleragentSession(QueryAasButleragentSessionRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAasButleragentSessionEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 客户查询会话记录
        /// Summary: 客户查询会话记录</para>
        /// </description>
        public async Task<QueryAasButleragentSessionResponse> QueryAasButleragentSessionAsync(QueryAasButleragentSessionRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAasButleragentSessionExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 客户查询会话记录
        /// Summary: 客户查询会话记录</para>
        /// </description>
        public QueryAasButleragentSessionResponse QueryAasButleragentSessionEx(QueryAasButleragentSessionRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAasButleragentSessionResponse>(DoRequest("1.0", "antcloud.insurancesaas.butleragent.session.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 客户查询会话记录
        /// Summary: 客户查询会话记录</para>
        /// </description>
        public async Task<QueryAasButleragentSessionResponse> QueryAasButleragentSessionExAsync(QueryAasButleragentSessionRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAasButleragentSessionResponse>(await DoRequestAsync("1.0", "antcloud.insurancesaas.butleragent.session.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 智能保顾完整方案url获取
        /// Summary: 智能保顾完整方案url获取</para>
        /// </description>
        public GetAasButleragentPlanurlResponse GetAasButleragentPlanurl(GetAasButleragentPlanurlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return GetAasButleragentPlanurlEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 智能保顾完整方案url获取
        /// Summary: 智能保顾完整方案url获取</para>
        /// </description>
        public async Task<GetAasButleragentPlanurlResponse> GetAasButleragentPlanurlAsync(GetAasButleragentPlanurlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await GetAasButleragentPlanurlExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 智能保顾完整方案url获取
        /// Summary: 智能保顾完整方案url获取</para>
        /// </description>
        public GetAasButleragentPlanurlResponse GetAasButleragentPlanurlEx(GetAasButleragentPlanurlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetAasButleragentPlanurlResponse>(DoRequest("1.0", "antcloud.insurancesaas.butleragent.planurl.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 智能保顾完整方案url获取
        /// Summary: 智能保顾完整方案url获取</para>
        /// </description>
        public async Task<GetAasButleragentPlanurlResponse> GetAasButleragentPlanurlExAsync(GetAasButleragentPlanurlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetAasButleragentPlanurlResponse>(await DoRequestAsync("1.0", "antcloud.insurancesaas.butleragent.planurl.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 获取智能保顾会话聊天url
        /// Summary: 获取智能保顾会话聊天url</para>
        /// </description>
        public GetAasButleragentChaturlResponse GetAasButleragentChaturl(GetAasButleragentChaturlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return GetAasButleragentChaturlEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 获取智能保顾会话聊天url
        /// Summary: 获取智能保顾会话聊天url</para>
        /// </description>
        public async Task<GetAasButleragentChaturlResponse> GetAasButleragentChaturlAsync(GetAasButleragentChaturlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await GetAasButleragentChaturlExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 获取智能保顾会话聊天url
        /// Summary: 获取智能保顾会话聊天url</para>
        /// </description>
        public GetAasButleragentChaturlResponse GetAasButleragentChaturlEx(GetAasButleragentChaturlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetAasButleragentChaturlResponse>(DoRequest("1.0", "antcloud.insurancesaas.butleragent.chaturl.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 获取智能保顾会话聊天url
        /// Summary: 获取智能保顾会话聊天url</para>
        /// </description>
        public async Task<GetAasButleragentChaturlResponse> GetAasButleragentChaturlExAsync(GetAasButleragentChaturlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetAasButleragentChaturlResponse>(await DoRequestAsync("1.0", "antcloud.insurancesaas.butleragent.chaturl.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销效果回传接口——媒体
        /// Summary: 保险营销效果回传接口——媒体</para>
        /// </description>
        public CallbackMktLiveeffectResponse CallbackMktLiveeffect(CallbackMktLiveeffectRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CallbackMktLiveeffectEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销效果回传接口——媒体
        /// Summary: 保险营销效果回传接口——媒体</para>
        /// </description>
        public async Task<CallbackMktLiveeffectResponse> CallbackMktLiveeffectAsync(CallbackMktLiveeffectRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CallbackMktLiveeffectExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销效果回传接口——媒体
        /// Summary: 保险营销效果回传接口——媒体</para>
        /// </description>
        public CallbackMktLiveeffectResponse CallbackMktLiveeffectEx(CallbackMktLiveeffectRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMktLiveeffectResponse>(DoRequest("1.0", "antcloud.insurance.mkt.liveeffect.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销效果回传接口——媒体
        /// Summary: 保险营销效果回传接口——媒体</para>
        /// </description>
        public async Task<CallbackMktLiveeffectResponse> CallbackMktLiveeffectExAsync(CallbackMktLiveeffectRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMktLiveeffectResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mkt.liveeffect.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险实时营销提交
        /// Summary: 保险实时营销提交</para>
        /// </description>
        public ApplyMktRealtimemktResponse ApplyMktRealtimemkt(ApplyMktRealtimemktRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ApplyMktRealtimemktEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险实时营销提交
        /// Summary: 保险实时营销提交</para>
        /// </description>
        public async Task<ApplyMktRealtimemktResponse> ApplyMktRealtimemktAsync(ApplyMktRealtimemktRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ApplyMktRealtimemktExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险实时营销提交
        /// Summary: 保险实时营销提交</para>
        /// </description>
        public ApplyMktRealtimemktResponse ApplyMktRealtimemktEx(ApplyMktRealtimemktRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyMktRealtimemktResponse>(DoRequest("1.0", "antcloud.insurance.mkt.realtimemkt.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险实时营销提交
        /// Summary: 保险实时营销提交</para>
        /// </description>
        public async Task<ApplyMktRealtimemktResponse> ApplyMktRealtimemktExAsync(ApplyMktRealtimemktRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyMktRealtimemktResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mkt.realtimemkt.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保司营销监测数据回传
        /// Summary: 保司营销监测数据回传</para>
        /// </description>
        public CallbackMktMonitordataResponse CallbackMktMonitordata(CallbackMktMonitordataRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CallbackMktMonitordataEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保司营销监测数据回传
        /// Summary: 保司营销监测数据回传</para>
        /// </description>
        public async Task<CallbackMktMonitordataResponse> CallbackMktMonitordataAsync(CallbackMktMonitordataRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CallbackMktMonitordataExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保司营销监测数据回传
        /// Summary: 保司营销监测数据回传</para>
        /// </description>
        public CallbackMktMonitordataResponse CallbackMktMonitordataEx(CallbackMktMonitordataRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMktMonitordataResponse>(DoRequest("1.0", "antcloud.insurance.mkt.monitordata.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保司营销监测数据回传
        /// Summary: 保司营销监测数据回传</para>
        /// </description>
        public async Task<CallbackMktMonitordataResponse> CallbackMktMonitordataExAsync(CallbackMktMonitordataRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMktMonitordataResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mkt.monitordata.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理想蚂蚁保项目
        /// Summary: 理想蚂蚁保项目</para>
        /// </description>
        public NotifyEmbedoemautoinsuranceEventResponse NotifyEmbedoemautoinsuranceEvent(NotifyEmbedoemautoinsuranceEventRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return NotifyEmbedoemautoinsuranceEventEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理想蚂蚁保项目
        /// Summary: 理想蚂蚁保项目</para>
        /// </description>
        public async Task<NotifyEmbedoemautoinsuranceEventResponse> NotifyEmbedoemautoinsuranceEventAsync(NotifyEmbedoemautoinsuranceEventRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await NotifyEmbedoemautoinsuranceEventExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理想蚂蚁保项目
        /// Summary: 理想蚂蚁保项目</para>
        /// </description>
        public NotifyEmbedoemautoinsuranceEventResponse NotifyEmbedoemautoinsuranceEventEx(NotifyEmbedoemautoinsuranceEventRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyEmbedoemautoinsuranceEventResponse>(DoRequest("1.0", "antcloud.insurance.embedoemautoinsurance.event.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理想蚂蚁保项目
        /// Summary: 理想蚂蚁保项目</para>
        /// </description>
        public async Task<NotifyEmbedoemautoinsuranceEventResponse> NotifyEmbedoemautoinsuranceEventExAsync(NotifyEmbedoemautoinsuranceEventRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyEmbedoemautoinsuranceEventResponse>(await DoRequestAsync("1.0", "antcloud.insurance.embedoemautoinsurance.event.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 媒体点击统计数据回传
        /// Summary: 媒体点击统计数据回传</para>
        /// </description>
        public CallbackMktMediastatisticaldataResponse CallbackMktMediastatisticaldata(CallbackMktMediastatisticaldataRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CallbackMktMediastatisticaldataEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 媒体点击统计数据回传
        /// Summary: 媒体点击统计数据回传</para>
        /// </description>
        public async Task<CallbackMktMediastatisticaldataResponse> CallbackMktMediastatisticaldataAsync(CallbackMktMediastatisticaldataRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CallbackMktMediastatisticaldataExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 媒体点击统计数据回传
        /// Summary: 媒体点击统计数据回传</para>
        /// </description>
        public CallbackMktMediastatisticaldataResponse CallbackMktMediastatisticaldataEx(CallbackMktMediastatisticaldataRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMktMediastatisticaldataResponse>(DoRequest("1.0", "antcloud.insurance.mkt.mediastatisticaldata.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 媒体点击统计数据回传
        /// Summary: 媒体点击统计数据回传</para>
        /// </description>
        public async Task<CallbackMktMediastatisticaldataResponse> CallbackMktMediastatisticaldataExAsync(CallbackMktMediastatisticaldataRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMktMediastatisticaldataResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mkt.mediastatisticaldata.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销效果节点数据（简版）
        /// Summary: 营销效果节点数据（简版）</para>
        /// </description>
        public CallbackMktEffectsimpleResponse CallbackMktEffectsimple(CallbackMktEffectsimpleRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CallbackMktEffectsimpleEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销效果节点数据（简版）
        /// Summary: 营销效果节点数据（简版）</para>
        /// </description>
        public async Task<CallbackMktEffectsimpleResponse> CallbackMktEffectsimpleAsync(CallbackMktEffectsimpleRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CallbackMktEffectsimpleExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销效果节点数据（简版）
        /// Summary: 营销效果节点数据（简版）</para>
        /// </description>
        public CallbackMktEffectsimpleResponse CallbackMktEffectsimpleEx(CallbackMktEffectsimpleRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMktEffectsimpleResponse>(DoRequest("1.0", "antcloud.insurance.mkt.effectsimple.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销效果节点数据（简版）
        /// Summary: 营销效果节点数据（简版）</para>
        /// </description>
        public async Task<CallbackMktEffectsimpleResponse> CallbackMktEffectsimpleExAsync(CallbackMktEffectsimpleRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMktEffectsimpleResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mkt.effectsimple.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销服务商人群圈选
        /// Summary: 保险营销服务商人群圈选</para>
        /// </description>
        public ApplyMktserviceproviderAudiencecircleResponse ApplyMktserviceproviderAudiencecircle(ApplyMktserviceproviderAudiencecircleRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ApplyMktserviceproviderAudiencecircleEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销服务商人群圈选
        /// Summary: 保险营销服务商人群圈选</para>
        /// </description>
        public async Task<ApplyMktserviceproviderAudiencecircleResponse> ApplyMktserviceproviderAudiencecircleAsync(ApplyMktserviceproviderAudiencecircleRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ApplyMktserviceproviderAudiencecircleExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销服务商人群圈选
        /// Summary: 保险营销服务商人群圈选</para>
        /// </description>
        public ApplyMktserviceproviderAudiencecircleResponse ApplyMktserviceproviderAudiencecircleEx(ApplyMktserviceproviderAudiencecircleRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyMktserviceproviderAudiencecircleResponse>(DoRequest("1.0", "antcloud.insurance.mktserviceprovider.audiencecircle.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销服务商人群圈选
        /// Summary: 保险营销服务商人群圈选</para>
        /// </description>
        public async Task<ApplyMktserviceproviderAudiencecircleResponse> ApplyMktserviceproviderAudiencecircleExAsync(ApplyMktserviceproviderAudiencecircleRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyMktserviceproviderAudiencecircleResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mktserviceprovider.audiencecircle.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡活跃度查询
        /// Summary: 银行卡活跃度查询</para>
        /// </description>
        public QueryAasBankcardLivenessResponse QueryAasBankcardLiveness(QueryAasBankcardLivenessRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAasBankcardLivenessEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡活跃度查询
        /// Summary: 银行卡活跃度查询</para>
        /// </description>
        public async Task<QueryAasBankcardLivenessResponse> QueryAasBankcardLivenessAsync(QueryAasBankcardLivenessRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAasBankcardLivenessExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡活跃度查询
        /// Summary: 银行卡活跃度查询</para>
        /// </description>
        public QueryAasBankcardLivenessResponse QueryAasBankcardLivenessEx(QueryAasBankcardLivenessRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAasBankcardLivenessResponse>(DoRequest("1.0", "antcloud.insurancesaas.bankcard.liveness.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡活跃度查询
        /// Summary: 银行卡活跃度查询</para>
        /// </description>
        public async Task<QueryAasBankcardLivenessResponse> QueryAasBankcardLivenessExAsync(QueryAasBankcardLivenessRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAasBankcardLivenessResponse>(await DoRequestAsync("1.0", "antcloud.insurancesaas.bankcard.liveness.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 付款后数据回传
        /// Summary: 付款后数据回传</para>
        /// </description>
        public CallbackAasBankcardLivenessResponse CallbackAasBankcardLiveness(CallbackAasBankcardLivenessRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CallbackAasBankcardLivenessEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 付款后数据回传
        /// Summary: 付款后数据回传</para>
        /// </description>
        public async Task<CallbackAasBankcardLivenessResponse> CallbackAasBankcardLivenessAsync(CallbackAasBankcardLivenessRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CallbackAasBankcardLivenessExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 付款后数据回传
        /// Summary: 付款后数据回传</para>
        /// </description>
        public CallbackAasBankcardLivenessResponse CallbackAasBankcardLivenessEx(CallbackAasBankcardLivenessRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackAasBankcardLivenessResponse>(DoRequest("1.0", "antcloud.insurancesaas.bankcard.liveness.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 付款后数据回传
        /// Summary: 付款后数据回传</para>
        /// </description>
        public async Task<CallbackAasBankcardLivenessResponse> CallbackAasBankcardLivenessExAsync(CallbackAasBankcardLivenessRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackAasBankcardLivenessResponse>(await DoRequestAsync("1.0", "antcloud.insurancesaas.bankcard.liveness.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡活跃度查询
        /// Summary: 银行卡活跃度查询</para>
        /// </description>
        public QueryAasDataBankcardlivenessResponse QueryAasDataBankcardliveness(QueryAasDataBankcardlivenessRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAasDataBankcardlivenessEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡活跃度查询
        /// Summary: 银行卡活跃度查询</para>
        /// </description>
        public async Task<QueryAasDataBankcardlivenessResponse> QueryAasDataBankcardlivenessAsync(QueryAasDataBankcardlivenessRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAasDataBankcardlivenessExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡活跃度查询
        /// Summary: 银行卡活跃度查询</para>
        /// </description>
        public QueryAasDataBankcardlivenessResponse QueryAasDataBankcardlivenessEx(QueryAasDataBankcardlivenessRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAasDataBankcardlivenessResponse>(DoRequest("1.0", "antcloud.insurancesaas.data.bankcardliveness.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡活跃度查询
        /// Summary: 银行卡活跃度查询</para>
        /// </description>
        public async Task<QueryAasDataBankcardlivenessResponse> QueryAasDataBankcardlivenessExAsync(QueryAasDataBankcardlivenessRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAasDataBankcardlivenessResponse>(await DoRequestAsync("1.0", "antcloud.insurancesaas.data.bankcardliveness.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 付款后数据回传
        /// Summary: 付款后数据回传</para>
        /// </description>
        public CallbackAasDataBankcardlivenessResponse CallbackAasDataBankcardliveness(CallbackAasDataBankcardlivenessRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CallbackAasDataBankcardlivenessEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 付款后数据回传
        /// Summary: 付款后数据回传</para>
        /// </description>
        public async Task<CallbackAasDataBankcardlivenessResponse> CallbackAasDataBankcardlivenessAsync(CallbackAasDataBankcardlivenessRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CallbackAasDataBankcardlivenessExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 付款后数据回传
        /// Summary: 付款后数据回传</para>
        /// </description>
        public CallbackAasDataBankcardlivenessResponse CallbackAasDataBankcardlivenessEx(CallbackAasDataBankcardlivenessRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackAasDataBankcardlivenessResponse>(DoRequest("1.0", "antcloud.insurancesaas.data.bankcardliveness.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 付款后数据回传
        /// Summary: 付款后数据回传</para>
        /// </description>
        public async Task<CallbackAasDataBankcardlivenessResponse> CallbackAasDataBankcardlivenessExAsync(CallbackAasDataBankcardlivenessRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackAasDataBankcardlivenessResponse>(await DoRequestAsync("1.0", "antcloud.insurancesaas.data.bankcardliveness.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 付款后数据回传v2-含第四期至第十三期扣款字段
        /// Summary: 付款后数据回传v2-含第四期至第十三期扣款字段</para>
        /// </description>
        public V2AasDataBankcardlivenessCallbackResponse V2AasDataBankcardlivenessCallback(V2AasDataBankcardlivenessCallbackRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return V2AasDataBankcardlivenessCallbackEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 付款后数据回传v2-含第四期至第十三期扣款字段
        /// Summary: 付款后数据回传v2-含第四期至第十三期扣款字段</para>
        /// </description>
        public async Task<V2AasDataBankcardlivenessCallbackResponse> V2AasDataBankcardlivenessCallbackAsync(V2AasDataBankcardlivenessCallbackRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await V2AasDataBankcardlivenessCallbackExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 付款后数据回传v2-含第四期至第十三期扣款字段
        /// Summary: 付款后数据回传v2-含第四期至第十三期扣款字段</para>
        /// </description>
        public V2AasDataBankcardlivenessCallbackResponse V2AasDataBankcardlivenessCallbackEx(V2AasDataBankcardlivenessCallbackRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<V2AasDataBankcardlivenessCallbackResponse>(DoRequest("1.0", "antcloud.insurancesaas.data.bankcardliveness.callback.v2", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 付款后数据回传v2-含第四期至第十三期扣款字段
        /// Summary: 付款后数据回传v2-含第四期至第十三期扣款字段</para>
        /// </description>
        public async Task<V2AasDataBankcardlivenessCallbackResponse> V2AasDataBankcardlivenessCallbackExAsync(V2AasDataBankcardlivenessCallbackRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<V2AasDataBankcardlivenessCallbackResponse>(await DoRequestAsync("1.0", "antcloud.insurancesaas.data.bankcardliveness.callback.v2", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销人群底包析出结果查询
        /// Summary: 营销人群底包析出结果查询</para>
        /// </description>
        public GetMktExtresulturlResponse GetMktExtresulturl(GetMktExtresulturlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return GetMktExtresulturlEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销人群底包析出结果查询
        /// Summary: 营销人群底包析出结果查询</para>
        /// </description>
        public async Task<GetMktExtresulturlResponse> GetMktExtresulturlAsync(GetMktExtresulturlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await GetMktExtresulturlExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销人群底包析出结果查询
        /// Summary: 营销人群底包析出结果查询</para>
        /// </description>
        public GetMktExtresulturlResponse GetMktExtresulturlEx(GetMktExtresulturlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetMktExtresulturlResponse>(DoRequest("1.0", "antcloud.insurance.mkt.extresulturl.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销人群底包析出结果查询
        /// Summary: 营销人群底包析出结果查询</para>
        /// </description>
        public async Task<GetMktExtresulturlResponse> GetMktExtresulturlExAsync(GetMktExtresulturlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetMktExtresulturlResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mkt.extresulturl.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 商机接收-既往症人群评分-对客
        /// Summary: 商机接收-既往症人群评分-对客</para>
        /// </description>
        public ReceiveLeadOpportunitiesResponse ReceiveLeadOpportunities(ReceiveLeadOpportunitiesRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ReceiveLeadOpportunitiesEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 商机接收-既往症人群评分-对客
        /// Summary: 商机接收-既往症人群评分-对客</para>
        /// </description>
        public async Task<ReceiveLeadOpportunitiesResponse> ReceiveLeadOpportunitiesAsync(ReceiveLeadOpportunitiesRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ReceiveLeadOpportunitiesExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 商机接收-既往症人群评分-对客
        /// Summary: 商机接收-既往症人群评分-对客</para>
        /// </description>
        public ReceiveLeadOpportunitiesResponse ReceiveLeadOpportunitiesEx(ReceiveLeadOpportunitiesRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.insurance.lead.opportunities.receive",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ReceiveLeadOpportunitiesResponse receiveLeadOpportunitiesResponse = new ReceiveLeadOpportunitiesResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return receiveLeadOpportunitiesResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ReceiveLeadOpportunitiesResponse>(DoRequest("1.0", "antcloud.insurance.lead.opportunities.receive", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 商机接收-既往症人群评分-对客
        /// Summary: 商机接收-既往症人群评分-对客</para>
        /// </description>
        public async Task<ReceiveLeadOpportunitiesResponse> ReceiveLeadOpportunitiesExAsync(ReceiveLeadOpportunitiesRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.insurance.lead.opportunities.receive",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ReceiveLeadOpportunitiesResponse receiveLeadOpportunitiesResponse = new ReceiveLeadOpportunitiesResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return receiveLeadOpportunitiesResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ReceiveLeadOpportunitiesResponse>(await DoRequestAsync("1.0", "antcloud.insurance.lead.opportunities.receive", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 既往症线索供给方评分结果文件回传
        /// Summary: 既往症线索供给方评分结果文件回传</para>
        /// </description>
        public PostbackLeadReceiveResponse PostbackLeadReceive(PostbackLeadReceiveRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return PostbackLeadReceiveEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 既往症线索供给方评分结果文件回传
        /// Summary: 既往症线索供给方评分结果文件回传</para>
        /// </description>
        public async Task<PostbackLeadReceiveResponse> PostbackLeadReceiveAsync(PostbackLeadReceiveRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await PostbackLeadReceiveExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 既往症线索供给方评分结果文件回传
        /// Summary: 既往症线索供给方评分结果文件回传</para>
        /// </description>
        public PostbackLeadReceiveResponse PostbackLeadReceiveEx(PostbackLeadReceiveRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.insurance.lead.receive.postback",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    PostbackLeadReceiveResponse postbackLeadReceiveResponse = new PostbackLeadReceiveResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return postbackLeadReceiveResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<PostbackLeadReceiveResponse>(DoRequest("1.0", "antcloud.insurance.lead.receive.postback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 既往症线索供给方评分结果文件回传
        /// Summary: 既往症线索供给方评分结果文件回传</para>
        /// </description>
        public async Task<PostbackLeadReceiveResponse> PostbackLeadReceiveExAsync(PostbackLeadReceiveRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.insurance.lead.receive.postback",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    PostbackLeadReceiveResponse postbackLeadReceiveResponse = new PostbackLeadReceiveResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return postbackLeadReceiveResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<PostbackLeadReceiveResponse>(await DoRequestAsync("1.0", "antcloud.insurance.lead.receive.postback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 寿险-营销效果回传
        /// Summary: 寿险-营销效果回传</para>
        /// </description>
        public CallbackMktLifeeffectResponse CallbackMktLifeeffect(CallbackMktLifeeffectRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CallbackMktLifeeffectEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 寿险-营销效果回传
        /// Summary: 寿险-营销效果回传</para>
        /// </description>
        public async Task<CallbackMktLifeeffectResponse> CallbackMktLifeeffectAsync(CallbackMktLifeeffectRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CallbackMktLifeeffectExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 寿险-营销效果回传
        /// Summary: 寿险-营销效果回传</para>
        /// </description>
        public CallbackMktLifeeffectResponse CallbackMktLifeeffectEx(CallbackMktLifeeffectRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMktLifeeffectResponse>(DoRequest("1.0", "antcloud.insurance.mkt.lifeeffect.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 寿险-营销效果回传
        /// Summary: 寿险-营销效果回传</para>
        /// </description>
        public async Task<CallbackMktLifeeffectResponse> CallbackMktLifeeffectExAsync(CallbackMktLifeeffectRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMktLifeeffectResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mkt.lifeeffect.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 寿险营销线索登记
        /// Summary: 寿险营销线索登记</para>
        /// </description>
        public NotifyMktLifeleadResponse NotifyMktLifelead(NotifyMktLifeleadRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return NotifyMktLifeleadEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 寿险营销线索登记
        /// Summary: 寿险营销线索登记</para>
        /// </description>
        public async Task<NotifyMktLifeleadResponse> NotifyMktLifeleadAsync(NotifyMktLifeleadRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await NotifyMktLifeleadExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 寿险营销线索登记
        /// Summary: 寿险营销线索登记</para>
        /// </description>
        public NotifyMktLifeleadResponse NotifyMktLifeleadEx(NotifyMktLifeleadRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyMktLifeleadResponse>(DoRequest("1.0", "antcloud.insurance.mkt.lifelead.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 寿险营销线索登记
        /// Summary: 寿险营销线索登记</para>
        /// </description>
        public async Task<NotifyMktLifeleadResponse> NotifyMktLifeleadExAsync(NotifyMktLifeleadRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyMktLifeleadResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mkt.lifelead.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 接收外部服务商外呼回执
        /// Summary: 接收外部服务商外呼回执</para>
        /// </description>
        public ReceiptMktLifeleadResponse ReceiptMktLifelead(ReceiptMktLifeleadRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ReceiptMktLifeleadEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 接收外部服务商外呼回执
        /// Summary: 接收外部服务商外呼回执</para>
        /// </description>
        public async Task<ReceiptMktLifeleadResponse> ReceiptMktLifeleadAsync(ReceiptMktLifeleadRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ReceiptMktLifeleadExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 接收外部服务商外呼回执
        /// Summary: 接收外部服务商外呼回执</para>
        /// </description>
        public ReceiptMktLifeleadResponse ReceiptMktLifeleadEx(ReceiptMktLifeleadRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ReceiptMktLifeleadResponse>(DoRequest("1.0", "antcloud.insurance.mkt.lifelead.receipt", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 接收外部服务商外呼回执
        /// Summary: 接收外部服务商外呼回执</para>
        /// </description>
        public async Task<ReceiptMktLifeleadResponse> ReceiptMktLifeleadExAsync(ReceiptMktLifeleadRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ReceiptMktLifeleadResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mkt.lifelead.receipt", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 寿险营销线索登记
        /// Summary: 寿险营销线索登记</para>
        /// </description>
        public RegisterMktLifeleadResponse RegisterMktLifelead(RegisterMktLifeleadRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return RegisterMktLifeleadEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 寿险营销线索登记
        /// Summary: 寿险营销线索登记</para>
        /// </description>
        public async Task<RegisterMktLifeleadResponse> RegisterMktLifeleadAsync(RegisterMktLifeleadRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await RegisterMktLifeleadExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 寿险营销线索登记
        /// Summary: 寿险营销线索登记</para>
        /// </description>
        public RegisterMktLifeleadResponse RegisterMktLifeleadEx(RegisterMktLifeleadRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<RegisterMktLifeleadResponse>(DoRequest("1.0", "antcloud.insurance.mkt.lifelead.register", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 寿险营销线索登记
        /// Summary: 寿险营销线索登记</para>
        /// </description>
        public async Task<RegisterMktLifeleadResponse> RegisterMktLifeleadExAsync(RegisterMktLifeleadRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<RegisterMktLifeleadResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mkt.lifelead.register", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险询报价结果查询
        /// Summary: 保险询报价结果查询</para>
        /// </description>
        public QueryInquiryResponse QueryInquiry(QueryInquiryRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryInquiryEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险询报价结果查询
        /// Summary: 保险询报价结果查询</para>
        /// </description>
        public async Task<QueryInquiryResponse> QueryInquiryAsync(QueryInquiryRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryInquiryExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险询报价结果查询
        /// Summary: 保险询报价结果查询</para>
        /// </description>
        public QueryInquiryResponse QueryInquiryEx(QueryInquiryRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryInquiryResponse>(DoRequest("1.0", "antcloud.insurance.inquiry.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险询报价结果查询
        /// Summary: 保险询报价结果查询</para>
        /// </description>
        public async Task<QueryInquiryResponse> QueryInquiryExAsync(QueryInquiryRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryInquiryResponse>(await DoRequestAsync("1.0", "antcloud.insurance.inquiry.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险产品询价
        /// Summary: 保险产品询价</para>
        /// </description>
        public SubmitInquiryResponse SubmitInquiry(SubmitInquiryRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return SubmitInquiryEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险产品询价
        /// Summary: 保险产品询价</para>
        /// </description>
        public async Task<SubmitInquiryResponse> SubmitInquiryAsync(SubmitInquiryRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await SubmitInquiryExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险产品询价
        /// Summary: 保险产品询价</para>
        /// </description>
        public SubmitInquiryResponse SubmitInquiryEx(SubmitInquiryRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<SubmitInquiryResponse>(DoRequest("1.0", "antcloud.insurance.inquiry.submit", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险产品询价
        /// Summary: 保险产品询价</para>
        /// </description>
        public async Task<SubmitInquiryResponse> SubmitInquiryExAsync(SubmitInquiryRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<SubmitInquiryResponse>(await DoRequestAsync("1.0", "antcloud.insurance.inquiry.submit", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 历史灾害查询
        /// Summary: 历史灾害数据查询</para>
        /// </description>
        public QueryDataDisasterResponse QueryDataDisaster(QueryDataDisasterRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryDataDisasterEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 历史灾害查询
        /// Summary: 历史灾害数据查询</para>
        /// </description>
        public async Task<QueryDataDisasterResponse> QueryDataDisasterAsync(QueryDataDisasterRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryDataDisasterExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 历史灾害查询
        /// Summary: 历史灾害数据查询</para>
        /// </description>
        public QueryDataDisasterResponse QueryDataDisasterEx(QueryDataDisasterRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryDataDisasterResponse>(DoRequest("1.0", "antcloud.insurance.data.disaster.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 历史灾害查询
        /// Summary: 历史灾害数据查询</para>
        /// </description>
        public async Task<QueryDataDisasterResponse> QueryDataDisasterExAsync(QueryDataDisasterRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryDataDisasterResponse>(await DoRequestAsync("1.0", "antcloud.insurance.data.disaster.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 实时天气预警
        /// Summary: 实时天气预警</para>
        /// </description>
        public QueryDataWeatherResponse QueryDataWeather(QueryDataWeatherRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryDataWeatherEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 实时天气预警
        /// Summary: 实时天气预警</para>
        /// </description>
        public async Task<QueryDataWeatherResponse> QueryDataWeatherAsync(QueryDataWeatherRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryDataWeatherExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 实时天气预警
        /// Summary: 实时天气预警</para>
        /// </description>
        public QueryDataWeatherResponse QueryDataWeatherEx(QueryDataWeatherRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryDataWeatherResponse>(DoRequest("1.0", "antcloud.insurance.data.weather.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 实时天气预警
        /// Summary: 实时天气预警</para>
        /// </description>
        public async Task<QueryDataWeatherResponse> QueryDataWeatherExAsync(QueryDataWeatherRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryDataWeatherResponse>(await DoRequestAsync("1.0", "antcloud.insurance.data.weather.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报价接口同步接口
        /// Summary: 报价接口同步接口</para>
        /// </description>
        public SyncQuoteResponse SyncQuote(SyncQuoteRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return SyncQuoteEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报价接口同步接口
        /// Summary: 报价接口同步接口</para>
        /// </description>
        public async Task<SyncQuoteResponse> SyncQuoteAsync(SyncQuoteRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await SyncQuoteExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报价接口同步接口
        /// Summary: 报价接口同步接口</para>
        /// </description>
        public SyncQuoteResponse SyncQuoteEx(SyncQuoteRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<SyncQuoteResponse>(DoRequest("1.0", "antcloud.insurance.quote.sync", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报价接口同步接口
        /// Summary: 报价接口同步接口</para>
        /// </description>
        public async Task<SyncQuoteResponse> SyncQuoteExAsync(SyncQuoteRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<SyncQuoteResponse>(await DoRequestAsync("1.0", "antcloud.insurance.quote.sync", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 承保自核申请接口
        /// Summary: 承保自核申请接口</para>
        /// </description>
        public ApplyUnderwritingResponse ApplyUnderwriting(ApplyUnderwritingRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ApplyUnderwritingEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 承保自核申请接口
        /// Summary: 承保自核申请接口</para>
        /// </description>
        public async Task<ApplyUnderwritingResponse> ApplyUnderwritingAsync(ApplyUnderwritingRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ApplyUnderwritingExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 承保自核申请接口
        /// Summary: 承保自核申请接口</para>
        /// </description>
        public ApplyUnderwritingResponse ApplyUnderwritingEx(ApplyUnderwritingRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyUnderwritingResponse>(DoRequest("1.0", "antcloud.insurance.underwriting.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 承保自核申请接口
        /// Summary: 承保自核申请接口</para>
        /// </description>
        public async Task<ApplyUnderwritingResponse> ApplyUnderwritingExAsync(ApplyUnderwritingRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyUnderwritingResponse>(await DoRequestAsync("1.0", "antcloud.insurance.underwriting.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 承保自核结果查询接口
        /// Summary: 承保自核结果查询接口</para>
        /// </description>
        public QueryUnderwritingResponse QueryUnderwriting(QueryUnderwritingRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryUnderwritingEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 承保自核结果查询接口
        /// Summary: 承保自核结果查询接口</para>
        /// </description>
        public async Task<QueryUnderwritingResponse> QueryUnderwritingAsync(QueryUnderwritingRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryUnderwritingExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 承保自核结果查询接口
        /// Summary: 承保自核结果查询接口</para>
        /// </description>
        public QueryUnderwritingResponse QueryUnderwritingEx(QueryUnderwritingRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryUnderwritingResponse>(DoRequest("1.0", "antcloud.insurance.underwriting.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 承保自核结果查询接口
        /// Summary: 承保自核结果查询接口</para>
        /// </description>
        public async Task<QueryUnderwritingResponse> QueryUnderwritingExAsync(QueryUnderwritingRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryUnderwritingResponse>(await DoRequestAsync("1.0", "antcloud.insurance.underwriting.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据保单号查询保单附件，并返回一个有效期为7天的ossurl
        /// Summary: 保险科技保单附件查询接口</para>
        /// </description>
        public QueryPolicyFileResponse QueryPolicyFile(QueryPolicyFileRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryPolicyFileEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据保单号查询保单附件，并返回一个有效期为7天的ossurl
        /// Summary: 保险科技保单附件查询接口</para>
        /// </description>
        public async Task<QueryPolicyFileResponse> QueryPolicyFileAsync(QueryPolicyFileRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryPolicyFileExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据保单号查询保单附件，并返回一个有效期为7天的ossurl
        /// Summary: 保险科技保单附件查询接口</para>
        /// </description>
        public QueryPolicyFileResponse QueryPolicyFileEx(QueryPolicyFileRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryPolicyFileResponse>(DoRequest("1.0", "antcloud.insurance.policy.file.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据保单号查询保单附件，并返回一个有效期为7天的ossurl
        /// Summary: 保险科技保单附件查询接口</para>
        /// </description>
        public async Task<QueryPolicyFileResponse> QueryPolicyFileExAsync(QueryPolicyFileRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryPolicyFileResponse>(await DoRequestAsync("1.0", "antcloud.insurance.policy.file.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险SaaS投保申请接口
        /// Summary: 投保申请接口</para>
        /// </description>
        public ApplyInsureResponse ApplyInsure(ApplyInsureRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ApplyInsureEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险SaaS投保申请接口
        /// Summary: 投保申请接口</para>
        /// </description>
        public async Task<ApplyInsureResponse> ApplyInsureAsync(ApplyInsureRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ApplyInsureExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险SaaS投保申请接口
        /// Summary: 投保申请接口</para>
        /// </description>
        public ApplyInsureResponse ApplyInsureEx(ApplyInsureRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyInsureResponse>(DoRequest("1.0", "antcloud.insurance.insure.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险SaaS投保申请接口
        /// Summary: 投保申请接口</para>
        /// </description>
        public async Task<ApplyInsureResponse> ApplyInsureExAsync(ApplyInsureRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyInsureResponse>(await DoRequestAsync("1.0", "antcloud.insurance.insure.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保单结果同步，注意：基于投保信息的保单结果同步。
        /// Summary: 保单结果同步（依赖投保申请）</para>
        /// </description>
        public NotifyPolicyResultResponse NotifyPolicyResult(NotifyPolicyResultRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return NotifyPolicyResultEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保单结果同步，注意：基于投保信息的保单结果同步。
        /// Summary: 保单结果同步（依赖投保申请）</para>
        /// </description>
        public async Task<NotifyPolicyResultResponse> NotifyPolicyResultAsync(NotifyPolicyResultRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await NotifyPolicyResultExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保单结果同步，注意：基于投保信息的保单结果同步。
        /// Summary: 保单结果同步（依赖投保申请）</para>
        /// </description>
        public NotifyPolicyResultResponse NotifyPolicyResultEx(NotifyPolicyResultRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyPolicyResultResponse>(DoRequest("1.0", "antcloud.insurance.policy.result.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保单结果同步，注意：基于投保信息的保单结果同步。
        /// Summary: 保单结果同步（依赖投保申请）</para>
        /// </description>
        public async Task<NotifyPolicyResultResponse> NotifyPolicyResultExAsync(NotifyPolicyResultRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyPolicyResultResponse>(await DoRequestAsync("1.0", "antcloud.insurance.policy.result.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报案接口
        /// Summary: 保险科技 报案接口</para>
        /// </description>
        public ApplyClaimResponse ApplyClaim(ApplyClaimRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ApplyClaimEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报案接口
        /// Summary: 保险科技 报案接口</para>
        /// </description>
        public async Task<ApplyClaimResponse> ApplyClaimAsync(ApplyClaimRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ApplyClaimExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报案接口
        /// Summary: 保险科技 报案接口</para>
        /// </description>
        public ApplyClaimResponse ApplyClaimEx(ApplyClaimRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyClaimResponse>(DoRequest("1.0", "antcloud.insurance.claim.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报案接口
        /// Summary: 保险科技 报案接口</para>
        /// </description>
        public async Task<ApplyClaimResponse> ApplyClaimExAsync(ApplyClaimRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyClaimResponse>(await DoRequestAsync("1.0", "antcloud.insurance.claim.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报案撤销（场景端）
        /// Summary: 报案撤销（场景端）</para>
        /// </description>
        public CancelClaimResponse CancelClaim(CancelClaimRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CancelClaimEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报案撤销（场景端）
        /// Summary: 报案撤销（场景端）</para>
        /// </description>
        public async Task<CancelClaimResponse> CancelClaimAsync(CancelClaimRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CancelClaimExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报案撤销（场景端）
        /// Summary: 报案撤销（场景端）</para>
        /// </description>
        public CancelClaimResponse CancelClaimEx(CancelClaimRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CancelClaimResponse>(DoRequest("1.0", "antcloud.insurance.claim.cancel", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报案撤销（场景端）
        /// Summary: 报案撤销（场景端）</para>
        /// </description>
        public async Task<CancelClaimResponse> CancelClaimExAsync(CancelClaimRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CancelClaimResponse>(await DoRequestAsync("1.0", "antcloud.insurance.claim.cancel", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报案材料更新（场景端）
        /// Summary: 报案材料更新（场景端）</para>
        /// </description>
        public UpdateClaimMaterialResponse UpdateClaimMaterial(UpdateClaimMaterialRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return UpdateClaimMaterialEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报案材料更新（场景端）
        /// Summary: 报案材料更新（场景端）</para>
        /// </description>
        public async Task<UpdateClaimMaterialResponse> UpdateClaimMaterialAsync(UpdateClaimMaterialRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await UpdateClaimMaterialExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报案材料更新（场景端）
        /// Summary: 报案材料更新（场景端）</para>
        /// </description>
        public UpdateClaimMaterialResponse UpdateClaimMaterialEx(UpdateClaimMaterialRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<UpdateClaimMaterialResponse>(DoRequest("1.0", "antcloud.insurance.claim.material.update", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 报案材料更新（场景端）
        /// Summary: 报案材料更新（场景端）</para>
        /// </description>
        public async Task<UpdateClaimMaterialResponse> UpdateClaimMaterialExAsync(UpdateClaimMaterialRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<UpdateClaimMaterialResponse>(await DoRequestAsync("1.0", "antcloud.insurance.claim.material.update", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理赔结果确认（场景端）
        /// Summary: 理赔结果确认（场景端）</para>
        /// </description>
        public ConfirmClaimSettleResponse ConfirmClaimSettle(ConfirmClaimSettleRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ConfirmClaimSettleEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理赔结果确认（场景端）
        /// Summary: 理赔结果确认（场景端）</para>
        /// </description>
        public async Task<ConfirmClaimSettleResponse> ConfirmClaimSettleAsync(ConfirmClaimSettleRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ConfirmClaimSettleExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理赔结果确认（场景端）
        /// Summary: 理赔结果确认（场景端）</para>
        /// </description>
        public ConfirmClaimSettleResponse ConfirmClaimSettleEx(ConfirmClaimSettleRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ConfirmClaimSettleResponse>(DoRequest("1.0", "antcloud.insurance.claim.settle.confirm", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理赔结果确认（场景端）
        /// Summary: 理赔结果确认（场景端）</para>
        /// </description>
        public async Task<ConfirmClaimSettleResponse> ConfirmClaimSettleExAsync(ConfirmClaimSettleRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ConfirmClaimSettleResponse>(await DoRequestAsync("1.0", "antcloud.insurance.claim.settle.confirm", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理赔结案通知（保司端）
        /// Summary: 理赔结案通知（保司端）</para>
        /// </description>
        public FinishClaimSettleResponse FinishClaimSettle(FinishClaimSettleRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return FinishClaimSettleEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理赔结案通知（保司端）
        /// Summary: 理赔结案通知（保司端）</para>
        /// </description>
        public async Task<FinishClaimSettleResponse> FinishClaimSettleAsync(FinishClaimSettleRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await FinishClaimSettleExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理赔结案通知（保司端）
        /// Summary: 理赔结案通知（保司端）</para>
        /// </description>
        public FinishClaimSettleResponse FinishClaimSettleEx(FinishClaimSettleRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<FinishClaimSettleResponse>(DoRequest("1.0", "antcloud.insurance.claim.settle.finish", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理赔结案通知（保司端）
        /// Summary: 理赔结案通知（保司端）</para>
        /// </description>
        public async Task<FinishClaimSettleResponse> FinishClaimSettleExAsync(FinishClaimSettleRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<FinishClaimSettleResponse>(await DoRequestAsync("1.0", "antcloud.insurance.claim.settle.finish", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险批改自核接口
        /// Summary: 保险批改自核接口</para>
        /// </description>
        public ApplyEndorsementStrategyResponse ApplyEndorsementStrategy(ApplyEndorsementStrategyRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ApplyEndorsementStrategyEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险批改自核接口
        /// Summary: 保险批改自核接口</para>
        /// </description>
        public async Task<ApplyEndorsementStrategyResponse> ApplyEndorsementStrategyAsync(ApplyEndorsementStrategyRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ApplyEndorsementStrategyExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险批改自核接口
        /// Summary: 保险批改自核接口</para>
        /// </description>
        public ApplyEndorsementStrategyResponse ApplyEndorsementStrategyEx(ApplyEndorsementStrategyRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyEndorsementStrategyResponse>(DoRequest("1.0", "antcloud.insurance.endorsement.strategy.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险批改自核接口
        /// Summary: 保险批改自核接口</para>
        /// </description>
        public async Task<ApplyEndorsementStrategyResponse> ApplyEndorsementStrategyExAsync(ApplyEndorsementStrategyRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyEndorsementStrategyResponse>(await DoRequestAsync("1.0", "antcloud.insurance.endorsement.strategy.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保单信息离线同步
        /// Summary: 保单信息离线同步</para>
        /// </description>
        public SyncPolicyResultResponse SyncPolicyResult(SyncPolicyResultRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return SyncPolicyResultEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保单信息离线同步
        /// Summary: 保单信息离线同步</para>
        /// </description>
        public async Task<SyncPolicyResultResponse> SyncPolicyResultAsync(SyncPolicyResultRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await SyncPolicyResultExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保单信息离线同步
        /// Summary: 保单信息离线同步</para>
        /// </description>
        public SyncPolicyResultResponse SyncPolicyResultEx(SyncPolicyResultRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<SyncPolicyResultResponse>(DoRequest("1.0", "antcloud.insurance.policy.result.sync", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保单信息离线同步
        /// Summary: 保单信息离线同步</para>
        /// </description>
        public async Task<SyncPolicyResultResponse> SyncPolicyResultExAsync(SyncPolicyResultRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<SyncPolicyResultResponse>(await DoRequestAsync("1.0", "antcloud.insurance.policy.result.sync", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 基于通知单号查询保险投保结果
        /// Summary: 保险投保结果查询</para>
        /// </description>
        public QueryInsureResultResponse QueryInsureResult(QueryInsureResultRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryInsureResultEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 基于通知单号查询保险投保结果
        /// Summary: 保险投保结果查询</para>
        /// </description>
        public async Task<QueryInsureResultResponse> QueryInsureResultAsync(QueryInsureResultRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryInsureResultExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 基于通知单号查询保险投保结果
        /// Summary: 保险投保结果查询</para>
        /// </description>
        public QueryInsureResultResponse QueryInsureResultEx(QueryInsureResultRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryInsureResultResponse>(DoRequest("1.0", "antcloud.insurance.insure.result.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 基于通知单号查询保险投保结果
        /// Summary: 保险投保结果查询</para>
        /// </description>
        public async Task<QueryInsureResultResponse> QueryInsureResultExAsync(QueryInsureResultRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryInsureResultResponse>(await DoRequestAsync("1.0", "antcloud.insurance.insure.result.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 投保测试接口
        /// Summary: 投保测试接口</para>
        /// </description>
        public ApplyInsureTestResponse ApplyInsureTest(ApplyInsureTestRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ApplyInsureTestEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 投保测试接口
        /// Summary: 投保测试接口</para>
        /// </description>
        public async Task<ApplyInsureTestResponse> ApplyInsureTestAsync(ApplyInsureTestRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ApplyInsureTestExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 投保测试接口
        /// Summary: 投保测试接口</para>
        /// </description>
        public ApplyInsureTestResponse ApplyInsureTestEx(ApplyInsureTestRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyInsureTestResponse>(DoRequest("1.0", "antcloud.insurance.insure.test.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 投保测试接口
        /// Summary: 投保测试接口</para>
        /// </description>
        public async Task<ApplyInsureTestResponse> ApplyInsureTestExAsync(ApplyInsureTestRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyInsureTestResponse>(await DoRequestAsync("1.0", "antcloud.insurance.insure.test.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 本接口用于调查报案数据的提交
        /// Summary: 调查报案提交接口</para>
        /// </description>
        public SubmitInvestigateCaseResponse SubmitInvestigateCase(SubmitInvestigateCaseRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return SubmitInvestigateCaseEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 本接口用于调查报案数据的提交
        /// Summary: 调查报案提交接口</para>
        /// </description>
        public async Task<SubmitInvestigateCaseResponse> SubmitInvestigateCaseAsync(SubmitInvestigateCaseRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await SubmitInvestigateCaseExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 本接口用于调查报案数据的提交
        /// Summary: 调查报案提交接口</para>
        /// </description>
        public SubmitInvestigateCaseResponse SubmitInvestigateCaseEx(SubmitInvestigateCaseRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<SubmitInvestigateCaseResponse>(DoRequest("1.0", "antcloud.insurance.investigate.case.submit", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 本接口用于调查报案数据的提交
        /// Summary: 调查报案提交接口</para>
        /// </description>
        public async Task<SubmitInvestigateCaseResponse> SubmitInvestigateCaseExAsync(SubmitInvestigateCaseRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<SubmitInvestigateCaseResponse>(await DoRequestAsync("1.0", "antcloud.insurance.investigate.case.submit", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 回销结果查询接口
        /// Summary: 回销结果查询接口</para>
        /// </description>
        public QueryReverseCommissionResponse QueryReverseCommission(QueryReverseCommissionRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryReverseCommissionEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 回销结果查询接口
        /// Summary: 回销结果查询接口</para>
        /// </description>
        public async Task<QueryReverseCommissionResponse> QueryReverseCommissionAsync(QueryReverseCommissionRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryReverseCommissionExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 回销结果查询接口
        /// Summary: 回销结果查询接口</para>
        /// </description>
        public QueryReverseCommissionResponse QueryReverseCommissionEx(QueryReverseCommissionRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryReverseCommissionResponse>(DoRequest("1.0", "antcloud.insurance.reverse.commission.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 回销结果查询接口
        /// Summary: 回销结果查询接口</para>
        /// </description>
        public async Task<QueryReverseCommissionResponse> QueryReverseCommissionExAsync(QueryReverseCommissionRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryReverseCommissionResponse>(await DoRequestAsync("1.0", "antcloud.insurance.reverse.commission.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 嵌入式保险服务卡片url链接获取
        /// Summary: 嵌入式保险服务卡片url链接获取</para>
        /// </description>
        public GetEmbedcardUrlResponse GetEmbedcardUrl(GetEmbedcardUrlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return GetEmbedcardUrlEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 嵌入式保险服务卡片url链接获取
        /// Summary: 嵌入式保险服务卡片url链接获取</para>
        /// </description>
        public async Task<GetEmbedcardUrlResponse> GetEmbedcardUrlAsync(GetEmbedcardUrlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await GetEmbedcardUrlExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 嵌入式保险服务卡片url链接获取
        /// Summary: 嵌入式保险服务卡片url链接获取</para>
        /// </description>
        public GetEmbedcardUrlResponse GetEmbedcardUrlEx(GetEmbedcardUrlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetEmbedcardUrlResponse>(DoRequest("1.0", "antcloud.insurance.embedcard.url.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 嵌入式保险服务卡片url链接获取
        /// Summary: 嵌入式保险服务卡片url链接获取</para>
        /// </description>
        public async Task<GetEmbedcardUrlResponse> GetEmbedcardUrlExAsync(GetEmbedcardUrlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetEmbedcardUrlResponse>(await DoRequestAsync("1.0", "antcloud.insurance.embedcard.url.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 嵌入式保险服务打款成功出单接口
        /// Summary: 嵌入式保险服务打款成功出单接口</para>
        /// </description>
        public IssueEmbedcardPaysucResponse IssueEmbedcardPaysuc(IssueEmbedcardPaysucRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return IssueEmbedcardPaysucEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 嵌入式保险服务打款成功出单接口
        /// Summary: 嵌入式保险服务打款成功出单接口</para>
        /// </description>
        public async Task<IssueEmbedcardPaysucResponse> IssueEmbedcardPaysucAsync(IssueEmbedcardPaysucRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await IssueEmbedcardPaysucExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 嵌入式保险服务打款成功出单接口
        /// Summary: 嵌入式保险服务打款成功出单接口</para>
        /// </description>
        public IssueEmbedcardPaysucResponse IssueEmbedcardPaysucEx(IssueEmbedcardPaysucRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<IssueEmbedcardPaysucResponse>(DoRequest("1.0", "antcloud.insurance.embedcard.paysuc.issue", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 嵌入式保险服务打款成功出单接口
        /// Summary: 嵌入式保险服务打款成功出单接口</para>
        /// </description>
        public async Task<IssueEmbedcardPaysucResponse> IssueEmbedcardPaysucExAsync(IssueEmbedcardPaysucRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<IssueEmbedcardPaysucResponse>(await DoRequestAsync("1.0", "antcloud.insurance.embedcard.paysuc.issue", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 嵌入式主机厂车险url链接获取
        /// Summary: 嵌入式主机厂车险url链接获取</para>
        /// </description>
        public GetEmbedoemautoinsuranceUrlResponse GetEmbedoemautoinsuranceUrl(GetEmbedoemautoinsuranceUrlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return GetEmbedoemautoinsuranceUrlEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 嵌入式主机厂车险url链接获取
        /// Summary: 嵌入式主机厂车险url链接获取</para>
        /// </description>
        public async Task<GetEmbedoemautoinsuranceUrlResponse> GetEmbedoemautoinsuranceUrlAsync(GetEmbedoemautoinsuranceUrlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await GetEmbedoemautoinsuranceUrlExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 嵌入式主机厂车险url链接获取
        /// Summary: 嵌入式主机厂车险url链接获取</para>
        /// </description>
        public GetEmbedoemautoinsuranceUrlResponse GetEmbedoemautoinsuranceUrlEx(GetEmbedoemautoinsuranceUrlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetEmbedoemautoinsuranceUrlResponse>(DoRequest("1.0", "antcloud.insurance.embedoemautoinsurance.url.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 嵌入式主机厂车险url链接获取
        /// Summary: 嵌入式主机厂车险url链接获取</para>
        /// </description>
        public async Task<GetEmbedoemautoinsuranceUrlResponse> GetEmbedoemautoinsuranceUrlExAsync(GetEmbedoemautoinsuranceUrlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetEmbedoemautoinsuranceUrlResponse>(await DoRequestAsync("1.0", "antcloud.insurance.embedoemautoinsurance.url.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方获取权益链接 
        /// Summary: 场景方获取权益链接</para>
        /// </description>
        public GetRightplatformUrlResponse GetRightplatformUrl(GetRightplatformUrlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return GetRightplatformUrlEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方获取权益链接 
        /// Summary: 场景方获取权益链接</para>
        /// </description>
        public async Task<GetRightplatformUrlResponse> GetRightplatformUrlAsync(GetRightplatformUrlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await GetRightplatformUrlExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方获取权益链接 
        /// Summary: 场景方获取权益链接</para>
        /// </description>
        public GetRightplatformUrlResponse GetRightplatformUrlEx(GetRightplatformUrlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetRightplatformUrlResponse>(DoRequest("1.0", "antcloud.insurance.rightplatform.url.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方获取权益链接 
        /// Summary: 场景方获取权益链接</para>
        /// </description>
        public async Task<GetRightplatformUrlResponse> GetRightplatformUrlExAsync(GetRightplatformUrlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetRightplatformUrlResponse>(await DoRequestAsync("1.0", "antcloud.insurance.rightplatform.url.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 更新申请额度状态&amp;投保人信息
        /// Summary: 更新申请额度状态&amp;投保人信息</para>
        /// </description>
        public UpdateRightplatformApplyinfoResponse UpdateRightplatformApplyinfo(UpdateRightplatformApplyinfoRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return UpdateRightplatformApplyinfoEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 更新申请额度状态&amp;投保人信息
        /// Summary: 更新申请额度状态&amp;投保人信息</para>
        /// </description>
        public async Task<UpdateRightplatformApplyinfoResponse> UpdateRightplatformApplyinfoAsync(UpdateRightplatformApplyinfoRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await UpdateRightplatformApplyinfoExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 更新申请额度状态&amp;投保人信息
        /// Summary: 更新申请额度状态&amp;投保人信息</para>
        /// </description>
        public UpdateRightplatformApplyinfoResponse UpdateRightplatformApplyinfoEx(UpdateRightplatformApplyinfoRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<UpdateRightplatformApplyinfoResponse>(DoRequest("1.0", "antcloud.insurance.rightplatform.applyinfo.update", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 更新申请额度状态&amp;投保人信息
        /// Summary: 更新申请额度状态&amp;投保人信息</para>
        /// </description>
        public async Task<UpdateRightplatformApplyinfoResponse> UpdateRightplatformApplyinfoExAsync(UpdateRightplatformApplyinfoRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<UpdateRightplatformApplyinfoResponse>(await DoRequestAsync("1.0", "antcloud.insurance.rightplatform.applyinfo.update", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方标的信息通知
        /// Summary: 场景方标的信息通知</para>
        /// </description>
        public NotifyInterestScenesubjectResponse NotifyInterestScenesubject(NotifyInterestScenesubjectRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return NotifyInterestScenesubjectEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方标的信息通知
        /// Summary: 场景方标的信息通知</para>
        /// </description>
        public async Task<NotifyInterestScenesubjectResponse> NotifyInterestScenesubjectAsync(NotifyInterestScenesubjectRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await NotifyInterestScenesubjectExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方标的信息通知
        /// Summary: 场景方标的信息通知</para>
        /// </description>
        public NotifyInterestScenesubjectResponse NotifyInterestScenesubjectEx(NotifyInterestScenesubjectRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyInterestScenesubjectResponse>(DoRequest("1.0", "antcloud.insurance.interest.scenesubject.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方标的信息通知
        /// Summary: 场景方标的信息通知</para>
        /// </description>
        public async Task<NotifyInterestScenesubjectResponse> NotifyInterestScenesubjectExAsync(NotifyInterestScenesubjectRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyInterestScenesubjectResponse>(await DoRequestAsync("1.0", "antcloud.insurance.interest.scenesubject.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 权益服务商标的信息查询
        /// Summary: 权益服务商标的信息查询</para>
        /// </description>
        public QueryInterestSuppliersubjectResponse QueryInterestSuppliersubject(QueryInterestSuppliersubjectRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryInterestSuppliersubjectEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 权益服务商标的信息查询
        /// Summary: 权益服务商标的信息查询</para>
        /// </description>
        public async Task<QueryInterestSuppliersubjectResponse> QueryInterestSuppliersubjectAsync(QueryInterestSuppliersubjectRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryInterestSuppliersubjectExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 权益服务商标的信息查询
        /// Summary: 权益服务商标的信息查询</para>
        /// </description>
        public QueryInterestSuppliersubjectResponse QueryInterestSuppliersubjectEx(QueryInterestSuppliersubjectRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryInterestSuppliersubjectResponse>(DoRequest("1.0", "antcloud.insurance.interest.suppliersubject.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 权益服务商标的信息查询
        /// Summary: 权益服务商标的信息查询</para>
        /// </description>
        public async Task<QueryInterestSuppliersubjectResponse> QueryInterestSuppliersubjectExAsync(QueryInterestSuppliersubjectRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryInterestSuppliersubjectResponse>(await DoRequestAsync("1.0", "antcloud.insurance.interest.suppliersubject.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 权益服务商投保后通知保单信息
        /// Summary: 权益服务商投保后通知保单信息</para>
        /// </description>
        public NotifyInterestSupplierpolicyResponse NotifyInterestSupplierpolicy(NotifyInterestSupplierpolicyRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return NotifyInterestSupplierpolicyEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 权益服务商投保后通知保单信息
        /// Summary: 权益服务商投保后通知保单信息</para>
        /// </description>
        public async Task<NotifyInterestSupplierpolicyResponse> NotifyInterestSupplierpolicyAsync(NotifyInterestSupplierpolicyRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await NotifyInterestSupplierpolicyExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 权益服务商投保后通知保单信息
        /// Summary: 权益服务商投保后通知保单信息</para>
        /// </description>
        public NotifyInterestSupplierpolicyResponse NotifyInterestSupplierpolicyEx(NotifyInterestSupplierpolicyRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyInterestSupplierpolicyResponse>(DoRequest("1.0", "antcloud.insurance.interest.supplierpolicy.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 权益服务商投保后通知保单信息
        /// Summary: 权益服务商投保后通知保单信息</para>
        /// </description>
        public async Task<NotifyInterestSupplierpolicyResponse> NotifyInterestSupplierpolicyExAsync(NotifyInterestSupplierpolicyRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyInterestSupplierpolicyResponse>(await DoRequestAsync("1.0", "antcloud.insurance.interest.supplierpolicy.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方获取权益链接
        /// Summary: 场景方获取权益链接</para>
        /// </description>
        public GetInterestUrlResponse GetInterestUrl(GetInterestUrlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return GetInterestUrlEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方获取权益链接
        /// Summary: 场景方获取权益链接</para>
        /// </description>
        public async Task<GetInterestUrlResponse> GetInterestUrlAsync(GetInterestUrlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await GetInterestUrlExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方获取权益链接
        /// Summary: 场景方获取权益链接</para>
        /// </description>
        public GetInterestUrlResponse GetInterestUrlEx(GetInterestUrlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetInterestUrlResponse>(DoRequest("1.0", "antcloud.insurance.interest.url.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方获取权益链接
        /// Summary: 场景方获取权益链接</para>
        /// </description>
        public async Task<GetInterestUrlResponse> GetInterestUrlExAsync(GetInterestUrlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetInterestUrlResponse>(await DoRequestAsync("1.0", "antcloud.insurance.interest.url.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方订单信息查询
        /// Summary: 场景方订单信息查询</para>
        /// </description>
        public QueryInterestSceneorderResponse QueryInterestSceneorder(QueryInterestSceneorderRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryInterestSceneorderEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方订单信息查询
        /// Summary: 场景方订单信息查询</para>
        /// </description>
        public async Task<QueryInterestSceneorderResponse> QueryInterestSceneorderAsync(QueryInterestSceneorderRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryInterestSceneorderExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方订单信息查询
        /// Summary: 场景方订单信息查询</para>
        /// </description>
        public QueryInterestSceneorderResponse QueryInterestSceneorderEx(QueryInterestSceneorderRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryInterestSceneorderResponse>(DoRequest("1.0", "antcloud.insurance.interest.sceneorder.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 场景方订单信息查询
        /// Summary: 场景方订单信息查询</para>
        /// </description>
        public async Task<QueryInterestSceneorderResponse> QueryInterestSceneorderExAsync(QueryInterestSceneorderRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryInterestSceneorderResponse>(await DoRequestAsync("1.0", "antcloud.insurance.interest.sceneorder.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 权益服务商订单状态通知
        /// Summary: 权益服务商订单状态通知</para>
        /// </description>
        public NotifyInterestSupplierorderResponse NotifyInterestSupplierorder(NotifyInterestSupplierorderRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return NotifyInterestSupplierorderEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 权益服务商订单状态通知
        /// Summary: 权益服务商订单状态通知</para>
        /// </description>
        public async Task<NotifyInterestSupplierorderResponse> NotifyInterestSupplierorderAsync(NotifyInterestSupplierorderRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await NotifyInterestSupplierorderExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 权益服务商订单状态通知
        /// Summary: 权益服务商订单状态通知</para>
        /// </description>
        public NotifyInterestSupplierorderResponse NotifyInterestSupplierorderEx(NotifyInterestSupplierorderRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyInterestSupplierorderResponse>(DoRequest("1.0", "antcloud.insurance.interest.supplierorder.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 权益服务商订单状态通知
        /// Summary: 权益服务商订单状态通知</para>
        /// </description>
        public async Task<NotifyInterestSupplierorderResponse> NotifyInterestSupplierorderExAsync(NotifyInterestSupplierorderRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyInterestSupplierorderResponse>(await DoRequestAsync("1.0", "antcloud.insurance.interest.supplierorder.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车险线索营销结果接收
        /// Summary: 车险线索营销结果接收</para>
        /// </description>
        public ReceiveLeadMarketResponse ReceiveLeadMarket(ReceiveLeadMarketRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ReceiveLeadMarketEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车险线索营销结果接收
        /// Summary: 车险线索营销结果接收</para>
        /// </description>
        public async Task<ReceiveLeadMarketResponse> ReceiveLeadMarketAsync(ReceiveLeadMarketRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ReceiveLeadMarketExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车险线索营销结果接收
        /// Summary: 车险线索营销结果接收</para>
        /// </description>
        public ReceiveLeadMarketResponse ReceiveLeadMarketEx(ReceiveLeadMarketRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ReceiveLeadMarketResponse>(DoRequest("1.0", "antcloud.insurance.lead.market.receive", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车险线索营销结果接收
        /// Summary: 车险线索营销结果接收</para>
        /// </description>
        public async Task<ReceiveLeadMarketResponse> ReceiveLeadMarketExAsync(ReceiveLeadMarketRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ReceiveLeadMarketResponse>(await DoRequestAsync("1.0", "antcloud.insurance.lead.market.receive", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销投保短链获取
        /// Summary: 营销投保短链获取</para>
        /// </description>
        public GetMarketingInsureurlResponse GetMarketingInsureurl(GetMarketingInsureurlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return GetMarketingInsureurlEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销投保短链获取
        /// Summary: 营销投保短链获取</para>
        /// </description>
        public async Task<GetMarketingInsureurlResponse> GetMarketingInsureurlAsync(GetMarketingInsureurlRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await GetMarketingInsureurlExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销投保短链获取
        /// Summary: 营销投保短链获取</para>
        /// </description>
        public GetMarketingInsureurlResponse GetMarketingInsureurlEx(GetMarketingInsureurlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetMarketingInsureurlResponse>(DoRequest("1.0", "antcloud.insurance.marketing.insureurl.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销投保短链获取
        /// Summary: 营销投保短链获取</para>
        /// </description>
        public async Task<GetMarketingInsureurlResponse> GetMarketingInsureurlExAsync(GetMarketingInsureurlRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetMarketingInsureurlResponse>(await DoRequestAsync("1.0", "antcloud.insurance.marketing.insureurl.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销保单出单信息事件回传
        /// Summary: 营销保单出单信息事件回传</para>
        /// </description>
        public CallbackMarketingEventResponse CallbackMarketingEvent(CallbackMarketingEventRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CallbackMarketingEventEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销保单出单信息事件回传
        /// Summary: 营销保单出单信息事件回传</para>
        /// </description>
        public async Task<CallbackMarketingEventResponse> CallbackMarketingEventAsync(CallbackMarketingEventRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CallbackMarketingEventExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销保单出单信息事件回传
        /// Summary: 营销保单出单信息事件回传</para>
        /// </description>
        public CallbackMarketingEventResponse CallbackMarketingEventEx(CallbackMarketingEventRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMarketingEventResponse>(DoRequest("1.0", "antcloud.insurance.marketing.event.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销保单出单信息事件回传
        /// Summary: 营销保单出单信息事件回传</para>
        /// </description>
        public async Task<CallbackMarketingEventResponse> CallbackMarketingEventExAsync(CallbackMarketingEventRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMarketingEventResponse>(await DoRequestAsync("1.0", "antcloud.insurance.marketing.event.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销退保信息回传
        /// Summary: 营销退保事件回传</para>
        /// </description>
        public CallbackMarketingPolicycancelResponse CallbackMarketingPolicycancel(CallbackMarketingPolicycancelRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CallbackMarketingPolicycancelEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销退保信息回传
        /// Summary: 营销退保事件回传</para>
        /// </description>
        public async Task<CallbackMarketingPolicycancelResponse> CallbackMarketingPolicycancelAsync(CallbackMarketingPolicycancelRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CallbackMarketingPolicycancelExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销退保信息回传
        /// Summary: 营销退保事件回传</para>
        /// </description>
        public CallbackMarketingPolicycancelResponse CallbackMarketingPolicycancelEx(CallbackMarketingPolicycancelRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMarketingPolicycancelResponse>(DoRequest("1.0", "antcloud.insurance.marketing.policycancel.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 营销退保信息回传
        /// Summary: 营销退保事件回传</para>
        /// </description>
        public async Task<CallbackMarketingPolicycancelResponse> CallbackMarketingPolicycancelExAsync(CallbackMarketingPolicycancelRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMarketingPolicycancelResponse>(await DoRequestAsync("1.0", "antcloud.insurance.marketing.policycancel.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车险线索查询
        /// Summary: 车险线索查询</para>
        /// </description>
        public QueryLeadMarketResponse QueryLeadMarket(QueryLeadMarketRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryLeadMarketEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车险线索查询
        /// Summary: 车险线索查询</para>
        /// </description>
        public async Task<QueryLeadMarketResponse> QueryLeadMarketAsync(QueryLeadMarketRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryLeadMarketExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车险线索查询
        /// Summary: 车险线索查询</para>
        /// </description>
        public QueryLeadMarketResponse QueryLeadMarketEx(QueryLeadMarketRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryLeadMarketResponse>(DoRequest("1.0", "antcloud.insurance.lead.market.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车险线索查询
        /// Summary: 车险线索查询</para>
        /// </description>
        public async Task<QueryLeadMarketResponse> QueryLeadMarketExAsync(QueryLeadMarketRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryLeadMarketResponse>(await DoRequestAsync("1.0", "antcloud.insurance.lead.market.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理想车险事件通知
        /// Summary: 理想车险事件通知</para>
        /// </description>
        public NotifyAutoinsuranceEventResponse NotifyAutoinsuranceEvent(NotifyAutoinsuranceEventRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return NotifyAutoinsuranceEventEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理想车险事件通知
        /// Summary: 理想车险事件通知</para>
        /// </description>
        public async Task<NotifyAutoinsuranceEventResponse> NotifyAutoinsuranceEventAsync(NotifyAutoinsuranceEventRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await NotifyAutoinsuranceEventExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理想车险事件通知
        /// Summary: 理想车险事件通知</para>
        /// </description>
        public NotifyAutoinsuranceEventResponse NotifyAutoinsuranceEventEx(NotifyAutoinsuranceEventRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyAutoinsuranceEventResponse>(DoRequest("1.0", "antcloud.insurance.autoinsurance.event.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 理想车险事件通知
        /// Summary: 理想车险事件通知</para>
        /// </description>
        public async Task<NotifyAutoinsuranceEventResponse> NotifyAutoinsuranceEventExAsync(NotifyAutoinsuranceEventRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<NotifyAutoinsuranceEventResponse>(await DoRequestAsync("1.0", "antcloud.insurance.autoinsurance.event.notify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分
        /// Summary: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分</para>
        /// </description>
        public UploadMktFileResponse UploadMktFile(UploadMktFileRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return UploadMktFileEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分
        /// Summary: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分</para>
        /// </description>
        public async Task<UploadMktFileResponse> UploadMktFileAsync(UploadMktFileRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await UploadMktFileExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分
        /// Summary: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分</para>
        /// </description>
        public UploadMktFileResponse UploadMktFileEx(UploadMktFileRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.insurance.mkt.file.upload",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    UploadMktFileResponse uploadMktFileResponse = new UploadMktFileResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return uploadMktFileResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<UploadMktFileResponse>(DoRequest("1.0", "antcloud.insurance.mkt.file.upload", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分
        /// Summary: 保险营销文件上传，营销链路中涉及到文件上传，均可使用本接口，根据上传的数据类型做区分</para>
        /// </description>
        public async Task<UploadMktFileResponse> UploadMktFileExAsync(UploadMktFileRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.insurance.mkt.file.upload",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    UploadMktFileResponse uploadMktFileResponse = new UploadMktFileResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return uploadMktFileResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<UploadMktFileResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mkt.file.upload", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销效果回传
        /// Summary: 保险营销效果回传</para>
        /// </description>
        public CallbackMktEffectResponse CallbackMktEffect(CallbackMktEffectRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CallbackMktEffectEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销效果回传
        /// Summary: 保险营销效果回传</para>
        /// </description>
        public async Task<CallbackMktEffectResponse> CallbackMktEffectAsync(CallbackMktEffectRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CallbackMktEffectExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销效果回传
        /// Summary: 保险营销效果回传</para>
        /// </description>
        public CallbackMktEffectResponse CallbackMktEffectEx(CallbackMktEffectRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMktEffectResponse>(DoRequest("1.0", "antcloud.insurance.mkt.effect.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 保险营销效果回传
        /// Summary: 保险营销效果回传</para>
        /// </description>
        public async Task<CallbackMktEffectResponse> CallbackMktEffectExAsync(CallbackMktEffectRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CallbackMktEffectResponse>(await DoRequestAsync("1.0", "antcloud.insurance.mkt.effect.callback", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 商机数量推送接口
        /// Summary: 商机数量接收</para>
        /// </description>
        public ReceiveBusinessOpportunitiesResponse ReceiveBusinessOpportunities(ReceiveBusinessOpportunitiesRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ReceiveBusinessOpportunitiesEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 商机数量推送接口
        /// Summary: 商机数量接收</para>
        /// </description>
        public async Task<ReceiveBusinessOpportunitiesResponse> ReceiveBusinessOpportunitiesAsync(ReceiveBusinessOpportunitiesRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ReceiveBusinessOpportunitiesExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 商机数量推送接口
        /// Summary: 商机数量接收</para>
        /// </description>
        public ReceiveBusinessOpportunitiesResponse ReceiveBusinessOpportunitiesEx(ReceiveBusinessOpportunitiesRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ReceiveBusinessOpportunitiesResponse>(DoRequest("1.0", "antcloud.insurance.business.opportunities.receive", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 商机数量推送接口
        /// Summary: 商机数量接收</para>
        /// </description>
        public async Task<ReceiveBusinessOpportunitiesResponse> ReceiveBusinessOpportunitiesExAsync(ReceiveBusinessOpportunitiesRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ReceiveBusinessOpportunitiesResponse>(await DoRequestAsync("1.0", "antcloud.insurance.business.opportunities.receive", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 创建HTTP PUT提交的文件上传
        /// Summary: 文件上传创建</para>
        /// </description>
        public CreateAntcloudGatewayxFileUploadResponse CreateAntcloudGatewayxFileUpload(CreateAntcloudGatewayxFileUploadRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CreateAntcloudGatewayxFileUploadEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 创建HTTP PUT提交的文件上传
        /// Summary: 文件上传创建</para>
        /// </description>
        public async Task<CreateAntcloudGatewayxFileUploadResponse> CreateAntcloudGatewayxFileUploadAsync(CreateAntcloudGatewayxFileUploadRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CreateAntcloudGatewayxFileUploadExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 创建HTTP PUT提交的文件上传
        /// Summary: 文件上传创建</para>
        /// </description>
        public CreateAntcloudGatewayxFileUploadResponse CreateAntcloudGatewayxFileUploadEx(CreateAntcloudGatewayxFileUploadRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateAntcloudGatewayxFileUploadResponse>(DoRequest("1.0", "antcloud.gatewayx.file.upload.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 创建HTTP PUT提交的文件上传
        /// Summary: 文件上传创建</para>
        /// </description>
        public async Task<CreateAntcloudGatewayxFileUploadResponse> CreateAntcloudGatewayxFileUploadExAsync(CreateAntcloudGatewayxFileUploadRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateAntcloudGatewayxFileUploadResponse>(await DoRequestAsync("1.0", "antcloud.gatewayx.file.upload.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

    }
}
