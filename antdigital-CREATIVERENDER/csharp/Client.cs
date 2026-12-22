// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections;
using System.Collections.Generic;
using System.IO;
using System.Threading.Tasks;

using Tea;
using Tea.Utils;

using AntChain.SDK.CREATIVERENDER.Models;

namespace AntChain.SDK.CREATIVERENDER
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
                        {"sdk_version", "2.2.16"},
                        {"_prod_code", "CREATIVERENDER"},
                        {"_prod_channel", "default"},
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
                        {"sdk_version", "2.2.16"},
                        {"_prod_code", "CREATIVERENDER"},
                        {"_prod_channel", "default"},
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
        /// <para>Description: 创意素材中心chat生图接口
        /// Summary: 创意素材中心chat生图接口</para>
        /// </description>
        public ExecAntcloudMarketingagentChatCreativeResponse ExecAntcloudMarketingagentChatCreative(ExecAntcloudMarketingagentChatCreativeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentChatCreativeEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 创意素材中心chat生图接口
        /// Summary: 创意素材中心chat生图接口</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentChatCreativeResponse> ExecAntcloudMarketingagentChatCreativeAsync(ExecAntcloudMarketingagentChatCreativeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentChatCreativeExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 创意素材中心chat生图接口
        /// Summary: 创意素材中心chat生图接口</para>
        /// </description>
        public ExecAntcloudMarketingagentChatCreativeResponse ExecAntcloudMarketingagentChatCreativeEx(ExecAntcloudMarketingagentChatCreativeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentChatCreativeResponse>(DoRequest("1.0", "antcloud.marketingagent.chat.creative.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 创意素材中心chat生图接口
        /// Summary: 创意素材中心chat生图接口</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentChatCreativeResponse> ExecAntcloudMarketingagentChatCreativeExAsync(ExecAntcloudMarketingagentChatCreativeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentChatCreativeResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.chat.creative.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 创意素材chat接口
        /// Summary: 创意素材chat接口</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeChatResponse ExecAntcloudMarketingagentCreativeChat(ExecAntcloudMarketingagentCreativeChatRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentCreativeChatEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 创意素材chat接口
        /// Summary: 创意素材chat接口</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeChatResponse> ExecAntcloudMarketingagentCreativeChatAsync(ExecAntcloudMarketingagentCreativeChatRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentCreativeChatExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 创意素材chat接口
        /// Summary: 创意素材chat接口</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeChatResponse ExecAntcloudMarketingagentCreativeChatEx(ExecAntcloudMarketingagentCreativeChatRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeChatResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.chat.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 创意素材chat接口
        /// Summary: 创意素材chat接口</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeChatResponse> ExecAntcloudMarketingagentCreativeChatExAsync(ExecAntcloudMarketingagentCreativeChatRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeChatResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.chat.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: chat结果查询接口
        /// Summary: chat结果查询接口</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeResultResponse QueryAntcloudMarketingagentCreativeResult(QueryAntcloudMarketingagentCreativeResultRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentCreativeResultEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: chat结果查询接口
        /// Summary: chat结果查询接口</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeResultResponse> QueryAntcloudMarketingagentCreativeResultAsync(QueryAntcloudMarketingagentCreativeResultRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentCreativeResultExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: chat结果查询接口
        /// Summary: chat结果查询接口</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeResultResponse QueryAntcloudMarketingagentCreativeResultEx(QueryAntcloudMarketingagentCreativeResultRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeResultResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.result.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: chat结果查询接口
        /// Summary: chat结果查询接口</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeResultResponse> QueryAntcloudMarketingagentCreativeResultExAsync(QueryAntcloudMarketingagentCreativeResultRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeResultResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.result.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: credit查询
        /// Summary: credit查询</para>
        /// </description>
        public QueryAntcloudMarketingagentTaskCreditResponse QueryAntcloudMarketingagentTaskCredit(QueryAntcloudMarketingagentTaskCreditRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentTaskCreditEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: credit查询
        /// Summary: credit查询</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentTaskCreditResponse> QueryAntcloudMarketingagentTaskCreditAsync(QueryAntcloudMarketingagentTaskCreditRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentTaskCreditExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: credit查询
        /// Summary: credit查询</para>
        /// </description>
        public QueryAntcloudMarketingagentTaskCreditResponse QueryAntcloudMarketingagentTaskCreditEx(QueryAntcloudMarketingagentTaskCreditRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentTaskCreditResponse>(DoRequest("1.0", "antcloud.marketingagent.task.credit.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: credit查询
        /// Summary: credit查询</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentTaskCreditResponse> QueryAntcloudMarketingagentTaskCreditExAsync(QueryAntcloudMarketingagentTaskCreditRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentTaskCreditResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.task.credit.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 素材查询接口
        /// Summary: 素材查询接口</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeMaterialResponse QueryAntcloudMarketingagentCreativeMaterial(QueryAntcloudMarketingagentCreativeMaterialRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentCreativeMaterialEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 素材查询接口
        /// Summary: 素材查询接口</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeMaterialResponse> QueryAntcloudMarketingagentCreativeMaterialAsync(QueryAntcloudMarketingagentCreativeMaterialRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentCreativeMaterialExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 素材查询接口
        /// Summary: 素材查询接口</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeMaterialResponse QueryAntcloudMarketingagentCreativeMaterialEx(QueryAntcloudMarketingagentCreativeMaterialRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeMaterialResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.material.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 素材查询接口
        /// Summary: 素材查询接口</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeMaterialResponse> QueryAntcloudMarketingagentCreativeMaterialExAsync(QueryAntcloudMarketingagentCreativeMaterialRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeMaterialResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.material.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: AI视频生成接口
        /// Summary: AI视频生成接口</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeVideoResponse ExecAntcloudMarketingagentCreativeVideo(ExecAntcloudMarketingagentCreativeVideoRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentCreativeVideoEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: AI视频生成接口
        /// Summary: AI视频生成接口</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeVideoResponse> ExecAntcloudMarketingagentCreativeVideoAsync(ExecAntcloudMarketingagentCreativeVideoRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentCreativeVideoExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: AI视频生成接口
        /// Summary: AI视频生成接口</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeVideoResponse ExecAntcloudMarketingagentCreativeVideoEx(ExecAntcloudMarketingagentCreativeVideoRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeVideoResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.video.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: AI视频生成接口
        /// Summary: AI视频生成接口</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeVideoResponse> ExecAntcloudMarketingagentCreativeVideoExAsync(ExecAntcloudMarketingagentCreativeVideoRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeVideoResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.video.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频任务查询接口
        /// Summary: 视频任务查询接口</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeVideoResponse QueryAntcloudMarketingagentCreativeVideo(QueryAntcloudMarketingagentCreativeVideoRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentCreativeVideoEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频任务查询接口
        /// Summary: 视频任务查询接口</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeVideoResponse> QueryAntcloudMarketingagentCreativeVideoAsync(QueryAntcloudMarketingagentCreativeVideoRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentCreativeVideoExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频任务查询接口
        /// Summary: 视频任务查询接口</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeVideoResponse QueryAntcloudMarketingagentCreativeVideoEx(QueryAntcloudMarketingagentCreativeVideoRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeVideoResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.video.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频任务查询接口
        /// Summary: 视频任务查询接口</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeVideoResponse> QueryAntcloudMarketingagentCreativeVideoExAsync(QueryAntcloudMarketingagentCreativeVideoRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeVideoResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.video.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
        /// Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeImageeditResponse ExecAntcloudMarketingagentCreativeImageedit(ExecAntcloudMarketingagentCreativeImageeditRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentCreativeImageeditEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
        /// Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeImageeditResponse> ExecAntcloudMarketingagentCreativeImageeditAsync(ExecAntcloudMarketingagentCreativeImageeditRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentCreativeImageeditExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
        /// Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeImageeditResponse ExecAntcloudMarketingagentCreativeImageeditEx(ExecAntcloudMarketingagentCreativeImageeditRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeImageeditResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.imageedit.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
        /// Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeImageeditResponse> ExecAntcloudMarketingagentCreativeImageeditExAsync(ExecAntcloudMarketingagentCreativeImageeditRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeImageeditResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.imageedit.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
        /// Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeImageeditResponse QueryAntcloudMarketingagentCreativeImageedit(QueryAntcloudMarketingagentCreativeImageeditRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentCreativeImageeditEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
        /// Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeImageeditResponse> QueryAntcloudMarketingagentCreativeImageeditAsync(QueryAntcloudMarketingagentCreativeImageeditRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentCreativeImageeditExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
        /// Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeImageeditResponse QueryAntcloudMarketingagentCreativeImageeditEx(QueryAntcloudMarketingagentCreativeImageeditRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeImageeditResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.imageedit.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
        /// Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeImageeditResponse> QueryAntcloudMarketingagentCreativeImageeditExAsync(QueryAntcloudMarketingagentCreativeImageeditRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeImageeditResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.imageedit.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
        /// Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。</para>
        /// </description>
        public ExecAntcloudMarketingagentFileUploadResponse ExecAntcloudMarketingagentFileUpload(ExecAntcloudMarketingagentFileUploadRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentFileUploadEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
        /// Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentFileUploadResponse> ExecAntcloudMarketingagentFileUploadAsync(ExecAntcloudMarketingagentFileUploadRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentFileUploadExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
        /// Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。</para>
        /// </description>
        public ExecAntcloudMarketingagentFileUploadResponse ExecAntcloudMarketingagentFileUploadEx(ExecAntcloudMarketingagentFileUploadRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.file.upload.exec",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ExecAntcloudMarketingagentFileUploadResponse execAntcloudMarketingagentFileUploadResponse = new ExecAntcloudMarketingagentFileUploadResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return execAntcloudMarketingagentFileUploadResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentFileUploadResponse>(DoRequest("1.0", "antcloud.marketingagent.file.upload.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
        /// Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentFileUploadResponse> ExecAntcloudMarketingagentFileUploadExAsync(ExecAntcloudMarketingagentFileUploadRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.file.upload.exec",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ExecAntcloudMarketingagentFileUploadResponse execAntcloudMarketingagentFileUploadResponse = new ExecAntcloudMarketingagentFileUploadResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return execAntcloudMarketingagentFileUploadResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentFileUploadResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.file.upload.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
        /// Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeScriptResponse ExecAntcloudMarketingagentCreativeScript(ExecAntcloudMarketingagentCreativeScriptRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentCreativeScriptEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
        /// Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeScriptResponse> ExecAntcloudMarketingagentCreativeScriptAsync(ExecAntcloudMarketingagentCreativeScriptRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentCreativeScriptExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
        /// Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeScriptResponse ExecAntcloudMarketingagentCreativeScriptEx(ExecAntcloudMarketingagentCreativeScriptRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeScriptResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.script.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
        /// Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeScriptResponse> ExecAntcloudMarketingagentCreativeScriptExAsync(ExecAntcloudMarketingagentCreativeScriptRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeScriptResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.script.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
        /// Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeScriptResponse QueryAntcloudMarketingagentCreativeScript(QueryAntcloudMarketingagentCreativeScriptRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentCreativeScriptEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
        /// Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeScriptResponse> QueryAntcloudMarketingagentCreativeScriptAsync(QueryAntcloudMarketingagentCreativeScriptRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentCreativeScriptExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
        /// Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeScriptResponse QueryAntcloudMarketingagentCreativeScriptEx(QueryAntcloudMarketingagentCreativeScriptRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeScriptResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.script.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
        /// Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeScriptResponse> QueryAntcloudMarketingagentCreativeScriptExAsync(QueryAntcloudMarketingagentCreativeScriptRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeScriptResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.script.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
        /// Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeScriptexpandResponse ExecAntcloudMarketingagentCreativeScriptexpand(ExecAntcloudMarketingagentCreativeScriptexpandRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentCreativeScriptexpandEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
        /// Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeScriptexpandResponse> ExecAntcloudMarketingagentCreativeScriptexpandAsync(ExecAntcloudMarketingagentCreativeScriptexpandRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentCreativeScriptexpandExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
        /// Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeScriptexpandResponse ExecAntcloudMarketingagentCreativeScriptexpandEx(ExecAntcloudMarketingagentCreativeScriptexpandRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeScriptexpandResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.scriptexpand.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
        /// Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeScriptexpandResponse> ExecAntcloudMarketingagentCreativeScriptexpandExAsync(ExecAntcloudMarketingagentCreativeScriptexpandRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeScriptexpandResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.scriptexpand.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
        /// Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeScriptexpandResponse QueryAntcloudMarketingagentCreativeScriptexpand(QueryAntcloudMarketingagentCreativeScriptexpandRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentCreativeScriptexpandEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
        /// Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeScriptexpandResponse> QueryAntcloudMarketingagentCreativeScriptexpandAsync(QueryAntcloudMarketingagentCreativeScriptexpandRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentCreativeScriptexpandExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
        /// Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeScriptexpandResponse QueryAntcloudMarketingagentCreativeScriptexpandEx(QueryAntcloudMarketingagentCreativeScriptexpandRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeScriptexpandResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.scriptexpand.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
        /// Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeScriptexpandResponse> QueryAntcloudMarketingagentCreativeScriptexpandExAsync(QueryAntcloudMarketingagentCreativeScriptexpandRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeScriptexpandResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.scriptexpand.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
        /// Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeTemplateResponse QueryAntcloudMarketingagentCreativeTemplate(QueryAntcloudMarketingagentCreativeTemplateRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentCreativeTemplateEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
        /// Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeTemplateResponse> QueryAntcloudMarketingagentCreativeTemplateAsync(QueryAntcloudMarketingagentCreativeTemplateRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentCreativeTemplateExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
        /// Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeTemplateResponse QueryAntcloudMarketingagentCreativeTemplateEx(QueryAntcloudMarketingagentCreativeTemplateRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeTemplateResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.template.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
        /// Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeTemplateResponse> QueryAntcloudMarketingagentCreativeTemplateExAsync(QueryAntcloudMarketingagentCreativeTemplateRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeTemplateResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.template.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 传入视频和修改图片以及要求返回拆解任务id
        /// Summary: 传入视频和修改图片以及要求返回拆解任务id</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeStoryboardResponse ExecAntcloudMarketingagentCreativeStoryboard(ExecAntcloudMarketingagentCreativeStoryboardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentCreativeStoryboardEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 传入视频和修改图片以及要求返回拆解任务id
        /// Summary: 传入视频和修改图片以及要求返回拆解任务id</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeStoryboardResponse> ExecAntcloudMarketingagentCreativeStoryboardAsync(ExecAntcloudMarketingagentCreativeStoryboardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentCreativeStoryboardExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 传入视频和修改图片以及要求返回拆解任务id
        /// Summary: 传入视频和修改图片以及要求返回拆解任务id</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeStoryboardResponse ExecAntcloudMarketingagentCreativeStoryboardEx(ExecAntcloudMarketingagentCreativeStoryboardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.storyboard.exec",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ExecAntcloudMarketingagentCreativeStoryboardResponse execAntcloudMarketingagentCreativeStoryboardResponse = new ExecAntcloudMarketingagentCreativeStoryboardResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return execAntcloudMarketingagentCreativeStoryboardResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeStoryboardResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.storyboard.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 传入视频和修改图片以及要求返回拆解任务id
        /// Summary: 传入视频和修改图片以及要求返回拆解任务id</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeStoryboardResponse> ExecAntcloudMarketingagentCreativeStoryboardExAsync(ExecAntcloudMarketingagentCreativeStoryboardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.storyboard.exec",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ExecAntcloudMarketingagentCreativeStoryboardResponse execAntcloudMarketingagentCreativeStoryboardResponse = new ExecAntcloudMarketingagentCreativeStoryboardResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return execAntcloudMarketingagentCreativeStoryboardResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeStoryboardResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.storyboard.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询拆解任务结果
        /// Summary: 查询拆解任务结果</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeStoryboardResponse QueryAntcloudMarketingagentCreativeStoryboard(QueryAntcloudMarketingagentCreativeStoryboardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentCreativeStoryboardEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询拆解任务结果
        /// Summary: 查询拆解任务结果</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeStoryboardResponse> QueryAntcloudMarketingagentCreativeStoryboardAsync(QueryAntcloudMarketingagentCreativeStoryboardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentCreativeStoryboardExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询拆解任务结果
        /// Summary: 查询拆解任务结果</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeStoryboardResponse QueryAntcloudMarketingagentCreativeStoryboardEx(QueryAntcloudMarketingagentCreativeStoryboardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.storyboard.query",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    QueryAntcloudMarketingagentCreativeStoryboardResponse queryAntcloudMarketingagentCreativeStoryboardResponse = new QueryAntcloudMarketingagentCreativeStoryboardResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return queryAntcloudMarketingagentCreativeStoryboardResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeStoryboardResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.storyboard.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询拆解任务结果
        /// Summary: 查询拆解任务结果</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeStoryboardResponse> QueryAntcloudMarketingagentCreativeStoryboardExAsync(QueryAntcloudMarketingagentCreativeStoryboardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.storyboard.query",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    QueryAntcloudMarketingagentCreativeStoryboardResponse queryAntcloudMarketingagentCreativeStoryboardResponse = new QueryAntcloudMarketingagentCreativeStoryboardResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return queryAntcloudMarketingagentCreativeStoryboardResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeStoryboardResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.storyboard.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据拆解结果和新分镜生成视频
        /// Summary: 根据拆解结果和新分镜生成视频</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeRemakeResponse ExecAntcloudMarketingagentCreativeRemake(ExecAntcloudMarketingagentCreativeRemakeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentCreativeRemakeEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据拆解结果和新分镜生成视频
        /// Summary: 根据拆解结果和新分镜生成视频</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeRemakeResponse> ExecAntcloudMarketingagentCreativeRemakeAsync(ExecAntcloudMarketingagentCreativeRemakeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentCreativeRemakeExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据拆解结果和新分镜生成视频
        /// Summary: 根据拆解结果和新分镜生成视频</para>
        /// </description>
        public ExecAntcloudMarketingagentCreativeRemakeResponse ExecAntcloudMarketingagentCreativeRemakeEx(ExecAntcloudMarketingagentCreativeRemakeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.remake.exec",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ExecAntcloudMarketingagentCreativeRemakeResponse execAntcloudMarketingagentCreativeRemakeResponse = new ExecAntcloudMarketingagentCreativeRemakeResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return execAntcloudMarketingagentCreativeRemakeResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeRemakeResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.remake.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据拆解结果和新分镜生成视频
        /// Summary: 根据拆解结果和新分镜生成视频</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentCreativeRemakeResponse> ExecAntcloudMarketingagentCreativeRemakeExAsync(ExecAntcloudMarketingagentCreativeRemakeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.remake.exec",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ExecAntcloudMarketingagentCreativeRemakeResponse execAntcloudMarketingagentCreativeRemakeResponse = new ExecAntcloudMarketingagentCreativeRemakeResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return execAntcloudMarketingagentCreativeRemakeResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentCreativeRemakeResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.remake.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询复刻视频生成结果
        /// Summary: 查询复刻视频生成结果</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeRemakeResponse QueryAntcloudMarketingagentCreativeRemake(QueryAntcloudMarketingagentCreativeRemakeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentCreativeRemakeEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询复刻视频生成结果
        /// Summary: 查询复刻视频生成结果</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeRemakeResponse> QueryAntcloudMarketingagentCreativeRemakeAsync(QueryAntcloudMarketingagentCreativeRemakeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentCreativeRemakeExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询复刻视频生成结果
        /// Summary: 查询复刻视频生成结果</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeRemakeResponse QueryAntcloudMarketingagentCreativeRemakeEx(QueryAntcloudMarketingagentCreativeRemakeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.remake.query",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    QueryAntcloudMarketingagentCreativeRemakeResponse queryAntcloudMarketingagentCreativeRemakeResponse = new QueryAntcloudMarketingagentCreativeRemakeResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return queryAntcloudMarketingagentCreativeRemakeResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeRemakeResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.remake.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询复刻视频生成结果
        /// Summary: 查询复刻视频生成结果</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeRemakeResponse> QueryAntcloudMarketingagentCreativeRemakeExAsync(QueryAntcloudMarketingagentCreativeRemakeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.remake.query",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    QueryAntcloudMarketingagentCreativeRemakeResponse queryAntcloudMarketingagentCreativeRemakeResponse = new QueryAntcloudMarketingagentCreativeRemakeResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return queryAntcloudMarketingagentCreativeRemakeResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeRemakeResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.remake.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 素材上传接口
        /// Summary: 素材上传接口</para>
        /// </description>
        public PushAntcloudMarketingagentCreativeMaterialResponse PushAntcloudMarketingagentCreativeMaterial(PushAntcloudMarketingagentCreativeMaterialRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return PushAntcloudMarketingagentCreativeMaterialEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 素材上传接口
        /// Summary: 素材上传接口</para>
        /// </description>
        public async Task<PushAntcloudMarketingagentCreativeMaterialResponse> PushAntcloudMarketingagentCreativeMaterialAsync(PushAntcloudMarketingagentCreativeMaterialRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await PushAntcloudMarketingagentCreativeMaterialExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 素材上传接口
        /// Summary: 素材上传接口</para>
        /// </description>
        public PushAntcloudMarketingagentCreativeMaterialResponse PushAntcloudMarketingagentCreativeMaterialEx(PushAntcloudMarketingagentCreativeMaterialRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.material.push",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    PushAntcloudMarketingagentCreativeMaterialResponse pushAntcloudMarketingagentCreativeMaterialResponse = new PushAntcloudMarketingagentCreativeMaterialResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return pushAntcloudMarketingagentCreativeMaterialResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<PushAntcloudMarketingagentCreativeMaterialResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.material.push", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 素材上传接口
        /// Summary: 素材上传接口</para>
        /// </description>
        public async Task<PushAntcloudMarketingagentCreativeMaterialResponse> PushAntcloudMarketingagentCreativeMaterialExAsync(PushAntcloudMarketingagentCreativeMaterialRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.material.push",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    PushAntcloudMarketingagentCreativeMaterialResponse pushAntcloudMarketingagentCreativeMaterialResponse = new PushAntcloudMarketingagentCreativeMaterialResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return pushAntcloudMarketingagentCreativeMaterialResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<PushAntcloudMarketingagentCreativeMaterialResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.material.push", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频解析
        /// Summary: 视频解析</para>
        /// </description>
        public ExecAntcloudMarketingagentTemplateAnalysisResponse ExecAntcloudMarketingagentTemplateAnalysis(ExecAntcloudMarketingagentTemplateAnalysisRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentTemplateAnalysisEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频解析
        /// Summary: 视频解析</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentTemplateAnalysisResponse> ExecAntcloudMarketingagentTemplateAnalysisAsync(ExecAntcloudMarketingagentTemplateAnalysisRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentTemplateAnalysisExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频解析
        /// Summary: 视频解析</para>
        /// </description>
        public ExecAntcloudMarketingagentTemplateAnalysisResponse ExecAntcloudMarketingagentTemplateAnalysisEx(ExecAntcloudMarketingagentTemplateAnalysisRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.template.analysis.exec",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ExecAntcloudMarketingagentTemplateAnalysisResponse execAntcloudMarketingagentTemplateAnalysisResponse = new ExecAntcloudMarketingagentTemplateAnalysisResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return execAntcloudMarketingagentTemplateAnalysisResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentTemplateAnalysisResponse>(DoRequest("1.0", "antcloud.marketingagent.template.analysis.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频解析
        /// Summary: 视频解析</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentTemplateAnalysisResponse> ExecAntcloudMarketingagentTemplateAnalysisExAsync(ExecAntcloudMarketingagentTemplateAnalysisRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.template.analysis.exec",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ExecAntcloudMarketingagentTemplateAnalysisResponse execAntcloudMarketingagentTemplateAnalysisResponse = new ExecAntcloudMarketingagentTemplateAnalysisResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return execAntcloudMarketingagentTemplateAnalysisResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentTemplateAnalysisResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.template.analysis.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频拆解查询
        /// Summary: 视频拆解查询</para>
        /// </description>
        public QueryAntcloudMarketingagentTemplateAnalysisResponse QueryAntcloudMarketingagentTemplateAnalysis(QueryAntcloudMarketingagentTemplateAnalysisRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentTemplateAnalysisEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频拆解查询
        /// Summary: 视频拆解查询</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentTemplateAnalysisResponse> QueryAntcloudMarketingagentTemplateAnalysisAsync(QueryAntcloudMarketingagentTemplateAnalysisRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentTemplateAnalysisExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频拆解查询
        /// Summary: 视频拆解查询</para>
        /// </description>
        public QueryAntcloudMarketingagentTemplateAnalysisResponse QueryAntcloudMarketingagentTemplateAnalysisEx(QueryAntcloudMarketingagentTemplateAnalysisRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.template.analysis.query",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    QueryAntcloudMarketingagentTemplateAnalysisResponse queryAntcloudMarketingagentTemplateAnalysisResponse = new QueryAntcloudMarketingagentTemplateAnalysisResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return queryAntcloudMarketingagentTemplateAnalysisResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentTemplateAnalysisResponse>(DoRequest("1.0", "antcloud.marketingagent.template.analysis.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频拆解查询
        /// Summary: 视频拆解查询</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentTemplateAnalysisResponse> QueryAntcloudMarketingagentTemplateAnalysisExAsync(QueryAntcloudMarketingagentTemplateAnalysisRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.template.analysis.query",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    QueryAntcloudMarketingagentTemplateAnalysisResponse queryAntcloudMarketingagentTemplateAnalysisResponse = new QueryAntcloudMarketingagentTemplateAnalysisResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return queryAntcloudMarketingagentTemplateAnalysisResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentTemplateAnalysisResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.template.analysis.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 传入视频和修改图片以及要求返回拆解任务id
        /// Summary: 传入视频和修改图片以及要求返回拆解任务id</para>
        /// </description>
        public ExecAntcloudMarketingagentVideoStoryboardResponse ExecAntcloudMarketingagentVideoStoryboard(ExecAntcloudMarketingagentVideoStoryboardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentVideoStoryboardEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 传入视频和修改图片以及要求返回拆解任务id
        /// Summary: 传入视频和修改图片以及要求返回拆解任务id</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentVideoStoryboardResponse> ExecAntcloudMarketingagentVideoStoryboardAsync(ExecAntcloudMarketingagentVideoStoryboardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentVideoStoryboardExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 传入视频和修改图片以及要求返回拆解任务id
        /// Summary: 传入视频和修改图片以及要求返回拆解任务id</para>
        /// </description>
        public ExecAntcloudMarketingagentVideoStoryboardResponse ExecAntcloudMarketingagentVideoStoryboardEx(ExecAntcloudMarketingagentVideoStoryboardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentVideoStoryboardResponse>(DoRequest("1.0", "antcloud.marketingagent.video.storyboard.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 传入视频和修改图片以及要求返回拆解任务id
        /// Summary: 传入视频和修改图片以及要求返回拆解任务id</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentVideoStoryboardResponse> ExecAntcloudMarketingagentVideoStoryboardExAsync(ExecAntcloudMarketingagentVideoStoryboardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentVideoStoryboardResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.video.storyboard.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询拆解任务结果
        /// Summary: 查询拆解任务结果</para>
        /// </description>
        public QueryAntcloudMarketingagentVideoStoryboardResponse QueryAntcloudMarketingagentVideoStoryboard(QueryAntcloudMarketingagentVideoStoryboardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentVideoStoryboardEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询拆解任务结果
        /// Summary: 查询拆解任务结果</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentVideoStoryboardResponse> QueryAntcloudMarketingagentVideoStoryboardAsync(QueryAntcloudMarketingagentVideoStoryboardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentVideoStoryboardExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询拆解任务结果
        /// Summary: 查询拆解任务结果</para>
        /// </description>
        public QueryAntcloudMarketingagentVideoStoryboardResponse QueryAntcloudMarketingagentVideoStoryboardEx(QueryAntcloudMarketingagentVideoStoryboardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentVideoStoryboardResponse>(DoRequest("1.0", "antcloud.marketingagent.video.storyboard.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询拆解任务结果
        /// Summary: 查询拆解任务结果</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentVideoStoryboardResponse> QueryAntcloudMarketingagentVideoStoryboardExAsync(QueryAntcloudMarketingagentVideoStoryboardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentVideoStoryboardResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.video.storyboard.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询复刻视频生成结果
        /// Summary: 查询复刻视频生成结果</para>
        /// </description>
        public QueryAntcloudMarketingagentVideoRemakeResponse QueryAntcloudMarketingagentVideoRemake(QueryAntcloudMarketingagentVideoRemakeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentVideoRemakeEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询复刻视频生成结果
        /// Summary: 查询复刻视频生成结果</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentVideoRemakeResponse> QueryAntcloudMarketingagentVideoRemakeAsync(QueryAntcloudMarketingagentVideoRemakeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentVideoRemakeExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询复刻视频生成结果
        /// Summary: 查询复刻视频生成结果</para>
        /// </description>
        public QueryAntcloudMarketingagentVideoRemakeResponse QueryAntcloudMarketingagentVideoRemakeEx(QueryAntcloudMarketingagentVideoRemakeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentVideoRemakeResponse>(DoRequest("1.0", "antcloud.marketingagent.video.remake.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询复刻视频生成结果
        /// Summary: 查询复刻视频生成结果</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentVideoRemakeResponse> QueryAntcloudMarketingagentVideoRemakeExAsync(QueryAntcloudMarketingagentVideoRemakeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentVideoRemakeResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.video.remake.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据拆解结果和新分镜生成视频
        /// Summary: 根据拆解结果和新分镜生成视频</para>
        /// </description>
        public ExecAntcloudMarketingagentVideoRemakeResponse ExecAntcloudMarketingagentVideoRemake(ExecAntcloudMarketingagentVideoRemakeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentVideoRemakeEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据拆解结果和新分镜生成视频
        /// Summary: 根据拆解结果和新分镜生成视频</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentVideoRemakeResponse> ExecAntcloudMarketingagentVideoRemakeAsync(ExecAntcloudMarketingagentVideoRemakeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentVideoRemakeExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据拆解结果和新分镜生成视频
        /// Summary: 根据拆解结果和新分镜生成视频</para>
        /// </description>
        public ExecAntcloudMarketingagentVideoRemakeResponse ExecAntcloudMarketingagentVideoRemakeEx(ExecAntcloudMarketingagentVideoRemakeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentVideoRemakeResponse>(DoRequest("1.0", "antcloud.marketingagent.video.remake.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 根据拆解结果和新分镜生成视频
        /// Summary: 根据拆解结果和新分镜生成视频</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentVideoRemakeResponse> ExecAntcloudMarketingagentVideoRemakeExAsync(ExecAntcloudMarketingagentVideoRemakeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentVideoRemakeResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.video.remake.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: AI视频解析
        /// Summary: AI视频解析</para>
        /// </description>
        public ExecAntcloudMarketingagentVideotemplateAnalysisResponse ExecAntcloudMarketingagentVideotemplateAnalysis(ExecAntcloudMarketingagentVideotemplateAnalysisRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentVideotemplateAnalysisEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: AI视频解析
        /// Summary: AI视频解析</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentVideotemplateAnalysisResponse> ExecAntcloudMarketingagentVideotemplateAnalysisAsync(ExecAntcloudMarketingagentVideotemplateAnalysisRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentVideotemplateAnalysisExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: AI视频解析
        /// Summary: AI视频解析</para>
        /// </description>
        public ExecAntcloudMarketingagentVideotemplateAnalysisResponse ExecAntcloudMarketingagentVideotemplateAnalysisEx(ExecAntcloudMarketingagentVideotemplateAnalysisRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentVideotemplateAnalysisResponse>(DoRequest("1.0", "antcloud.marketingagent.videotemplate.analysis.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: AI视频解析
        /// Summary: AI视频解析</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentVideotemplateAnalysisResponse> ExecAntcloudMarketingagentVideotemplateAnalysisExAsync(ExecAntcloudMarketingagentVideotemplateAnalysisRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentVideotemplateAnalysisResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.videotemplate.analysis.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频拆解查询结果
        /// Summary: 视频拆解查询结果</para>
        /// </description>
        public QueryAntcloudMarketingagentVideotemplateAnalysisResponse QueryAntcloudMarketingagentVideotemplateAnalysis(QueryAntcloudMarketingagentVideotemplateAnalysisRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentVideotemplateAnalysisEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频拆解查询结果
        /// Summary: 视频拆解查询结果</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentVideotemplateAnalysisResponse> QueryAntcloudMarketingagentVideotemplateAnalysisAsync(QueryAntcloudMarketingagentVideotemplateAnalysisRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentVideotemplateAnalysisExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频拆解查询结果
        /// Summary: 视频拆解查询结果</para>
        /// </description>
        public QueryAntcloudMarketingagentVideotemplateAnalysisResponse QueryAntcloudMarketingagentVideotemplateAnalysisEx(QueryAntcloudMarketingagentVideotemplateAnalysisRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentVideotemplateAnalysisResponse>(DoRequest("1.0", "antcloud.marketingagent.videotemplate.analysis.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 视频拆解查询结果
        /// Summary: 视频拆解查询结果</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentVideotemplateAnalysisResponse> QueryAntcloudMarketingagentVideotemplateAnalysisExAsync(QueryAntcloudMarketingagentVideotemplateAnalysisRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentVideotemplateAnalysisResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.videotemplate.analysis.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
        /// Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。</para>
        /// </description>
        public PushAntcloudMarketingagentCreativeMaterialtemplateResponse PushAntcloudMarketingagentCreativeMaterialtemplate(PushAntcloudMarketingagentCreativeMaterialtemplateRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return PushAntcloudMarketingagentCreativeMaterialtemplateEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
        /// Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。</para>
        /// </description>
        public async Task<PushAntcloudMarketingagentCreativeMaterialtemplateResponse> PushAntcloudMarketingagentCreativeMaterialtemplateAsync(PushAntcloudMarketingagentCreativeMaterialtemplateRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await PushAntcloudMarketingagentCreativeMaterialtemplateExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
        /// Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。</para>
        /// </description>
        public PushAntcloudMarketingagentCreativeMaterialtemplateResponse PushAntcloudMarketingagentCreativeMaterialtemplateEx(PushAntcloudMarketingagentCreativeMaterialtemplateRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.materialtemplate.push",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    PushAntcloudMarketingagentCreativeMaterialtemplateResponse pushAntcloudMarketingagentCreativeMaterialtemplateResponse = new PushAntcloudMarketingagentCreativeMaterialtemplateResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return pushAntcloudMarketingagentCreativeMaterialtemplateResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<PushAntcloudMarketingagentCreativeMaterialtemplateResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.materialtemplate.push", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
        /// Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。</para>
        /// </description>
        public async Task<PushAntcloudMarketingagentCreativeMaterialtemplateResponse> PushAntcloudMarketingagentCreativeMaterialtemplateExAsync(PushAntcloudMarketingagentCreativeMaterialtemplateRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.materialtemplate.push",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    PushAntcloudMarketingagentCreativeMaterialtemplateResponse pushAntcloudMarketingagentCreativeMaterialtemplateResponse = new PushAntcloudMarketingagentCreativeMaterialtemplateResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return pushAntcloudMarketingagentCreativeMaterialtemplateResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<PushAntcloudMarketingagentCreativeMaterialtemplateResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.materialtemplate.push", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
        /// Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeMaterialtemplateResponse QueryAntcloudMarketingagentCreativeMaterialtemplate(QueryAntcloudMarketingagentCreativeMaterialtemplateRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentCreativeMaterialtemplateEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
        /// Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeMaterialtemplateResponse> QueryAntcloudMarketingagentCreativeMaterialtemplateAsync(QueryAntcloudMarketingagentCreativeMaterialtemplateRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentCreativeMaterialtemplateExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
        /// Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。</para>
        /// </description>
        public QueryAntcloudMarketingagentCreativeMaterialtemplateResponse QueryAntcloudMarketingagentCreativeMaterialtemplateEx(QueryAntcloudMarketingagentCreativeMaterialtemplateRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeMaterialtemplateResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.materialtemplate.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
        /// Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentCreativeMaterialtemplateResponse> QueryAntcloudMarketingagentCreativeMaterialtemplateExAsync(QueryAntcloudMarketingagentCreativeMaterialtemplateRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentCreativeMaterialtemplateResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.materialtemplate.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
        /// Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。</para>
        /// </description>
        public ExecAntcloudMarketingagentMixScriptResponse ExecAntcloudMarketingagentMixScript(ExecAntcloudMarketingagentMixScriptRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentMixScriptEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
        /// Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentMixScriptResponse> ExecAntcloudMarketingagentMixScriptAsync(ExecAntcloudMarketingagentMixScriptRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentMixScriptExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
        /// Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。</para>
        /// </description>
        public ExecAntcloudMarketingagentMixScriptResponse ExecAntcloudMarketingagentMixScriptEx(ExecAntcloudMarketingagentMixScriptRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentMixScriptResponse>(DoRequest("1.0", "antcloud.marketingagent.mix.script.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
        /// Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentMixScriptResponse> ExecAntcloudMarketingagentMixScriptExAsync(ExecAntcloudMarketingagentMixScriptRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentMixScriptResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.mix.script.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
        /// Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。</para>
        /// </description>
        public QueryAntcloudMarketingagentMixScriptResponse QueryAntcloudMarketingagentMixScript(QueryAntcloudMarketingagentMixScriptRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentMixScriptEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
        /// Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentMixScriptResponse> QueryAntcloudMarketingagentMixScriptAsync(QueryAntcloudMarketingagentMixScriptRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentMixScriptExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
        /// Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。</para>
        /// </description>
        public QueryAntcloudMarketingagentMixScriptResponse QueryAntcloudMarketingagentMixScriptEx(QueryAntcloudMarketingagentMixScriptRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentMixScriptResponse>(DoRequest("1.0", "antcloud.marketingagent.mix.script.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
        /// Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentMixScriptResponse> QueryAntcloudMarketingagentMixScriptExAsync(QueryAntcloudMarketingagentMixScriptRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentMixScriptResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.mix.script.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
        /// Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。</para>
        /// </description>
        public ExecAntcloudMarketingagentMixRegenerateResponse ExecAntcloudMarketingagentMixRegenerate(ExecAntcloudMarketingagentMixRegenerateRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentMixRegenerateEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
        /// Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentMixRegenerateResponse> ExecAntcloudMarketingagentMixRegenerateAsync(ExecAntcloudMarketingagentMixRegenerateRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentMixRegenerateExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
        /// Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。</para>
        /// </description>
        public ExecAntcloudMarketingagentMixRegenerateResponse ExecAntcloudMarketingagentMixRegenerateEx(ExecAntcloudMarketingagentMixRegenerateRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentMixRegenerateResponse>(DoRequest("1.0", "antcloud.marketingagent.mix.regenerate.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
        /// Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentMixRegenerateResponse> ExecAntcloudMarketingagentMixRegenerateExAsync(ExecAntcloudMarketingagentMixRegenerateRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentMixRegenerateResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.mix.regenerate.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
        /// Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。</para>
        /// </description>
        public ExecAntcloudMarketingagentMixRenderResponse ExecAntcloudMarketingagentMixRender(ExecAntcloudMarketingagentMixRenderRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecAntcloudMarketingagentMixRenderEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
        /// Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentMixRenderResponse> ExecAntcloudMarketingagentMixRenderAsync(ExecAntcloudMarketingagentMixRenderRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecAntcloudMarketingagentMixRenderExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
        /// Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。</para>
        /// </description>
        public ExecAntcloudMarketingagentMixRenderResponse ExecAntcloudMarketingagentMixRenderEx(ExecAntcloudMarketingagentMixRenderRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentMixRenderResponse>(DoRequest("1.0", "antcloud.marketingagent.mix.render.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
        /// Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。</para>
        /// </description>
        public async Task<ExecAntcloudMarketingagentMixRenderResponse> ExecAntcloudMarketingagentMixRenderExAsync(ExecAntcloudMarketingagentMixRenderRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecAntcloudMarketingagentMixRenderResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.mix.render.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
        /// Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。</para>
        /// </description>
        public QueryAntcloudMarketingagentMixRenderResponse QueryAntcloudMarketingagentMixRender(QueryAntcloudMarketingagentMixRenderRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAntcloudMarketingagentMixRenderEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
        /// Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentMixRenderResponse> QueryAntcloudMarketingagentMixRenderAsync(QueryAntcloudMarketingagentMixRenderRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAntcloudMarketingagentMixRenderExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
        /// Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。</para>
        /// </description>
        public QueryAntcloudMarketingagentMixRenderResponse QueryAntcloudMarketingagentMixRenderEx(QueryAntcloudMarketingagentMixRenderRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentMixRenderResponse>(DoRequest("1.0", "antcloud.marketingagent.mix.render.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
        /// Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。</para>
        /// </description>
        public async Task<QueryAntcloudMarketingagentMixRenderResponse> QueryAntcloudMarketingagentMixRenderExAsync(QueryAntcloudMarketingagentMixRenderRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAntcloudMarketingagentMixRenderResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.mix.render.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: OSS Multipart 分片上传：初始化上传会话
        /// Summary: OSS Multipart 分片上传：初始化上传会话</para>
        /// </description>
        public InitAntcloudMarketingagentCreativeChunkResponse InitAntcloudMarketingagentCreativeChunk(InitAntcloudMarketingagentCreativeChunkRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return InitAntcloudMarketingagentCreativeChunkEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: OSS Multipart 分片上传：初始化上传会话
        /// Summary: OSS Multipart 分片上传：初始化上传会话</para>
        /// </description>
        public async Task<InitAntcloudMarketingagentCreativeChunkResponse> InitAntcloudMarketingagentCreativeChunkAsync(InitAntcloudMarketingagentCreativeChunkRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await InitAntcloudMarketingagentCreativeChunkExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: OSS Multipart 分片上传：初始化上传会话
        /// Summary: OSS Multipart 分片上传：初始化上传会话</para>
        /// </description>
        public InitAntcloudMarketingagentCreativeChunkResponse InitAntcloudMarketingagentCreativeChunkEx(InitAntcloudMarketingagentCreativeChunkRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<InitAntcloudMarketingagentCreativeChunkResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.chunk.init", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: OSS Multipart 分片上传：初始化上传会话
        /// Summary: OSS Multipart 分片上传：初始化上传会话</para>
        /// </description>
        public async Task<InitAntcloudMarketingagentCreativeChunkResponse> InitAntcloudMarketingagentCreativeChunkExAsync(InitAntcloudMarketingagentCreativeChunkRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<InitAntcloudMarketingagentCreativeChunkResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.chunk.init", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: OSS Multipart 分片上传：提交单个分片
        /// Summary: OSS Multipart 分片上传：提交单个分片</para>
        /// </description>
        public PushAntcloudMarketingagentCreativeChunkResponse PushAntcloudMarketingagentCreativeChunk(PushAntcloudMarketingagentCreativeChunkRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return PushAntcloudMarketingagentCreativeChunkEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: OSS Multipart 分片上传：提交单个分片
        /// Summary: OSS Multipart 分片上传：提交单个分片</para>
        /// </description>
        public async Task<PushAntcloudMarketingagentCreativeChunkResponse> PushAntcloudMarketingagentCreativeChunkAsync(PushAntcloudMarketingagentCreativeChunkRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await PushAntcloudMarketingagentCreativeChunkExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: OSS Multipart 分片上传：提交单个分片
        /// Summary: OSS Multipart 分片上传：提交单个分片</para>
        /// </description>
        public PushAntcloudMarketingagentCreativeChunkResponse PushAntcloudMarketingagentCreativeChunkEx(PushAntcloudMarketingagentCreativeChunkRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.chunk.push",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    PushAntcloudMarketingagentCreativeChunkResponse pushAntcloudMarketingagentCreativeChunkResponse = new PushAntcloudMarketingagentCreativeChunkResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return pushAntcloudMarketingagentCreativeChunkResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<PushAntcloudMarketingagentCreativeChunkResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.chunk.push", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: OSS Multipart 分片上传：提交单个分片
        /// Summary: OSS Multipart 分片上传：提交单个分片</para>
        /// </description>
        public async Task<PushAntcloudMarketingagentCreativeChunkResponse> PushAntcloudMarketingagentCreativeChunkExAsync(PushAntcloudMarketingagentCreativeChunkRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "antcloud.marketingagent.creative.chunk.push",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    PushAntcloudMarketingagentCreativeChunkResponse pushAntcloudMarketingagentCreativeChunkResponse = new PushAntcloudMarketingagentCreativeChunkResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return pushAntcloudMarketingagentCreativeChunkResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<PushAntcloudMarketingagentCreativeChunkResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.chunk.push", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: OSS Multipart 分片上传：合并并确认完成
        /// Summary: OSS Multipart 分片上传：合并并确认完成</para>
        /// </description>
        public SaveAntcloudMarketingagentCreativeChunkResponse SaveAntcloudMarketingagentCreativeChunk(SaveAntcloudMarketingagentCreativeChunkRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return SaveAntcloudMarketingagentCreativeChunkEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: OSS Multipart 分片上传：合并并确认完成
        /// Summary: OSS Multipart 分片上传：合并并确认完成</para>
        /// </description>
        public async Task<SaveAntcloudMarketingagentCreativeChunkResponse> SaveAntcloudMarketingagentCreativeChunkAsync(SaveAntcloudMarketingagentCreativeChunkRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await SaveAntcloudMarketingagentCreativeChunkExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: OSS Multipart 分片上传：合并并确认完成
        /// Summary: OSS Multipart 分片上传：合并并确认完成</para>
        /// </description>
        public SaveAntcloudMarketingagentCreativeChunkResponse SaveAntcloudMarketingagentCreativeChunkEx(SaveAntcloudMarketingagentCreativeChunkRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<SaveAntcloudMarketingagentCreativeChunkResponse>(DoRequest("1.0", "antcloud.marketingagent.creative.chunk.save", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: OSS Multipart 分片上传：合并并确认完成
        /// Summary: OSS Multipart 分片上传：合并并确认完成</para>
        /// </description>
        public async Task<SaveAntcloudMarketingagentCreativeChunkResponse> SaveAntcloudMarketingagentCreativeChunkExAsync(SaveAntcloudMarketingagentCreativeChunkRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<SaveAntcloudMarketingagentCreativeChunkResponse>(await DoRequestAsync("1.0", "antcloud.marketingagent.creative.chunk.save", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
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
