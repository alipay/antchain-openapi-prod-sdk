// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections;
using System.Collections.Generic;
using System.IO;
using System.Threading.Tasks;

using Tea;
using Tea.Utils;

using AntChain.SDK.REALPERSON.Models;

namespace AntChain.SDK.REALPERSON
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
                        {"sdk_version", "1.23.8"},
                        {"_prod_code", "REALPERSON"},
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
                        {"sdk_version", "1.23.8"},
                        {"_prod_code", "REALPERSON"},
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
        /// <para>Description: 查询认证的结果和相关信息
        /// Summary: 认证查询</para>
        /// </description>
        public QueryFacevrfServerResponse QueryFacevrfServer(QueryFacevrfServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryFacevrfServerEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询认证的结果和相关信息
        /// Summary: 认证查询</para>
        /// </description>
        public async Task<QueryFacevrfServerResponse> QueryFacevrfServerAsync(QueryFacevrfServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryFacevrfServerExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询认证的结果和相关信息
        /// Summary: 认证查询</para>
        /// </description>
        public QueryFacevrfServerResponse QueryFacevrfServerEx(QueryFacevrfServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryFacevrfServerResponse>(DoRequest("1.0", "di.realperson.facevrf.server.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询认证的结果和相关信息
        /// Summary: 认证查询</para>
        /// </description>
        public async Task<QueryFacevrfServerResponse> QueryFacevrfServerExAsync(QueryFacevrfServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryFacevrfServerResponse>(await DoRequestAsync("1.0", "di.realperson.facevrf.server.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 服务端认证创建，传入认证信息，获取认证ID（和url）
        /// Summary: 认证创建</para>
        /// </description>
        public CreateFacevrfServerResponse CreateFacevrfServer(CreateFacevrfServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CreateFacevrfServerEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 服务端认证创建，传入认证信息，获取认证ID（和url）
        /// Summary: 认证创建</para>
        /// </description>
        public async Task<CreateFacevrfServerResponse> CreateFacevrfServerAsync(CreateFacevrfServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CreateFacevrfServerExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 服务端认证创建，传入认证信息，获取认证ID（和url）
        /// Summary: 认证创建</para>
        /// </description>
        public CreateFacevrfServerResponse CreateFacevrfServerEx(CreateFacevrfServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateFacevrfServerResponse>(DoRequest("1.0", "di.realperson.facevrf.server.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 服务端认证创建，传入认证信息，获取认证ID（和url）
        /// Summary: 认证创建</para>
        /// </description>
        public async Task<CreateFacevrfServerResponse> CreateFacevrfServerExAsync(CreateFacevrfServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateFacevrfServerResponse>(await DoRequestAsync("1.0", "di.realperson.facevrf.server.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端比对，直接输入待比对的图片，返回比对结果
        /// Summary: 纯服务端比对</para>
        /// </description>
        public ExecFacevrfServerResponse ExecFacevrfServer(ExecFacevrfServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecFacevrfServerEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端比对，直接输入待比对的图片，返回比对结果
        /// Summary: 纯服务端比对</para>
        /// </description>
        public async Task<ExecFacevrfServerResponse> ExecFacevrfServerAsync(ExecFacevrfServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecFacevrfServerExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端比对，直接输入待比对的图片，返回比对结果
        /// Summary: 纯服务端比对</para>
        /// </description>
        public ExecFacevrfServerResponse ExecFacevrfServerEx(ExecFacevrfServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecFacevrfServerResponse>(DoRequest("1.0", "di.realperson.facevrf.server.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端比对，直接输入待比对的图片，返回比对结果
        /// Summary: 纯服务端比对</para>
        /// </description>
        public async Task<ExecFacevrfServerResponse> ExecFacevrfServerExAsync(ExecFacevrfServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecFacevrfServerResponse>(await DoRequestAsync("1.0", "di.realperson.facevrf.server.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 传入某次刷脸的certifyID，获得刷脸存证的pdf文件和司法脸统一证据ID，这两份数据可以在司法链的控制台中进行核验存证是否被记录在区块链上从而证实其真实可信。
        /// Summary: 商户获取司法链上刷脸存证和统一证据ID</para>
        /// </description>
        public GetFacevrfEvidenceResponse GetFacevrfEvidence(GetFacevrfEvidenceRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return GetFacevrfEvidenceEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 传入某次刷脸的certifyID，获得刷脸存证的pdf文件和司法脸统一证据ID，这两份数据可以在司法链的控制台中进行核验存证是否被记录在区块链上从而证实其真实可信。
        /// Summary: 商户获取司法链上刷脸存证和统一证据ID</para>
        /// </description>
        public async Task<GetFacevrfEvidenceResponse> GetFacevrfEvidenceAsync(GetFacevrfEvidenceRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await GetFacevrfEvidenceExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 传入某次刷脸的certifyID，获得刷脸存证的pdf文件和司法脸统一证据ID，这两份数据可以在司法链的控制台中进行核验存证是否被记录在区块链上从而证实其真实可信。
        /// Summary: 商户获取司法链上刷脸存证和统一证据ID</para>
        /// </description>
        public GetFacevrfEvidenceResponse GetFacevrfEvidenceEx(GetFacevrfEvidenceRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetFacevrfEvidenceResponse>(DoRequest("1.0", "di.realperson.facevrf.evidence.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 传入某次刷脸的certifyID，获得刷脸存证的pdf文件和司法脸统一证据ID，这两份数据可以在司法链的控制台中进行核验存证是否被记录在区块链上从而证实其真实可信。
        /// Summary: 商户获取司法链上刷脸存证和统一证据ID</para>
        /// </description>
        public async Task<GetFacevrfEvidenceResponse> GetFacevrfEvidenceExAsync(GetFacevrfEvidenceRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<GetFacevrfEvidenceResponse>(await DoRequestAsync("1.0", "di.realperson.facevrf.evidence.get", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人二要素认证
        /// Summary: 个人二要素认证</para>
        /// </description>
        public CheckIndividualidTwometaResponse CheckIndividualidTwometa(CheckIndividualidTwometaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CheckIndividualidTwometaEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人二要素认证
        /// Summary: 个人二要素认证</para>
        /// </description>
        public async Task<CheckIndividualidTwometaResponse> CheckIndividualidTwometaAsync(CheckIndividualidTwometaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CheckIndividualidTwometaExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人二要素认证
        /// Summary: 个人二要素认证</para>
        /// </description>
        public CheckIndividualidTwometaResponse CheckIndividualidTwometaEx(CheckIndividualidTwometaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckIndividualidTwometaResponse>(DoRequest("1.0", "di.realperson.individualid.twometa.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人二要素认证
        /// Summary: 个人二要素认证</para>
        /// </description>
        public async Task<CheckIndividualidTwometaResponse> CheckIndividualidTwometaExAsync(CheckIndividualidTwometaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckIndividualidTwometaResponse>(await DoRequestAsync("1.0", "di.realperson.individualid.twometa.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人三要素认证
        /// Summary: 个人三要素认证</para>
        /// </description>
        public CheckIndividualidThreemetaResponse CheckIndividualidThreemeta(CheckIndividualidThreemetaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CheckIndividualidThreemetaEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人三要素认证
        /// Summary: 个人三要素认证</para>
        /// </description>
        public async Task<CheckIndividualidThreemetaResponse> CheckIndividualidThreemetaAsync(CheckIndividualidThreemetaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CheckIndividualidThreemetaExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人三要素认证
        /// Summary: 个人三要素认证</para>
        /// </description>
        public CheckIndividualidThreemetaResponse CheckIndividualidThreemetaEx(CheckIndividualidThreemetaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckIndividualidThreemetaResponse>(DoRequest("1.0", "di.realperson.individualid.threemeta.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人三要素认证
        /// Summary: 个人三要素认证</para>
        /// </description>
        public async Task<CheckIndividualidThreemetaResponse> CheckIndividualidThreemetaExAsync(CheckIndividualidThreemetaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckIndividualidThreemetaResponse>(await DoRequestAsync("1.0", "di.realperson.individualid.threemeta.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人四要素认证
        /// Summary: 个人四要素认证</para>
        /// </description>
        public CheckIndividualidFourmetaResponse CheckIndividualidFourmeta(CheckIndividualidFourmetaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CheckIndividualidFourmetaEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人四要素认证
        /// Summary: 个人四要素认证</para>
        /// </description>
        public async Task<CheckIndividualidFourmetaResponse> CheckIndividualidFourmetaAsync(CheckIndividualidFourmetaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CheckIndividualidFourmetaExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人四要素认证
        /// Summary: 个人四要素认证</para>
        /// </description>
        public CheckIndividualidFourmetaResponse CheckIndividualidFourmetaEx(CheckIndividualidFourmetaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckIndividualidFourmetaResponse>(DoRequest("1.0", "di.realperson.individualid.fourmeta.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人四要素认证
        /// Summary: 个人四要素认证</para>
        /// </description>
        public async Task<CheckIndividualidFourmetaResponse> CheckIndividualidFourmetaExAsync(CheckIndividualidFourmetaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckIndividualidFourmetaResponse>(await DoRequestAsync("1.0", "di.realperson.individualid.fourmeta.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人三要素认证（场景路由）
        /// Summary: 个人三要素认证（场景路由）</para>
        /// </description>
        public CheckRouteThreemetaResponse CheckRouteThreemeta(CheckRouteThreemetaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CheckRouteThreemetaEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人三要素认证（场景路由）
        /// Summary: 个人三要素认证（场景路由）</para>
        /// </description>
        public async Task<CheckRouteThreemetaResponse> CheckRouteThreemetaAsync(CheckRouteThreemetaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CheckRouteThreemetaExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人三要素认证（场景路由）
        /// Summary: 个人三要素认证（场景路由）</para>
        /// </description>
        public CheckRouteThreemetaResponse CheckRouteThreemetaEx(CheckRouteThreemetaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckRouteThreemetaResponse>(DoRequest("1.0", "di.realperson.route.threemeta.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人三要素认证（场景路由）
        /// Summary: 个人三要素认证（场景路由）</para>
        /// </description>
        public async Task<CheckRouteThreemetaResponse> CheckRouteThreemetaExAsync(CheckRouteThreemetaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckRouteThreemetaResponse>(await DoRequestAsync("1.0", "di.realperson.route.threemeta.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端声纹注册
        /// Summary: 纯服务端声纹注册</para>
        /// </description>
        public CreateVoiceprintServermodeResponse CreateVoiceprintServermode(CreateVoiceprintServermodeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CreateVoiceprintServermodeEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端声纹注册
        /// Summary: 纯服务端声纹注册</para>
        /// </description>
        public async Task<CreateVoiceprintServermodeResponse> CreateVoiceprintServermodeAsync(CreateVoiceprintServermodeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CreateVoiceprintServermodeExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端声纹注册
        /// Summary: 纯服务端声纹注册</para>
        /// </description>
        public CreateVoiceprintServermodeResponse CreateVoiceprintServermodeEx(CreateVoiceprintServermodeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.voiceprint.servermode.create",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    CreateVoiceprintServermodeResponse createVoiceprintServermodeResponse = new CreateVoiceprintServermodeResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return createVoiceprintServermodeResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateVoiceprintServermodeResponse>(DoRequest("1.0", "di.realperson.voiceprint.servermode.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端声纹注册
        /// Summary: 纯服务端声纹注册</para>
        /// </description>
        public async Task<CreateVoiceprintServermodeResponse> CreateVoiceprintServermodeExAsync(CreateVoiceprintServermodeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.voiceprint.servermode.create",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    CreateVoiceprintServermodeResponse createVoiceprintServermodeResponse = new CreateVoiceprintServermodeResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return createVoiceprintServermodeResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateVoiceprintServermodeResponse>(await DoRequestAsync("1.0", "di.realperson.voiceprint.servermode.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端声纹比对
        /// Summary: 纯服务端声纹比对</para>
        /// </description>
        public VerifyVoiceprintServermodeResponse VerifyVoiceprintServermode(VerifyVoiceprintServermodeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return VerifyVoiceprintServermodeEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端声纹比对
        /// Summary: 纯服务端声纹比对</para>
        /// </description>
        public async Task<VerifyVoiceprintServermodeResponse> VerifyVoiceprintServermodeAsync(VerifyVoiceprintServermodeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await VerifyVoiceprintServermodeExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端声纹比对
        /// Summary: 纯服务端声纹比对</para>
        /// </description>
        public VerifyVoiceprintServermodeResponse VerifyVoiceprintServermodeEx(VerifyVoiceprintServermodeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<VerifyVoiceprintServermodeResponse>(DoRequest("1.0", "di.realperson.voiceprint.servermode.verify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端声纹比对
        /// Summary: 纯服务端声纹比对</para>
        /// </description>
        public async Task<VerifyVoiceprintServermodeResponse> VerifyVoiceprintServermodeExAsync(VerifyVoiceprintServermodeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<VerifyVoiceprintServermodeResponse>(await DoRequestAsync("1.0", "di.realperson.voiceprint.servermode.verify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人二要素认证（场景路由）
        /// Summary: 个人二要素认证（场景路由）</para>
        /// </description>
        public CheckRouteTwometaResponse CheckRouteTwometa(CheckRouteTwometaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CheckRouteTwometaEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人二要素认证（场景路由）
        /// Summary: 个人二要素认证（场景路由）</para>
        /// </description>
        public async Task<CheckRouteTwometaResponse> CheckRouteTwometaAsync(CheckRouteTwometaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CheckRouteTwometaExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人二要素认证（场景路由）
        /// Summary: 个人二要素认证（场景路由）</para>
        /// </description>
        public CheckRouteTwometaResponse CheckRouteTwometaEx(CheckRouteTwometaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckRouteTwometaResponse>(DoRequest("1.0", "di.realperson.route.twometa.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人二要素认证（场景路由）
        /// Summary: 个人二要素认证（场景路由）</para>
        /// </description>
        public async Task<CheckRouteTwometaResponse> CheckRouteTwometaExAsync(CheckRouteTwometaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckRouteTwometaResponse>(await DoRequestAsync("1.0", "di.realperson.route.twometa.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 通过移动设备身份临时标识查询该设备相关的设备风险信息的服务
        /// Summary: 移动风险设备查询</para>
        /// </description>
        public QueryMobileRiskResponse QueryMobileRisk(QueryMobileRiskRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryMobileRiskEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 通过移动设备身份临时标识查询该设备相关的设备风险信息的服务
        /// Summary: 移动风险设备查询</para>
        /// </description>
        public async Task<QueryMobileRiskResponse> QueryMobileRiskAsync(QueryMobileRiskRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryMobileRiskExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 通过移动设备身份临时标识查询该设备相关的设备风险信息的服务
        /// Summary: 移动风险设备查询</para>
        /// </description>
        public QueryMobileRiskResponse QueryMobileRiskEx(QueryMobileRiskRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryMobileRiskResponse>(DoRequest("1.0", "di.realperson.mobile.risk.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 通过移动设备身份临时标识查询该设备相关的设备风险信息的服务
        /// Summary: 移动风险设备查询</para>
        /// </description>
        public async Task<QueryMobileRiskResponse> QueryMobileRiskExAsync(QueryMobileRiskRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryMobileRiskResponse>(await DoRequestAsync("1.0", "di.realperson.mobile.risk.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 通过认证ID查询认证人、认证时间等相关信息，供智科内部使用
        /// Summary: 查询认证人、认证时间等相关信息</para>
        /// </description>
        public DetailFacevrfServerResponse DetailFacevrfServer(DetailFacevrfServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return DetailFacevrfServerEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 通过认证ID查询认证人、认证时间等相关信息，供智科内部使用
        /// Summary: 查询认证人、认证时间等相关信息</para>
        /// </description>
        public async Task<DetailFacevrfServerResponse> DetailFacevrfServerAsync(DetailFacevrfServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await DetailFacevrfServerExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 通过认证ID查询认证人、认证时间等相关信息，供智科内部使用
        /// Summary: 查询认证人、认证时间等相关信息</para>
        /// </description>
        public DetailFacevrfServerResponse DetailFacevrfServerEx(DetailFacevrfServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<DetailFacevrfServerResponse>(DoRequest("1.0", "di.realperson.facevrf.server.detail", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 通过认证ID查询认证人、认证时间等相关信息，供智科内部使用
        /// Summary: 查询认证人、认证时间等相关信息</para>
        /// </description>
        public async Task<DetailFacevrfServerResponse> DetailFacevrfServerExAsync(DetailFacevrfServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<DetailFacevrfServerResponse>(await DoRequestAsync("1.0", "di.realperson.facevrf.server.detail", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 临工场景等场景下，通过主体的社保缴纳情况进行的反欺诈校验
        /// Summary: 个人反欺诈风险校验</para>
        /// </description>
        public CheckAnticheatPersonalResponse CheckAnticheatPersonal(CheckAnticheatPersonalRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CheckAnticheatPersonalEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 临工场景等场景下，通过主体的社保缴纳情况进行的反欺诈校验
        /// Summary: 个人反欺诈风险校验</para>
        /// </description>
        public async Task<CheckAnticheatPersonalResponse> CheckAnticheatPersonalAsync(CheckAnticheatPersonalRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CheckAnticheatPersonalExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 临工场景等场景下，通过主体的社保缴纳情况进行的反欺诈校验
        /// Summary: 个人反欺诈风险校验</para>
        /// </description>
        public CheckAnticheatPersonalResponse CheckAnticheatPersonalEx(CheckAnticheatPersonalRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckAnticheatPersonalResponse>(DoRequest("1.0", "di.realperson.anticheat.personal.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 临工场景等场景下，通过主体的社保缴纳情况进行的反欺诈校验
        /// Summary: 个人反欺诈风险校验</para>
        /// </description>
        public async Task<CheckAnticheatPersonalResponse> CheckAnticheatPersonalExAsync(CheckAnticheatPersonalRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckAnticheatPersonalResponse>(await DoRequestAsync("1.0", "di.realperson.anticheat.personal.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 二要素支持hash主体信息
        /// Summary: 个人二要素核验支持hash的主体信息</para>
        /// </description>
        public CheckTwometaHashResponse CheckTwometaHash(CheckTwometaHashRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CheckTwometaHashEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 二要素支持hash主体信息
        /// Summary: 个人二要素核验支持hash的主体信息</para>
        /// </description>
        public async Task<CheckTwometaHashResponse> CheckTwometaHashAsync(CheckTwometaHashRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CheckTwometaHashExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 二要素支持hash主体信息
        /// Summary: 个人二要素核验支持hash的主体信息</para>
        /// </description>
        public CheckTwometaHashResponse CheckTwometaHashEx(CheckTwometaHashRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckTwometaHashResponse>(DoRequest("1.0", "di.realperson.twometa.hash.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 二要素支持hash主体信息
        /// Summary: 个人二要素核验支持hash的主体信息</para>
        /// </description>
        public async Task<CheckTwometaHashResponse> CheckTwometaHashExAsync(CheckTwometaHashRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckTwometaHashResponse>(await DoRequestAsync("1.0", "di.realperson.twometa.hash.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 对接运营商等数据源查询手机号码的在网时长
        /// Summary: 三要素在网时长查询接口</para>
        /// </description>
        public QueryThreemetaOnlinetimeResponse QueryThreemetaOnlinetime(QueryThreemetaOnlinetimeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryThreemetaOnlinetimeEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 对接运营商等数据源查询手机号码的在网时长
        /// Summary: 三要素在网时长查询接口</para>
        /// </description>
        public async Task<QueryThreemetaOnlinetimeResponse> QueryThreemetaOnlinetimeAsync(QueryThreemetaOnlinetimeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryThreemetaOnlinetimeExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 对接运营商等数据源查询手机号码的在网时长
        /// Summary: 三要素在网时长查询接口</para>
        /// </description>
        public QueryThreemetaOnlinetimeResponse QueryThreemetaOnlinetimeEx(QueryThreemetaOnlinetimeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryThreemetaOnlinetimeResponse>(DoRequest("1.0", "di.realperson.threemeta.onlinetime.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 对接运营商等数据源查询手机号码的在网时长
        /// Summary: 三要素在网时长查询接口</para>
        /// </description>
        public async Task<QueryThreemetaOnlinetimeResponse> QueryThreemetaOnlinetimeExAsync(QueryThreemetaOnlinetimeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryThreemetaOnlinetimeResponse>(await DoRequestAsync("1.0", "di.realperson.threemeta.onlinetime.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 客户端初始化认证(OEM专用)
        /// Summary: 客户端初始化认证(OEM专用)</para>
        /// </description>
        public InitFacevrfZimResponse InitFacevrfZim(InitFacevrfZimRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return InitFacevrfZimEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 客户端初始化认证(OEM专用)
        /// Summary: 客户端初始化认证(OEM专用)</para>
        /// </description>
        public async Task<InitFacevrfZimResponse> InitFacevrfZimAsync(InitFacevrfZimRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await InitFacevrfZimExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 客户端初始化认证(OEM专用)
        /// Summary: 客户端初始化认证(OEM专用)</para>
        /// </description>
        public InitFacevrfZimResponse InitFacevrfZimEx(InitFacevrfZimRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<InitFacevrfZimResponse>(DoRequest("1.0", "di.realperson.facevrf.zim.init", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 客户端初始化认证(OEM专用)
        /// Summary: 客户端初始化认证(OEM专用)</para>
        /// </description>
        public async Task<InitFacevrfZimResponse> InitFacevrfZimExAsync(InitFacevrfZimRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<InitFacevrfZimResponse>(await DoRequestAsync("1.0", "di.realperson.facevrf.zim.init", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 客户端人脸验证(OEM专用)
        /// Summary: 客户端人脸验证(OEM专用)</para>
        /// </description>
        public VerifyFacevrfZimResponse VerifyFacevrfZim(VerifyFacevrfZimRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return VerifyFacevrfZimEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 客户端人脸验证(OEM专用)
        /// Summary: 客户端人脸验证(OEM专用)</para>
        /// </description>
        public async Task<VerifyFacevrfZimResponse> VerifyFacevrfZimAsync(VerifyFacevrfZimRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await VerifyFacevrfZimExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 客户端人脸验证(OEM专用)
        /// Summary: 客户端人脸验证(OEM专用)</para>
        /// </description>
        public VerifyFacevrfZimResponse VerifyFacevrfZimEx(VerifyFacevrfZimRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<VerifyFacevrfZimResponse>(DoRequest("1.0", "di.realperson.facevrf.zim.verify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 客户端人脸验证(OEM专用)
        /// Summary: 客户端人脸验证(OEM专用)</para>
        /// </description>
        public async Task<VerifyFacevrfZimResponse> VerifyFacevrfZimExAsync(VerifyFacevrfZimRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<VerifyFacevrfZimResponse>(await DoRequestAsync("1.0", "di.realperson.facevrf.zim.verify", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 卡证OCR
        /// Summary: 卡证OCR</para>
        /// </description>
        public RecognizeDocIndividualcardResponse RecognizeDocIndividualcard(RecognizeDocIndividualcardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return RecognizeDocIndividualcardEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 卡证OCR
        /// Summary: 卡证OCR</para>
        /// </description>
        public async Task<RecognizeDocIndividualcardResponse> RecognizeDocIndividualcardAsync(RecognizeDocIndividualcardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await RecognizeDocIndividualcardExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 卡证OCR
        /// Summary: 卡证OCR</para>
        /// </description>
        public RecognizeDocIndividualcardResponse RecognizeDocIndividualcardEx(RecognizeDocIndividualcardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.doc.individualcard.recognize",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    RecognizeDocIndividualcardResponse recognizeDocIndividualcardResponse = new RecognizeDocIndividualcardResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return recognizeDocIndividualcardResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<RecognizeDocIndividualcardResponse>(DoRequest("1.0", "di.realperson.doc.individualcard.recognize", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 卡证OCR
        /// Summary: 卡证OCR</para>
        /// </description>
        public async Task<RecognizeDocIndividualcardResponse> RecognizeDocIndividualcardExAsync(RecognizeDocIndividualcardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.doc.individualcard.recognize",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    RecognizeDocIndividualcardResponse recognizeDocIndividualcardResponse = new RecognizeDocIndividualcardResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return recognizeDocIndividualcardResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<RecognizeDocIndividualcardResponse>(await DoRequestAsync("1.0", "di.realperson.doc.individualcard.recognize", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡三要素
        /// Summary: 个人银行卡三要素</para>
        /// </description>
        public CheckThreemetaBankcardResponse CheckThreemetaBankcard(CheckThreemetaBankcardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CheckThreemetaBankcardEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡三要素
        /// Summary: 个人银行卡三要素</para>
        /// </description>
        public async Task<CheckThreemetaBankcardResponse> CheckThreemetaBankcardAsync(CheckThreemetaBankcardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CheckThreemetaBankcardExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡三要素
        /// Summary: 个人银行卡三要素</para>
        /// </description>
        public CheckThreemetaBankcardResponse CheckThreemetaBankcardEx(CheckThreemetaBankcardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckThreemetaBankcardResponse>(DoRequest("1.0", "di.realperson.threemeta.bankcard.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡三要素
        /// Summary: 个人银行卡三要素</para>
        /// </description>
        public async Task<CheckThreemetaBankcardResponse> CheckThreemetaBankcardExAsync(CheckThreemetaBankcardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckThreemetaBankcardResponse>(await DoRequestAsync("1.0", "di.realperson.threemeta.bankcard.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: deepsec终端安全风险标签查询
        /// Summary: deepsec终端安全风险标签查询</para>
        /// </description>
        public QueryDeepsecRiskResponse QueryDeepsecRisk(QueryDeepsecRiskRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryDeepsecRiskEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: deepsec终端安全风险标签查询
        /// Summary: deepsec终端安全风险标签查询</para>
        /// </description>
        public async Task<QueryDeepsecRiskResponse> QueryDeepsecRiskAsync(QueryDeepsecRiskRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryDeepsecRiskExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: deepsec终端安全风险标签查询
        /// Summary: deepsec终端安全风险标签查询</para>
        /// </description>
        public QueryDeepsecRiskResponse QueryDeepsecRiskEx(QueryDeepsecRiskRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryDeepsecRiskResponse>(DoRequest("1.0", "di.realperson.deepsec.risk.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: deepsec终端安全风险标签查询
        /// Summary: deepsec终端安全风险标签查询</para>
        /// </description>
        public async Task<QueryDeepsecRiskResponse> QueryDeepsecRiskExAsync(QueryDeepsecRiskRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryDeepsecRiskResponse>(await DoRequestAsync("1.0", "di.realperson.deepsec.risk.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: deepsec终端安全api，用于apdid查询
        /// Summary: tsbmrq设备id查询入口</para>
        /// </description>
        public QueryDeepsecTsbmrqResponse QueryDeepsecTsbmrq(QueryDeepsecTsbmrqRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryDeepsecTsbmrqEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: deepsec终端安全api，用于apdid查询
        /// Summary: tsbmrq设备id查询入口</para>
        /// </description>
        public async Task<QueryDeepsecTsbmrqResponse> QueryDeepsecTsbmrqAsync(QueryDeepsecTsbmrqRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryDeepsecTsbmrqExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: deepsec终端安全api，用于apdid查询
        /// Summary: tsbmrq设备id查询入口</para>
        /// </description>
        public QueryDeepsecTsbmrqResponse QueryDeepsecTsbmrqEx(QueryDeepsecTsbmrqRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryDeepsecTsbmrqResponse>(DoRequest("1.0", "di.realperson.deepsec.tsbmrq.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: deepsec终端安全api，用于apdid查询
        /// Summary: tsbmrq设备id查询入口</para>
        /// </description>
        public async Task<QueryDeepsecTsbmrqResponse> QueryDeepsecTsbmrqExAsync(QueryDeepsecTsbmrqRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryDeepsecTsbmrqResponse>(await DoRequestAsync("1.0", "di.realperson.deepsec.tsbmrq.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人运营商二次放号
        /// Summary: 个人运营商二次放号</para>
        /// </description>
        public QueryThreemetaPhonereuseResponse QueryThreemetaPhonereuse(QueryThreemetaPhonereuseRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryThreemetaPhonereuseEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人运营商二次放号
        /// Summary: 个人运营商二次放号</para>
        /// </description>
        public async Task<QueryThreemetaPhonereuseResponse> QueryThreemetaPhonereuseAsync(QueryThreemetaPhonereuseRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryThreemetaPhonereuseExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人运营商二次放号
        /// Summary: 个人运营商二次放号</para>
        /// </description>
        public QueryThreemetaPhonereuseResponse QueryThreemetaPhonereuseEx(QueryThreemetaPhonereuseRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryThreemetaPhonereuseResponse>(DoRequest("1.0", "di.realperson.threemeta.phonereuse.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人运营商二次放号
        /// Summary: 个人运营商二次放号</para>
        /// </description>
        public async Task<QueryThreemetaPhonereuseResponse> QueryThreemetaPhonereuseExAsync(QueryThreemetaPhonereuseRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryThreemetaPhonereuseResponse>(await DoRequestAsync("1.0", "di.realperson.threemeta.phonereuse.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询设备信息
        /// Summary: 设备信息查询for蚁盾</para>
        /// </description>
        public QueryTscenterDeviceResponse QueryTscenterDevice(QueryTscenterDeviceRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryTscenterDeviceEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询设备信息
        /// Summary: 设备信息查询for蚁盾</para>
        /// </description>
        public async Task<QueryTscenterDeviceResponse> QueryTscenterDeviceAsync(QueryTscenterDeviceRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryTscenterDeviceExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询设备信息
        /// Summary: 设备信息查询for蚁盾</para>
        /// </description>
        public QueryTscenterDeviceResponse QueryTscenterDeviceEx(QueryTscenterDeviceRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryTscenterDeviceResponse>(DoRequest("1.0", "di.realperson.tscenter.device.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询设备信息
        /// Summary: 设备信息查询for蚁盾</para>
        /// </description>
        public async Task<QueryTscenterDeviceResponse> QueryTscenterDeviceExAsync(QueryTscenterDeviceRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryTscenterDeviceResponse>(await DoRequestAsync("1.0", "di.realperson.tscenter.device.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 学历验证
        /// Summary: 学历验证</para>
        /// </description>
        public QueryEducationInfoResponse QueryEducationInfo(QueryEducationInfoRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryEducationInfoEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 学历验证
        /// Summary: 学历验证</para>
        /// </description>
        public async Task<QueryEducationInfoResponse> QueryEducationInfoAsync(QueryEducationInfoRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryEducationInfoExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 学历验证
        /// Summary: 学历验证</para>
        /// </description>
        public QueryEducationInfoResponse QueryEducationInfoEx(QueryEducationInfoRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryEducationInfoResponse>(DoRequest("1.0", "di.realperson.education.info.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 学历验证
        /// Summary: 学历验证</para>
        /// </description>
        public async Task<QueryEducationInfoResponse> QueryEducationInfoExAsync(QueryEducationInfoRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryEducationInfoResponse>(await DoRequestAsync("1.0", "di.realperson.education.info.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: demo用记录查询
        /// Summary: demo用记录查询</para>
        /// </description>
        public QueryDemoInfoResponse QueryDemoInfo(QueryDemoInfoRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryDemoInfoEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: demo用记录查询
        /// Summary: demo用记录查询</para>
        /// </description>
        public async Task<QueryDemoInfoResponse> QueryDemoInfoAsync(QueryDemoInfoRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryDemoInfoExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: demo用记录查询
        /// Summary: demo用记录查询</para>
        /// </description>
        public QueryDemoInfoResponse QueryDemoInfoEx(QueryDemoInfoRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryDemoInfoResponse>(DoRequest("1.0", "di.realperson.demo.info.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: demo用记录查询
        /// Summary: demo用记录查询</para>
        /// </description>
        public async Task<QueryDemoInfoResponse> QueryDemoInfoExAsync(QueryDemoInfoRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryDemoInfoResponse>(await DoRequestAsync("1.0", "di.realperson.demo.info.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡二要素
        /// Summary: 个人银行卡二要素</para>
        /// </description>
        public CheckBankcardTwometaResponse CheckBankcardTwometa(CheckBankcardTwometaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CheckBankcardTwometaEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡二要素
        /// Summary: 个人银行卡二要素</para>
        /// </description>
        public async Task<CheckBankcardTwometaResponse> CheckBankcardTwometaAsync(CheckBankcardTwometaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CheckBankcardTwometaExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡二要素
        /// Summary: 个人银行卡二要素</para>
        /// </description>
        public CheckBankcardTwometaResponse CheckBankcardTwometaEx(CheckBankcardTwometaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckBankcardTwometaResponse>(DoRequest("1.0", "di.realperson.bankcard.twometa.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡二要素
        /// Summary: 个人银行卡二要素</para>
        /// </description>
        public async Task<CheckBankcardTwometaResponse> CheckBankcardTwometaExAsync(CheckBankcardTwometaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckBankcardTwometaResponse>(await DoRequestAsync("1.0", "di.realperson.bankcard.twometa.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人运营商二要素
        /// Summary: 个人运营商二要素</para>
        /// </description>
        public CheckCarrierTwometaResponse CheckCarrierTwometa(CheckCarrierTwometaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CheckCarrierTwometaEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人运营商二要素
        /// Summary: 个人运营商二要素</para>
        /// </description>
        public async Task<CheckCarrierTwometaResponse> CheckCarrierTwometaAsync(CheckCarrierTwometaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CheckCarrierTwometaExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人运营商二要素
        /// Summary: 个人运营商二要素</para>
        /// </description>
        public CheckCarrierTwometaResponse CheckCarrierTwometaEx(CheckCarrierTwometaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckCarrierTwometaResponse>(DoRequest("1.0", "di.realperson.carrier.twometa.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人运营商二要素
        /// Summary: 个人运营商二要素</para>
        /// </description>
        public async Task<CheckCarrierTwometaResponse> CheckCarrierTwometaExAsync(CheckCarrierTwometaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckCarrierTwometaResponse>(await DoRequestAsync("1.0", "di.realperson.carrier.twometa.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: NFC实证
        /// Summary: NFC实证</para>
        /// </description>
        public CreateNfcServerResponse CreateNfcServer(CreateNfcServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CreateNfcServerEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: NFC实证
        /// Summary: NFC实证</para>
        /// </description>
        public async Task<CreateNfcServerResponse> CreateNfcServerAsync(CreateNfcServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CreateNfcServerExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: NFC实证
        /// Summary: NFC实证</para>
        /// </description>
        public CreateNfcServerResponse CreateNfcServerEx(CreateNfcServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateNfcServerResponse>(DoRequest("1.0", "di.realperson.nfc.server.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: NFC实证
        /// Summary: NFC实证</para>
        /// </description>
        public async Task<CreateNfcServerResponse> CreateNfcServerExAsync(CreateNfcServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateNfcServerResponse>(await DoRequestAsync("1.0", "di.realperson.nfc.server.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: NFC实证
        /// Summary: NFC实证</para>
        /// </description>
        public QueryNfcServerResponse QueryNfcServer(QueryNfcServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryNfcServerEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: NFC实证
        /// Summary: NFC实证</para>
        /// </description>
        public async Task<QueryNfcServerResponse> QueryNfcServerAsync(QueryNfcServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryNfcServerExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: NFC实证
        /// Summary: NFC实证</para>
        /// </description>
        public QueryNfcServerResponse QueryNfcServerEx(QueryNfcServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryNfcServerResponse>(DoRequest("1.0", "di.realperson.nfc.server.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: NFC实证
        /// Summary: NFC实证</para>
        /// </description>
        public async Task<QueryNfcServerResponse> QueryNfcServerExAsync(QueryNfcServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryNfcServerResponse>(await DoRequestAsync("1.0", "di.realperson.nfc.server.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 社会安全风险
        /// Summary: 社会安全风险</para>
        /// </description>
        public QuerySocialriskDetailResponse QuerySocialriskDetail(QuerySocialriskDetailRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QuerySocialriskDetailEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 社会安全风险
        /// Summary: 社会安全风险</para>
        /// </description>
        public async Task<QuerySocialriskDetailResponse> QuerySocialriskDetailAsync(QuerySocialriskDetailRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QuerySocialriskDetailExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 社会安全风险
        /// Summary: 社会安全风险</para>
        /// </description>
        public QuerySocialriskDetailResponse QuerySocialriskDetailEx(QuerySocialriskDetailRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QuerySocialriskDetailResponse>(DoRequest("1.0", "di.realperson.socialrisk.detail.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 社会安全风险
        /// Summary: 社会安全风险</para>
        /// </description>
        public async Task<QuerySocialriskDetailResponse> QuerySocialriskDetailExAsync(QuerySocialriskDetailRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QuerySocialriskDetailResponse>(await DoRequestAsync("1.0", "di.realperson.socialrisk.detail.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 运营商在网状态查询
        /// Summary: 运营商在网状态查询</para>
        /// </description>
        public QueryCarrierNetstatusResponse QueryCarrierNetstatus(QueryCarrierNetstatusRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCarrierNetstatusEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 运营商在网状态查询
        /// Summary: 运营商在网状态查询</para>
        /// </description>
        public async Task<QueryCarrierNetstatusResponse> QueryCarrierNetstatusAsync(QueryCarrierNetstatusRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCarrierNetstatusExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 运营商在网状态查询
        /// Summary: 运营商在网状态查询</para>
        /// </description>
        public QueryCarrierNetstatusResponse QueryCarrierNetstatusEx(QueryCarrierNetstatusRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCarrierNetstatusResponse>(DoRequest("1.0", "di.realperson.carrier.netstatus.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 运营商在网状态查询
        /// Summary: 运营商在网状态查询</para>
        /// </description>
        public async Task<QueryCarrierNetstatusResponse> QueryCarrierNetstatusExAsync(QueryCarrierNetstatusRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCarrierNetstatusResponse>(await DoRequestAsync("1.0", "di.realperson.carrier.netstatus.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 社会安全风险（简版）
        /// Summary: 社会安全风险（简版）</para>
        /// </description>
        public QuerySocialriskBriefResponse QuerySocialriskBrief(QuerySocialriskBriefRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QuerySocialriskBriefEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 社会安全风险（简版）
        /// Summary: 社会安全风险（简版）</para>
        /// </description>
        public async Task<QuerySocialriskBriefResponse> QuerySocialriskBriefAsync(QuerySocialriskBriefRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QuerySocialriskBriefExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 社会安全风险（简版）
        /// Summary: 社会安全风险（简版）</para>
        /// </description>
        public QuerySocialriskBriefResponse QuerySocialriskBriefEx(QuerySocialriskBriefRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QuerySocialriskBriefResponse>(DoRequest("1.0", "di.realperson.socialrisk.brief.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 社会安全风险（简版）
        /// Summary: 社会安全风险（简版）</para>
        /// </description>
        public async Task<QuerySocialriskBriefResponse> QuerySocialriskBriefExAsync(QuerySocialriskBriefRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QuerySocialriskBriefResponse>(await DoRequestAsync("1.0", "di.realperson.socialrisk.brief.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 社会安全风险（tob风控版）
        /// Summary: 社会安全风险（tob风控版）</para>
        /// </description>
        public QuerySocialriskTobriskResponse QuerySocialriskTobrisk(QuerySocialriskTobriskRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QuerySocialriskTobriskEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 社会安全风险（tob风控版）
        /// Summary: 社会安全风险（tob风控版）</para>
        /// </description>
        public async Task<QuerySocialriskTobriskResponse> QuerySocialriskTobriskAsync(QuerySocialriskTobriskRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QuerySocialriskTobriskExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 社会安全风险（tob风控版）
        /// Summary: 社会安全风险（tob风控版）</para>
        /// </description>
        public QuerySocialriskTobriskResponse QuerySocialriskTobriskEx(QuerySocialriskTobriskRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QuerySocialriskTobriskResponse>(DoRequest("1.0", "di.realperson.socialrisk.tobrisk.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 社会安全风险（tob风控版）
        /// Summary: 社会安全风险（tob风控版）</para>
        /// </description>
        public async Task<QuerySocialriskTobriskResponse> QuerySocialriskTobriskExAsync(QuerySocialriskTobriskRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QuerySocialriskTobriskResponse>(await DoRequestAsync("1.0", "di.realperson.socialrisk.tobrisk.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端比对，直接输入待比对的图片，返回比对结果
        /// Summary: 纯服务端比对V2版本</para>
        /// </description>
        public ExecFacevrfServermodeResponse ExecFacevrfServermode(ExecFacevrfServermodeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecFacevrfServermodeEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端比对，直接输入待比对的图片，返回比对结果
        /// Summary: 纯服务端比对V2版本</para>
        /// </description>
        public async Task<ExecFacevrfServermodeResponse> ExecFacevrfServermodeAsync(ExecFacevrfServermodeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecFacevrfServermodeExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端比对，直接输入待比对的图片，返回比对结果
        /// Summary: 纯服务端比对V2版本</para>
        /// </description>
        public ExecFacevrfServermodeResponse ExecFacevrfServermodeEx(ExecFacevrfServermodeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.facevrf.servermode.exec",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ExecFacevrfServermodeResponse execFacevrfServermodeResponse = new ExecFacevrfServermodeResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return execFacevrfServermodeResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecFacevrfServermodeResponse>(DoRequest("1.0", "di.realperson.facevrf.servermode.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端比对，直接输入待比对的图片，返回比对结果
        /// Summary: 纯服务端比对V2版本</para>
        /// </description>
        public async Task<ExecFacevrfServermodeResponse> ExecFacevrfServermodeExAsync(ExecFacevrfServermodeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.facevrf.servermode.exec",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ExecFacevrfServermodeResponse execFacevrfServermodeResponse = new ExecFacevrfServermodeResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return execFacevrfServermodeResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecFacevrfServermodeResponse>(await DoRequestAsync("1.0", "di.realperson.facevrf.servermode.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡状态标准版
        /// Summary: 个人银行卡状态标准版</para>
        /// </description>
        public QueryBankLivenessResponse QueryBankLiveness(QueryBankLivenessRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryBankLivenessEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡状态标准版
        /// Summary: 个人银行卡状态标准版</para>
        /// </description>
        public async Task<QueryBankLivenessResponse> QueryBankLivenessAsync(QueryBankLivenessRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryBankLivenessExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡状态标准版
        /// Summary: 个人银行卡状态标准版</para>
        /// </description>
        public QueryBankLivenessResponse QueryBankLivenessEx(QueryBankLivenessRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryBankLivenessResponse>(DoRequest("1.0", "di.realperson.bank.liveness.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡状态标准版
        /// Summary: 个人银行卡状态标准版</para>
        /// </description>
        public async Task<QueryBankLivenessResponse> QueryBankLivenessExAsync(QueryBankLivenessRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryBankLivenessResponse>(await DoRequestAsync("1.0", "di.realperson.bank.liveness.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用于阿里云渠道小程序域名的绑定
        /// Summary: 新增场景与域名映射</para>
        /// </description>
        public CreateConsoleDomainResponse CreateConsoleDomain(CreateConsoleDomainRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CreateConsoleDomainEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用于阿里云渠道小程序域名的绑定
        /// Summary: 新增场景与域名映射</para>
        /// </description>
        public async Task<CreateConsoleDomainResponse> CreateConsoleDomainAsync(CreateConsoleDomainRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CreateConsoleDomainExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用于阿里云渠道小程序域名的绑定
        /// Summary: 新增场景与域名映射</para>
        /// </description>
        public CreateConsoleDomainResponse CreateConsoleDomainEx(CreateConsoleDomainRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateConsoleDomainResponse>(DoRequest("1.0", "di.realperson.console.domain.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用于阿里云渠道小程序域名的绑定
        /// Summary: 新增场景与域名映射</para>
        /// </description>
        public async Task<CreateConsoleDomainResponse> CreateConsoleDomainExAsync(CreateConsoleDomainRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateConsoleDomainResponse>(await DoRequestAsync("1.0", "di.realperson.console.domain.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 阿里云控制台删除场景与域名映射
        /// Summary: 删除场景与域名映射</para>
        /// </description>
        public DeleteConsoleDomainResponse DeleteConsoleDomain(DeleteConsoleDomainRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return DeleteConsoleDomainEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 阿里云控制台删除场景与域名映射
        /// Summary: 删除场景与域名映射</para>
        /// </description>
        public async Task<DeleteConsoleDomainResponse> DeleteConsoleDomainAsync(DeleteConsoleDomainRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await DeleteConsoleDomainExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 阿里云控制台删除场景与域名映射
        /// Summary: 删除场景与域名映射</para>
        /// </description>
        public DeleteConsoleDomainResponse DeleteConsoleDomainEx(DeleteConsoleDomainRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<DeleteConsoleDomainResponse>(DoRequest("1.0", "di.realperson.console.domain.delete", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 阿里云控制台删除场景与域名映射
        /// Summary: 删除场景与域名映射</para>
        /// </description>
        public async Task<DeleteConsoleDomainResponse> DeleteConsoleDomainExAsync(DeleteConsoleDomainRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<DeleteConsoleDomainResponse>(await DoRequestAsync("1.0", "di.realperson.console.domain.delete", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 失联修复初始化
        /// Summary: 失联修复初始化</para>
        /// </description>
        public InitCarrierRepairmobileResponse InitCarrierRepairmobile(InitCarrierRepairmobileRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return InitCarrierRepairmobileEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 失联修复初始化
        /// Summary: 失联修复初始化</para>
        /// </description>
        public async Task<InitCarrierRepairmobileResponse> InitCarrierRepairmobileAsync(InitCarrierRepairmobileRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await InitCarrierRepairmobileExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 失联修复初始化
        /// Summary: 失联修复初始化</para>
        /// </description>
        public InitCarrierRepairmobileResponse InitCarrierRepairmobileEx(InitCarrierRepairmobileRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<InitCarrierRepairmobileResponse>(DoRequest("1.0", "di.realperson.carrier.repairmobile.init", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 失联修复初始化
        /// Summary: 失联修复初始化</para>
        /// </description>
        public async Task<InitCarrierRepairmobileResponse> InitCarrierRepairmobileExAsync(InitCarrierRepairmobileRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<InitCarrierRepairmobileResponse>(await DoRequestAsync("1.0", "di.realperson.carrier.repairmobile.init", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 失联修复查询修复结果
        /// Summary: 失联修复查询修复结果</para>
        /// </description>
        public QueryCarrierRepairmobileResponse QueryCarrierRepairmobile(QueryCarrierRepairmobileRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCarrierRepairmobileEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 失联修复查询修复结果
        /// Summary: 失联修复查询修复结果</para>
        /// </description>
        public async Task<QueryCarrierRepairmobileResponse> QueryCarrierRepairmobileAsync(QueryCarrierRepairmobileRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCarrierRepairmobileExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 失联修复查询修复结果
        /// Summary: 失联修复查询修复结果</para>
        /// </description>
        public QueryCarrierRepairmobileResponse QueryCarrierRepairmobileEx(QueryCarrierRepairmobileRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCarrierRepairmobileResponse>(DoRequest("1.0", "di.realperson.carrier.repairmobile.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 失联修复查询修复结果
        /// Summary: 失联修复查询修复结果</para>
        /// </description>
        public async Task<QueryCarrierRepairmobileResponse> QueryCarrierRepairmobileExAsync(QueryCarrierRepairmobileRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCarrierRepairmobileResponse>(await DoRequestAsync("1.0", "di.realperson.carrier.repairmobile.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 失联修复小号绑定
        /// Summary: 失联修复小号绑定</para>
        /// </description>
        public BindCarrierRepairmobileResponse BindCarrierRepairmobile(BindCarrierRepairmobileRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return BindCarrierRepairmobileEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 失联修复小号绑定
        /// Summary: 失联修复小号绑定</para>
        /// </description>
        public async Task<BindCarrierRepairmobileResponse> BindCarrierRepairmobileAsync(BindCarrierRepairmobileRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await BindCarrierRepairmobileExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 失联修复小号绑定
        /// Summary: 失联修复小号绑定</para>
        /// </description>
        public BindCarrierRepairmobileResponse BindCarrierRepairmobileEx(BindCarrierRepairmobileRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<BindCarrierRepairmobileResponse>(DoRequest("1.0", "di.realperson.carrier.repairmobile.bind", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 失联修复小号绑定
        /// Summary: 失联修复小号绑定</para>
        /// </description>
        public async Task<BindCarrierRepairmobileResponse> BindCarrierRepairmobileExAsync(BindCarrierRepairmobileRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<BindCarrierRepairmobileResponse>(await DoRequestAsync("1.0", "di.realperson.carrier.repairmobile.bind", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 外部机构数据上报
        /// Summary: 外部机构数据上报</para>
        /// </description>
        public ApplyExtOrgdataResponse ApplyExtOrgdata(ApplyExtOrgdataRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ApplyExtOrgdataEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 外部机构数据上报
        /// Summary: 外部机构数据上报</para>
        /// </description>
        public async Task<ApplyExtOrgdataResponse> ApplyExtOrgdataAsync(ApplyExtOrgdataRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ApplyExtOrgdataExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 外部机构数据上报
        /// Summary: 外部机构数据上报</para>
        /// </description>
        public ApplyExtOrgdataResponse ApplyExtOrgdataEx(ApplyExtOrgdataRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyExtOrgdataResponse>(DoRequest("1.0", "di.realperson.ext.orgdata.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 外部机构数据上报
        /// Summary: 外部机构数据上报</para>
        /// </description>
        public async Task<ApplyExtOrgdataResponse> ApplyExtOrgdataExAsync(ApplyExtOrgdataRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyExtOrgdataResponse>(await DoRequestAsync("1.0", "di.realperson.ext.orgdata.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 数科刷脸服务端初始化接口
        /// Summary: 数科刷脸服务端初始化接口</para>
        /// </description>
        public CreateFaceverifyServerResponse CreateFaceverifyServer(CreateFaceverifyServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CreateFaceverifyServerEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 数科刷脸服务端初始化接口
        /// Summary: 数科刷脸服务端初始化接口</para>
        /// </description>
        public async Task<CreateFaceverifyServerResponse> CreateFaceverifyServerAsync(CreateFaceverifyServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CreateFaceverifyServerExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 数科刷脸服务端初始化接口
        /// Summary: 数科刷脸服务端初始化接口</para>
        /// </description>
        public CreateFaceverifyServerResponse CreateFaceverifyServerEx(CreateFaceverifyServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.faceverify.server.create",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    CreateFaceverifyServerResponse createFaceverifyServerResponse = new CreateFaceverifyServerResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return createFaceverifyServerResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateFaceverifyServerResponse>(DoRequest("1.0", "di.realperson.faceverify.server.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 数科刷脸服务端初始化接口
        /// Summary: 数科刷脸服务端初始化接口</para>
        /// </description>
        public async Task<CreateFaceverifyServerResponse> CreateFaceverifyServerExAsync(CreateFaceverifyServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.faceverify.server.create",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    CreateFaceverifyServerResponse createFaceverifyServerResponse = new CreateFaceverifyServerResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return createFaceverifyServerResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateFaceverifyServerResponse>(await DoRequestAsync("1.0", "di.realperson.faceverify.server.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询认证的结果和相关信息
        /// Summary: 认证查询</para>
        /// </description>
        public QueryFaceverifyServerResponse QueryFaceverifyServer(QueryFaceverifyServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryFaceverifyServerEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询认证的结果和相关信息
        /// Summary: 认证查询</para>
        /// </description>
        public async Task<QueryFaceverifyServerResponse> QueryFaceverifyServerAsync(QueryFaceverifyServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryFaceverifyServerExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询认证的结果和相关信息
        /// Summary: 认证查询</para>
        /// </description>
        public QueryFaceverifyServerResponse QueryFaceverifyServerEx(QueryFaceverifyServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryFaceverifyServerResponse>(DoRequest("1.0", "di.realperson.faceverify.server.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询认证的结果和相关信息
        /// Summary: 认证查询</para>
        /// </description>
        public async Task<QueryFaceverifyServerResponse> QueryFaceverifyServerExAsync(QueryFaceverifyServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryFaceverifyServerResponse>(await DoRequestAsync("1.0", "di.realperson.faceverify.server.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡状态增强版
        /// Summary: 个人银行卡状态增强版</para>
        /// </description>
        public QueryBankLivenessplusResponse QueryBankLivenessplus(QueryBankLivenessplusRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryBankLivenessplusEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡状态增强版
        /// Summary: 个人银行卡状态增强版</para>
        /// </description>
        public async Task<QueryBankLivenessplusResponse> QueryBankLivenessplusAsync(QueryBankLivenessplusRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryBankLivenessplusExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡状态增强版
        /// Summary: 个人银行卡状态增强版</para>
        /// </description>
        public QueryBankLivenessplusResponse QueryBankLivenessplusEx(QueryBankLivenessplusRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryBankLivenessplusResponse>(DoRequest("1.0", "di.realperson.bank.livenessplus.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡状态增强版
        /// Summary: 个人银行卡状态增强版</para>
        /// </description>
        public async Task<QueryBankLivenessplusResponse> QueryBankLivenessplusExAsync(QueryBankLivenessplusRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryBankLivenessplusResponse>(await DoRequestAsync("1.0", "di.realperson.bank.livenessplus.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端比对基础版本，直接输入待比对的图片，返回比对结果
        /// Summary: 纯服务端比对基础版</para>
        /// </description>
        public ExecFaceverifyServermodeResponse ExecFaceverifyServermode(ExecFaceverifyServermodeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecFaceverifyServermodeEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端比对基础版本，直接输入待比对的图片，返回比对结果
        /// Summary: 纯服务端比对基础版</para>
        /// </description>
        public async Task<ExecFaceverifyServermodeResponse> ExecFaceverifyServermodeAsync(ExecFaceverifyServermodeRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecFaceverifyServermodeExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端比对基础版本，直接输入待比对的图片，返回比对结果
        /// Summary: 纯服务端比对基础版</para>
        /// </description>
        public ExecFaceverifyServermodeResponse ExecFaceverifyServermodeEx(ExecFaceverifyServermodeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.faceverify.servermode.exec",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ExecFaceverifyServermodeResponse execFaceverifyServermodeResponse = new ExecFaceverifyServermodeResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return execFaceverifyServermodeResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecFaceverifyServermodeResponse>(DoRequest("1.0", "di.realperson.faceverify.servermode.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 纯服务端比对基础版本，直接输入待比对的图片，返回比对结果
        /// Summary: 纯服务端比对基础版</para>
        /// </description>
        public async Task<ExecFaceverifyServermodeResponse> ExecFaceverifyServermodeExAsync(ExecFaceverifyServermodeRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.faceverify.servermode.exec",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ExecFaceverifyServermodeResponse execFaceverifyServermodeResponse = new ExecFaceverifyServermodeResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return execFaceverifyServermodeResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecFaceverifyServermodeResponse>(await DoRequestAsync("1.0", "di.realperson.faceverify.servermode.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 支付宝实人认证初始化接口
        /// Summary: 支付宝实人认证初始化接口</para>
        /// </description>
        public CreateAlipayverifyServerResponse CreateAlipayverifyServer(CreateAlipayverifyServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CreateAlipayverifyServerEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 支付宝实人认证初始化接口
        /// Summary: 支付宝实人认证初始化接口</para>
        /// </description>
        public async Task<CreateAlipayverifyServerResponse> CreateAlipayverifyServerAsync(CreateAlipayverifyServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CreateAlipayverifyServerExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 支付宝实人认证初始化接口
        /// Summary: 支付宝实人认证初始化接口</para>
        /// </description>
        public CreateAlipayverifyServerResponse CreateAlipayverifyServerEx(CreateAlipayverifyServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateAlipayverifyServerResponse>(DoRequest("1.0", "di.realperson.alipayverify.server.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 支付宝实人认证初始化接口
        /// Summary: 支付宝实人认证初始化接口</para>
        /// </description>
        public async Task<CreateAlipayverifyServerResponse> CreateAlipayverifyServerExAsync(CreateAlipayverifyServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CreateAlipayverifyServerResponse>(await DoRequestAsync("1.0", "di.realperson.alipayverify.server.create", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 支付宝实人认证查询接口
        /// Summary: 支付宝实人认证查询接口</para>
        /// </description>
        public QueryAlipayverifyServerResponse QueryAlipayverifyServer(QueryAlipayverifyServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryAlipayverifyServerEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 支付宝实人认证查询接口
        /// Summary: 支付宝实人认证查询接口</para>
        /// </description>
        public async Task<QueryAlipayverifyServerResponse> QueryAlipayverifyServerAsync(QueryAlipayverifyServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryAlipayverifyServerExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 支付宝实人认证查询接口
        /// Summary: 支付宝实人认证查询接口</para>
        /// </description>
        public QueryAlipayverifyServerResponse QueryAlipayverifyServerEx(QueryAlipayverifyServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAlipayverifyServerResponse>(DoRequest("1.0", "di.realperson.alipayverify.server.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 支付宝实人认证查询接口
        /// Summary: 支付宝实人认证查询接口</para>
        /// </description>
        public async Task<QueryAlipayverifyServerResponse> QueryAlipayverifyServerExAsync(QueryAlipayverifyServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryAlipayverifyServerResponse>(await DoRequestAsync("1.0", "di.realperson.alipayverify.server.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车辆资产验证
        /// Summary: 车辆资产验证</para>
        /// </description>
        public CheckCarTwometaResponse CheckCarTwometa(CheckCarTwometaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CheckCarTwometaEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车辆资产验证
        /// Summary: 车辆资产验证</para>
        /// </description>
        public async Task<CheckCarTwometaResponse> CheckCarTwometaAsync(CheckCarTwometaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CheckCarTwometaExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车辆资产验证
        /// Summary: 车辆资产验证</para>
        /// </description>
        public CheckCarTwometaResponse CheckCarTwometaEx(CheckCarTwometaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckCarTwometaResponse>(DoRequest("1.0", "di.realperson.car.twometa.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车辆资产验证
        /// Summary: 车辆资产验证</para>
        /// </description>
        public async Task<CheckCarTwometaResponse> CheckCarTwometaExAsync(CheckCarTwometaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckCarTwometaResponse>(await DoRequestAsync("1.0", "di.realperson.car.twometa.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 学历验证
        /// Summary: 学历验证</para>
        /// </description>
        public QueryEducationBackgroundResponse QueryEducationBackground(QueryEducationBackgroundRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryEducationBackgroundEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 学历验证
        /// Summary: 学历验证</para>
        /// </description>
        public async Task<QueryEducationBackgroundResponse> QueryEducationBackgroundAsync(QueryEducationBackgroundRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryEducationBackgroundExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 学历验证
        /// Summary: 学历验证</para>
        /// </description>
        public QueryEducationBackgroundResponse QueryEducationBackgroundEx(QueryEducationBackgroundRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryEducationBackgroundResponse>(DoRequest("1.0", "di.realperson.education.background.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 学历验证
        /// Summary: 学历验证</para>
        /// </description>
        public async Task<QueryEducationBackgroundResponse> QueryEducationBackgroundExAsync(QueryEducationBackgroundRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryEducationBackgroundResponse>(await DoRequestAsync("1.0", "di.realperson.education.background.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡状态基础版
        /// Summary: 个人银行卡状态基础版</para>
        /// </description>
        public QueryBankLivenessfourResponse QueryBankLivenessfour(QueryBankLivenessfourRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryBankLivenessfourEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡状态基础版
        /// Summary: 个人银行卡状态基础版</para>
        /// </description>
        public async Task<QueryBankLivenessfourResponse> QueryBankLivenessfourAsync(QueryBankLivenessfourRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryBankLivenessfourExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡状态基础版
        /// Summary: 个人银行卡状态基础版</para>
        /// </description>
        public QueryBankLivenessfourResponse QueryBankLivenessfourEx(QueryBankLivenessfourRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryBankLivenessfourResponse>(DoRequest("1.0", "di.realperson.bank.livenessfour.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人银行卡状态基础版
        /// Summary: 个人银行卡状态基础版</para>
        /// </description>
        public async Task<QueryBankLivenessfourResponse> QueryBankLivenessfourExAsync(QueryBankLivenessfourRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryBankLivenessfourResponse>(await DoRequestAsync("1.0", "di.realperson.bank.livenessfour.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询认证的材料信息
        /// Summary: 认证材料查询</para>
        /// </description>
        public QueryFaceverifyServermaterialResponse QueryFaceverifyServermaterial(QueryFaceverifyServermaterialRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryFaceverifyServermaterialEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询认证的材料信息
        /// Summary: 认证材料查询</para>
        /// </description>
        public async Task<QueryFaceverifyServermaterialResponse> QueryFaceverifyServermaterialAsync(QueryFaceverifyServermaterialRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryFaceverifyServermaterialExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询认证的材料信息
        /// Summary: 认证材料查询</para>
        /// </description>
        public QueryFaceverifyServermaterialResponse QueryFaceverifyServermaterialEx(QueryFaceverifyServermaterialRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryFaceverifyServermaterialResponse>(DoRequest("1.0", "di.realperson.faceverify.servermaterial.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 查询认证的材料信息
        /// Summary: 认证材料查询</para>
        /// </description>
        public async Task<QueryFaceverifyServermaterialResponse> QueryFaceverifyServermaterialExAsync(QueryFaceverifyServermaterialRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryFaceverifyServermaterialResponse>(await DoRequestAsync("1.0", "di.realperson.faceverify.servermaterial.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 图片压缩接口
        /// Summary: 图片压缩接口</para>
        /// </description>
        public ScaleinImageResponse ScaleinImage(ScaleinImageRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ScaleinImageEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 图片压缩接口
        /// Summary: 图片压缩接口</para>
        /// </description>
        public async Task<ScaleinImageResponse> ScaleinImageAsync(ScaleinImageRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ScaleinImageExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 图片压缩接口
        /// Summary: 图片压缩接口</para>
        /// </description>
        public ScaleinImageResponse ScaleinImageEx(ScaleinImageRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.image.scalein",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ScaleinImageResponse scaleinImageResponse = new ScaleinImageResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return scaleinImageResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ScaleinImageResponse>(DoRequest("1.0", "di.realperson.image.scalein", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 图片压缩接口
        /// Summary: 图片压缩接口</para>
        /// </description>
        public async Task<ScaleinImageResponse> ScaleinImageExAsync(ScaleinImageRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.image.scalein",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    ScaleinImageResponse scaleinImageResponse = new ScaleinImageResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return scaleinImageResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ScaleinImageResponse>(await DoRequestAsync("1.0", "di.realperson.image.scalein", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 要素卡证OCR
        /// Summary: 要素卡证OCR</para>
        /// </description>
        public RecognizeOcrIndividualcardResponse RecognizeOcrIndividualcard(RecognizeOcrIndividualcardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return RecognizeOcrIndividualcardEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 要素卡证OCR
        /// Summary: 要素卡证OCR</para>
        /// </description>
        public async Task<RecognizeOcrIndividualcardResponse> RecognizeOcrIndividualcardAsync(RecognizeOcrIndividualcardRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await RecognizeOcrIndividualcardExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 要素卡证OCR
        /// Summary: 要素卡证OCR</para>
        /// </description>
        public RecognizeOcrIndividualcardResponse RecognizeOcrIndividualcardEx(RecognizeOcrIndividualcardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.ocr.individualcard.recognize",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    RecognizeOcrIndividualcardResponse recognizeOcrIndividualcardResponse = new RecognizeOcrIndividualcardResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return recognizeOcrIndividualcardResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<RecognizeOcrIndividualcardResponse>(DoRequest("1.0", "di.realperson.ocr.individualcard.recognize", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 要素卡证OCR
        /// Summary: 要素卡证OCR</para>
        /// </description>
        public async Task<RecognizeOcrIndividualcardResponse> RecognizeOcrIndividualcardExAsync(RecognizeOcrIndividualcardRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.ocr.individualcard.recognize",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    RecognizeOcrIndividualcardResponse recognizeOcrIndividualcardResponse = new RecognizeOcrIndividualcardResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return recognizeOcrIndividualcardResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<RecognizeOcrIndividualcardResponse>(await DoRequestAsync("1.0", "di.realperson.ocr.individualcard.recognize", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人四要素认证
        /// Summary: 个人四要素认证</para>
        /// </description>
        public CheckIdcardFourmetaResponse CheckIdcardFourmeta(CheckIdcardFourmetaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CheckIdcardFourmetaEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人四要素认证
        /// Summary: 个人四要素认证</para>
        /// </description>
        public async Task<CheckIdcardFourmetaResponse> CheckIdcardFourmetaAsync(CheckIdcardFourmetaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CheckIdcardFourmetaExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人四要素认证
        /// Summary: 个人四要素认证</para>
        /// </description>
        public CheckIdcardFourmetaResponse CheckIdcardFourmetaEx(CheckIdcardFourmetaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckIdcardFourmetaResponse>(DoRequest("1.0", "di.realperson.idcard.fourmeta.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人四要素认证
        /// Summary: 个人四要素认证</para>
        /// </description>
        public async Task<CheckIdcardFourmetaResponse> CheckIdcardFourmetaExAsync(CheckIdcardFourmetaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CheckIdcardFourmetaResponse>(await DoRequestAsync("1.0", "di.realperson.idcard.fourmeta.check", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车辆资产验证详版
        /// Summary: 车辆资产验证详版</para>
        /// </description>
        public QueryCarinfoDetailResponse QueryCarinfoDetail(QueryCarinfoDetailRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCarinfoDetailEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车辆资产验证详版
        /// Summary: 车辆资产验证详版</para>
        /// </description>
        public async Task<QueryCarinfoDetailResponse> QueryCarinfoDetailAsync(QueryCarinfoDetailRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCarinfoDetailExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车辆资产验证详版
        /// Summary: 车辆资产验证详版</para>
        /// </description>
        public QueryCarinfoDetailResponse QueryCarinfoDetailEx(QueryCarinfoDetailRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCarinfoDetailResponse>(DoRequest("1.0", "di.realperson.carinfo.detail.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车辆资产验证详版
        /// Summary: 车辆资产验证详版</para>
        /// </description>
        public async Task<QueryCarinfoDetailResponse> QueryCarinfoDetailExAsync(QueryCarinfoDetailRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCarinfoDetailResponse>(await DoRequestAsync("1.0", "di.realperson.carinfo.detail.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车辆资产验证简版
        /// Summary: 车辆资产验证简版</para>
        /// </description>
        public QueryCarinfoBriefResponse QueryCarinfoBrief(QueryCarinfoBriefRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCarinfoBriefEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车辆资产验证简版
        /// Summary: 车辆资产验证简版</para>
        /// </description>
        public async Task<QueryCarinfoBriefResponse> QueryCarinfoBriefAsync(QueryCarinfoBriefRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCarinfoBriefExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车辆资产验证简版
        /// Summary: 车辆资产验证简版</para>
        /// </description>
        public QueryCarinfoBriefResponse QueryCarinfoBriefEx(QueryCarinfoBriefRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCarinfoBriefResponse>(DoRequest("1.0", "di.realperson.carinfo.brief.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 车辆资产验证简版
        /// Summary: 车辆资产验证简版</para>
        /// </description>
        public async Task<QueryCarinfoBriefResponse> QueryCarinfoBriefExAsync(QueryCarinfoBriefRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCarinfoBriefResponse>(await DoRequestAsync("1.0", "di.realperson.carinfo.brief.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣预绑定
        /// Summary: 银行卡代扣预绑定</para>
        /// </description>
        public BindCutpaymentPreResponse BindCutpaymentPre(BindCutpaymentPreRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return BindCutpaymentPreEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣预绑定
        /// Summary: 银行卡代扣预绑定</para>
        /// </description>
        public async Task<BindCutpaymentPreResponse> BindCutpaymentPreAsync(BindCutpaymentPreRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await BindCutpaymentPreExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣预绑定
        /// Summary: 银行卡代扣预绑定</para>
        /// </description>
        public BindCutpaymentPreResponse BindCutpaymentPreEx(BindCutpaymentPreRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<BindCutpaymentPreResponse>(DoRequest("1.0", "di.realperson.cutpayment.pre.bind", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣预绑定
        /// Summary: 银行卡代扣预绑定</para>
        /// </description>
        public async Task<BindCutpaymentPreResponse> BindCutpaymentPreExAsync(BindCutpaymentPreRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<BindCutpaymentPreResponse>(await DoRequestAsync("1.0", "di.realperson.cutpayment.pre.bind", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣绑卡签约
        /// Summary: 银行卡代扣绑卡签约</para>
        /// </description>
        public BindCutpaymentSignResponse BindCutpaymentSign(BindCutpaymentSignRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return BindCutpaymentSignEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣绑卡签约
        /// Summary: 银行卡代扣绑卡签约</para>
        /// </description>
        public async Task<BindCutpaymentSignResponse> BindCutpaymentSignAsync(BindCutpaymentSignRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await BindCutpaymentSignExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣绑卡签约
        /// Summary: 银行卡代扣绑卡签约</para>
        /// </description>
        public BindCutpaymentSignResponse BindCutpaymentSignEx(BindCutpaymentSignRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<BindCutpaymentSignResponse>(DoRequest("1.0", "di.realperson.cutpayment.sign.bind", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣绑卡签约
        /// Summary: 银行卡代扣绑卡签约</para>
        /// </description>
        public async Task<BindCutpaymentSignResponse> BindCutpaymentSignExAsync(BindCutpaymentSignRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<BindCutpaymentSignResponse>(await DoRequestAsync("1.0", "di.realperson.cutpayment.sign.bind", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣解绑
        /// Summary: 银行卡代扣解绑</para>
        /// </description>
        public UnbindCutpaymentSignResponse UnbindCutpaymentSign(UnbindCutpaymentSignRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return UnbindCutpaymentSignEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣解绑
        /// Summary: 银行卡代扣解绑</para>
        /// </description>
        public async Task<UnbindCutpaymentSignResponse> UnbindCutpaymentSignAsync(UnbindCutpaymentSignRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await UnbindCutpaymentSignExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣解绑
        /// Summary: 银行卡代扣解绑</para>
        /// </description>
        public UnbindCutpaymentSignResponse UnbindCutpaymentSignEx(UnbindCutpaymentSignRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<UnbindCutpaymentSignResponse>(DoRequest("1.0", "di.realperson.cutpayment.sign.unbind", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣解绑
        /// Summary: 银行卡代扣解绑</para>
        /// </description>
        public async Task<UnbindCutpaymentSignResponse> UnbindCutpaymentSignExAsync(UnbindCutpaymentSignRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<UnbindCutpaymentSignResponse>(await DoRequestAsync("1.0", "di.realperson.cutpayment.sign.unbind", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣绑定结果查询
        /// Summary: 银行卡代扣绑定结果查询</para>
        /// </description>
        public QueryCutpaymentBindResponse QueryCutpaymentBind(QueryCutpaymentBindRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCutpaymentBindEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣绑定结果查询
        /// Summary: 银行卡代扣绑定结果查询</para>
        /// </description>
        public async Task<QueryCutpaymentBindResponse> QueryCutpaymentBindAsync(QueryCutpaymentBindRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCutpaymentBindExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣绑定结果查询
        /// Summary: 银行卡代扣绑定结果查询</para>
        /// </description>
        public QueryCutpaymentBindResponse QueryCutpaymentBindEx(QueryCutpaymentBindRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentBindResponse>(DoRequest("1.0", "di.realperson.cutpayment.bind.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣绑定结果查询
        /// Summary: 银行卡代扣绑定结果查询</para>
        /// </description>
        public async Task<QueryCutpaymentBindResponse> QueryCutpaymentBindExAsync(QueryCutpaymentBindRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentBindResponse>(await DoRequestAsync("1.0", "di.realperson.cutpayment.bind.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣支付分账扣款
        /// Summary: 银行卡代扣支付分账扣款</para>
        /// </description>
        public ApplyCutpaymentPaymentResponse ApplyCutpaymentPayment(ApplyCutpaymentPaymentRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ApplyCutpaymentPaymentEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣支付分账扣款
        /// Summary: 银行卡代扣支付分账扣款</para>
        /// </description>
        public async Task<ApplyCutpaymentPaymentResponse> ApplyCutpaymentPaymentAsync(ApplyCutpaymentPaymentRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ApplyCutpaymentPaymentExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣支付分账扣款
        /// Summary: 银行卡代扣支付分账扣款</para>
        /// </description>
        public ApplyCutpaymentPaymentResponse ApplyCutpaymentPaymentEx(ApplyCutpaymentPaymentRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyCutpaymentPaymentResponse>(DoRequest("1.0", "di.realperson.cutpayment.payment.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣支付分账扣款
        /// Summary: 银行卡代扣支付分账扣款</para>
        /// </description>
        public async Task<ApplyCutpaymentPaymentResponse> ApplyCutpaymentPaymentExAsync(ApplyCutpaymentPaymentRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyCutpaymentPaymentResponse>(await DoRequestAsync("1.0", "di.realperson.cutpayment.payment.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣支付分账查询
        /// Summary: 银行卡代扣支付分账查询</para>
        /// </description>
        public QueryCutpaymentPaymentResponse QueryCutpaymentPayment(QueryCutpaymentPaymentRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCutpaymentPaymentEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣支付分账查询
        /// Summary: 银行卡代扣支付分账查询</para>
        /// </description>
        public async Task<QueryCutpaymentPaymentResponse> QueryCutpaymentPaymentAsync(QueryCutpaymentPaymentRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCutpaymentPaymentExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣支付分账查询
        /// Summary: 银行卡代扣支付分账查询</para>
        /// </description>
        public QueryCutpaymentPaymentResponse QueryCutpaymentPaymentEx(QueryCutpaymentPaymentRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentPaymentResponse>(DoRequest("1.0", "di.realperson.cutpayment.payment.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣支付分账查询
        /// Summary: 银行卡代扣支付分账查询</para>
        /// </description>
        public async Task<QueryCutpaymentPaymentResponse> QueryCutpaymentPaymentExAsync(QueryCutpaymentPaymentRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentPaymentResponse>(await DoRequestAsync("1.0", "di.realperson.cutpayment.payment.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣退款申请
        /// Summary: 银行卡代扣退款申请</para>
        /// </description>
        public ApplyCutpaymentRefundResponse ApplyCutpaymentRefund(ApplyCutpaymentRefundRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ApplyCutpaymentRefundEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣退款申请
        /// Summary: 银行卡代扣退款申请</para>
        /// </description>
        public async Task<ApplyCutpaymentRefundResponse> ApplyCutpaymentRefundAsync(ApplyCutpaymentRefundRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ApplyCutpaymentRefundExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣退款申请
        /// Summary: 银行卡代扣退款申请</para>
        /// </description>
        public ApplyCutpaymentRefundResponse ApplyCutpaymentRefundEx(ApplyCutpaymentRefundRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyCutpaymentRefundResponse>(DoRequest("1.0", "di.realperson.cutpayment.refund.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣退款申请
        /// Summary: 银行卡代扣退款申请</para>
        /// </description>
        public async Task<ApplyCutpaymentRefundResponse> ApplyCutpaymentRefundExAsync(ApplyCutpaymentRefundRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyCutpaymentRefundResponse>(await DoRequestAsync("1.0", "di.realperson.cutpayment.refund.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣退款查询
        /// Summary: 银行卡代扣退款查询</para>
        /// </description>
        public QueryCutpaymentRefundResponse QueryCutpaymentRefund(QueryCutpaymentRefundRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCutpaymentRefundEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣退款查询
        /// Summary: 银行卡代扣退款查询</para>
        /// </description>
        public async Task<QueryCutpaymentRefundResponse> QueryCutpaymentRefundAsync(QueryCutpaymentRefundRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCutpaymentRefundExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣退款查询
        /// Summary: 银行卡代扣退款查询</para>
        /// </description>
        public QueryCutpaymentRefundResponse QueryCutpaymentRefundEx(QueryCutpaymentRefundRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentRefundResponse>(DoRequest("1.0", "di.realperson.cutpayment.refund.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣退款查询
        /// Summary: 银行卡代扣退款查询</para>
        /// </description>
        public async Task<QueryCutpaymentRefundResponse> QueryCutpaymentRefundExAsync(QueryCutpaymentRefundRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentRefundResponse>(await DoRequestAsync("1.0", "di.realperson.cutpayment.refund.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣对账
        /// Summary: 银行卡代扣对账</para>
        /// </description>
        public QueryCutpaymentStatementResponse QueryCutpaymentStatement(QueryCutpaymentStatementRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCutpaymentStatementEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣对账
        /// Summary: 银行卡代扣对账</para>
        /// </description>
        public async Task<QueryCutpaymentStatementResponse> QueryCutpaymentStatementAsync(QueryCutpaymentStatementRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCutpaymentStatementExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣对账
        /// Summary: 银行卡代扣对账</para>
        /// </description>
        public QueryCutpaymentStatementResponse QueryCutpaymentStatementEx(QueryCutpaymentStatementRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentStatementResponse>(DoRequest("1.0", "di.realperson.cutpayment.statement.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣对账
        /// Summary: 银行卡代扣对账</para>
        /// </description>
        public async Task<QueryCutpaymentStatementResponse> QueryCutpaymentStatementExAsync(QueryCutpaymentStatementRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentStatementResponse>(await DoRequestAsync("1.0", "di.realperson.cutpayment.statement.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 人像、证件号、姓名比对接口
        /// Summary: 人像、证件号、姓名比对</para>
        /// </description>
        public ExecFaceThreemetaResponse ExecFaceThreemeta(ExecFaceThreemetaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ExecFaceThreemetaEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 人像、证件号、姓名比对接口
        /// Summary: 人像、证件号、姓名比对</para>
        /// </description>
        public async Task<ExecFaceThreemetaResponse> ExecFaceThreemetaAsync(ExecFaceThreemetaRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ExecFaceThreemetaExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 人像、证件号、姓名比对接口
        /// Summary: 人像、证件号、姓名比对</para>
        /// </description>
        public ExecFaceThreemetaResponse ExecFaceThreemetaEx(ExecFaceThreemetaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecFaceThreemetaResponse>(DoRequest("1.0", "di.realperson.face.threemeta.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 人像、证件号、姓名比对接口
        /// Summary: 人像、证件号、姓名比对</para>
        /// </description>
        public async Task<ExecFaceThreemetaResponse> ExecFaceThreemetaExAsync(ExecFaceThreemetaRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ExecFaceThreemetaResponse>(await DoRequestAsync("1.0", "di.realperson.face.threemeta.exec", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户资产验证-车辆资产验证旗舰版
        /// Summary: 用户资产验证-车辆资产验证旗舰版</para>
        /// </description>
        public QueryCarinfoUltimateResponse QueryCarinfoUltimate(QueryCarinfoUltimateRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCarinfoUltimateEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户资产验证-车辆资产验证旗舰版
        /// Summary: 用户资产验证-车辆资产验证旗舰版</para>
        /// </description>
        public async Task<QueryCarinfoUltimateResponse> QueryCarinfoUltimateAsync(QueryCarinfoUltimateRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCarinfoUltimateExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户资产验证-车辆资产验证旗舰版
        /// Summary: 用户资产验证-车辆资产验证旗舰版</para>
        /// </description>
        public QueryCarinfoUltimateResponse QueryCarinfoUltimateEx(QueryCarinfoUltimateRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCarinfoUltimateResponse>(DoRequest("1.0", "di.realperson.carinfo.ultimate.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户资产验证-车辆资产验证旗舰版
        /// Summary: 用户资产验证-车辆资产验证旗舰版</para>
        /// </description>
        public async Task<QueryCarinfoUltimateResponse> QueryCarinfoUltimateExAsync(QueryCarinfoUltimateRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCarinfoUltimateResponse>(await DoRequestAsync("1.0", "di.realperson.carinfo.ultimate.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户资产验证-车辆资产验证增强版
        /// Summary: 用户资产验证-车辆资产验证增强版</para>
        /// </description>
        public QueryCarinfoPlusResponse QueryCarinfoPlus(QueryCarinfoPlusRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCarinfoPlusEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户资产验证-车辆资产验证增强版
        /// Summary: 用户资产验证-车辆资产验证增强版</para>
        /// </description>
        public async Task<QueryCarinfoPlusResponse> QueryCarinfoPlusAsync(QueryCarinfoPlusRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCarinfoPlusExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户资产验证-车辆资产验证增强版
        /// Summary: 用户资产验证-车辆资产验证增强版</para>
        /// </description>
        public QueryCarinfoPlusResponse QueryCarinfoPlusEx(QueryCarinfoPlusRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCarinfoPlusResponse>(DoRequest("1.0", "di.realperson.carinfo.plus.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户资产验证-车辆资产验证增强版
        /// Summary: 用户资产验证-车辆资产验证增强版</para>
        /// </description>
        public async Task<QueryCarinfoPlusResponse> QueryCarinfoPlusExAsync(QueryCarinfoPlusRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCarinfoPlusResponse>(await DoRequestAsync("1.0", "di.realperson.carinfo.plus.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户开户
        /// Summary: 银行卡代扣二级租户开户</para>
        /// </description>
        public OpenCutpaymentsubAccountResponse OpenCutpaymentsubAccount(OpenCutpaymentsubAccountRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return OpenCutpaymentsubAccountEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户开户
        /// Summary: 银行卡代扣二级租户开户</para>
        /// </description>
        public async Task<OpenCutpaymentsubAccountResponse> OpenCutpaymentsubAccountAsync(OpenCutpaymentsubAccountRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await OpenCutpaymentsubAccountExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户开户
        /// Summary: 银行卡代扣二级租户开户</para>
        /// </description>
        public OpenCutpaymentsubAccountResponse OpenCutpaymentsubAccountEx(OpenCutpaymentsubAccountRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<OpenCutpaymentsubAccountResponse>(DoRequest("1.0", "di.realperson.cutpaymentsub.account.open", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户开户
        /// Summary: 银行卡代扣二级租户开户</para>
        /// </description>
        public async Task<OpenCutpaymentsubAccountResponse> OpenCutpaymentsubAccountExAsync(OpenCutpaymentsubAccountRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<OpenCutpaymentsubAccountResponse>(await DoRequestAsync("1.0", "di.realperson.cutpaymentsub.account.open", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询开户状态
        /// Summary: 银行卡代扣二级租户查询开户状态</para>
        /// </description>
        public QueryCutpaymentsubAccountResponse QueryCutpaymentsubAccount(QueryCutpaymentsubAccountRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCutpaymentsubAccountEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询开户状态
        /// Summary: 银行卡代扣二级租户查询开户状态</para>
        /// </description>
        public async Task<QueryCutpaymentsubAccountResponse> QueryCutpaymentsubAccountAsync(QueryCutpaymentsubAccountRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCutpaymentsubAccountExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询开户状态
        /// Summary: 银行卡代扣二级租户查询开户状态</para>
        /// </description>
        public QueryCutpaymentsubAccountResponse QueryCutpaymentsubAccountEx(QueryCutpaymentsubAccountRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentsubAccountResponse>(DoRequest("1.0", "di.realperson.cutpaymentsub.account.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询开户状态
        /// Summary: 银行卡代扣二级租户查询开户状态</para>
        /// </description>
        public async Task<QueryCutpaymentsubAccountResponse> QueryCutpaymentsubAccountExAsync(QueryCutpaymentsubAccountRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentsubAccountResponse>(await DoRequestAsync("1.0", "di.realperson.cutpaymentsub.account.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户分账
        /// Summary: 银行卡代扣二级租户分账</para>
        /// </description>
        public TransferCutpaymentsubRevenueResponse TransferCutpaymentsubRevenue(TransferCutpaymentsubRevenueRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return TransferCutpaymentsubRevenueEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户分账
        /// Summary: 银行卡代扣二级租户分账</para>
        /// </description>
        public async Task<TransferCutpaymentsubRevenueResponse> TransferCutpaymentsubRevenueAsync(TransferCutpaymentsubRevenueRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await TransferCutpaymentsubRevenueExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户分账
        /// Summary: 银行卡代扣二级租户分账</para>
        /// </description>
        public TransferCutpaymentsubRevenueResponse TransferCutpaymentsubRevenueEx(TransferCutpaymentsubRevenueRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<TransferCutpaymentsubRevenueResponse>(DoRequest("1.0", "di.realperson.cutpaymentsub.revenue.transfer", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户分账
        /// Summary: 银行卡代扣二级租户分账</para>
        /// </description>
        public async Task<TransferCutpaymentsubRevenueResponse> TransferCutpaymentsubRevenueExAsync(TransferCutpaymentsubRevenueRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<TransferCutpaymentsubRevenueResponse>(await DoRequestAsync("1.0", "di.realperson.cutpaymentsub.revenue.transfer", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询分账
        /// Summary: 银行卡代扣二级租户查询分账</para>
        /// </description>
        public QueryCutpaymentsubRevenueResponse QueryCutpaymentsubRevenue(QueryCutpaymentsubRevenueRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCutpaymentsubRevenueEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询分账
        /// Summary: 银行卡代扣二级租户查询分账</para>
        /// </description>
        public async Task<QueryCutpaymentsubRevenueResponse> QueryCutpaymentsubRevenueAsync(QueryCutpaymentsubRevenueRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCutpaymentsubRevenueExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询分账
        /// Summary: 银行卡代扣二级租户查询分账</para>
        /// </description>
        public QueryCutpaymentsubRevenueResponse QueryCutpaymentsubRevenueEx(QueryCutpaymentsubRevenueRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentsubRevenueResponse>(DoRequest("1.0", "di.realperson.cutpaymentsub.revenue.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询分账
        /// Summary: 银行卡代扣二级租户查询分账</para>
        /// </description>
        public async Task<QueryCutpaymentsubRevenueResponse> QueryCutpaymentsubRevenueExAsync(QueryCutpaymentsubRevenueRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentsubRevenueResponse>(await DoRequestAsync("1.0", "di.realperson.cutpaymentsub.revenue.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户提现
        /// Summary: 银行卡代扣二级租户提现</para>
        /// </description>
        public CaptureCutpaymentsubWithdrawalResponse CaptureCutpaymentsubWithdrawal(CaptureCutpaymentsubWithdrawalRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return CaptureCutpaymentsubWithdrawalEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户提现
        /// Summary: 银行卡代扣二级租户提现</para>
        /// </description>
        public async Task<CaptureCutpaymentsubWithdrawalResponse> CaptureCutpaymentsubWithdrawalAsync(CaptureCutpaymentsubWithdrawalRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await CaptureCutpaymentsubWithdrawalExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户提现
        /// Summary: 银行卡代扣二级租户提现</para>
        /// </description>
        public CaptureCutpaymentsubWithdrawalResponse CaptureCutpaymentsubWithdrawalEx(CaptureCutpaymentsubWithdrawalRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CaptureCutpaymentsubWithdrawalResponse>(DoRequest("1.0", "di.realperson.cutpaymentsub.withdrawal.capture", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户提现
        /// Summary: 银行卡代扣二级租户提现</para>
        /// </description>
        public async Task<CaptureCutpaymentsubWithdrawalResponse> CaptureCutpaymentsubWithdrawalExAsync(CaptureCutpaymentsubWithdrawalRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<CaptureCutpaymentsubWithdrawalResponse>(await DoRequestAsync("1.0", "di.realperson.cutpaymentsub.withdrawal.capture", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户提现查询
        /// Summary: 银行卡代扣二级租户提现查询</para>
        /// </description>
        public QueryCutpaymentsubWithdrawalResponse QueryCutpaymentsubWithdrawal(QueryCutpaymentsubWithdrawalRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCutpaymentsubWithdrawalEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户提现查询
        /// Summary: 银行卡代扣二级租户提现查询</para>
        /// </description>
        public async Task<QueryCutpaymentsubWithdrawalResponse> QueryCutpaymentsubWithdrawalAsync(QueryCutpaymentsubWithdrawalRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCutpaymentsubWithdrawalExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户提现查询
        /// Summary: 银行卡代扣二级租户提现查询</para>
        /// </description>
        public QueryCutpaymentsubWithdrawalResponse QueryCutpaymentsubWithdrawalEx(QueryCutpaymentsubWithdrawalRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentsubWithdrawalResponse>(DoRequest("1.0", "di.realperson.cutpaymentsub.withdrawal.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户提现查询
        /// Summary: 银行卡代扣二级租户提现查询</para>
        /// </description>
        public async Task<QueryCutpaymentsubWithdrawalResponse> QueryCutpaymentsubWithdrawalExAsync(QueryCutpaymentsubWithdrawalRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentsubWithdrawalResponse>(await DoRequestAsync("1.0", "di.realperson.cutpaymentsub.withdrawal.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询余额
        /// Summary: 银行卡代扣二级租户查询余额</para>
        /// </description>
        public QueryCutpaymentsubBalanceResponse QueryCutpaymentsubBalance(QueryCutpaymentsubBalanceRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCutpaymentsubBalanceEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询余额
        /// Summary: 银行卡代扣二级租户查询余额</para>
        /// </description>
        public async Task<QueryCutpaymentsubBalanceResponse> QueryCutpaymentsubBalanceAsync(QueryCutpaymentsubBalanceRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCutpaymentsubBalanceExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询余额
        /// Summary: 银行卡代扣二级租户查询余额</para>
        /// </description>
        public QueryCutpaymentsubBalanceResponse QueryCutpaymentsubBalanceEx(QueryCutpaymentsubBalanceRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentsubBalanceResponse>(DoRequest("1.0", "di.realperson.cutpaymentsub.balance.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询余额
        /// Summary: 银行卡代扣二级租户查询余额</para>
        /// </description>
        public async Task<QueryCutpaymentsubBalanceResponse> QueryCutpaymentsubBalanceExAsync(QueryCutpaymentsubBalanceRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentsubBalanceResponse>(await DoRequestAsync("1.0", "di.realperson.cutpaymentsub.balance.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询收支明细
        /// Summary: 银行卡代扣二级租户查询收支明细</para>
        /// </description>
        public QueryCutpaymentsubTransactionResponse QueryCutpaymentsubTransaction(QueryCutpaymentsubTransactionRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCutpaymentsubTransactionEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询收支明细
        /// Summary: 银行卡代扣二级租户查询收支明细</para>
        /// </description>
        public async Task<QueryCutpaymentsubTransactionResponse> QueryCutpaymentsubTransactionAsync(QueryCutpaymentsubTransactionRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCutpaymentsubTransactionExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询收支明细
        /// Summary: 银行卡代扣二级租户查询收支明细</para>
        /// </description>
        public QueryCutpaymentsubTransactionResponse QueryCutpaymentsubTransactionEx(QueryCutpaymentsubTransactionRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentsubTransactionResponse>(DoRequest("1.0", "di.realperson.cutpaymentsub.transaction.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣二级租户查询收支明细
        /// Summary: 银行卡代扣二级租户查询收支明细</para>
        /// </description>
        public async Task<QueryCutpaymentsubTransactionResponse> QueryCutpaymentsubTransactionExAsync(QueryCutpaymentsubTransactionRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentsubTransactionResponse>(await DoRequestAsync("1.0", "di.realperson.cutpaymentsub.transaction.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 提供私有化刷脸的风险咨询
        /// Summary: 人脸风险咨询服务</para>
        /// </description>
        public QueryRiskServerResponse QueryRiskServer(QueryRiskServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryRiskServerEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 提供私有化刷脸的风险咨询
        /// Summary: 人脸风险咨询服务</para>
        /// </description>
        public async Task<QueryRiskServerResponse> QueryRiskServerAsync(QueryRiskServerRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryRiskServerExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 提供私有化刷脸的风险咨询
        /// Summary: 人脸风险咨询服务</para>
        /// </description>
        public QueryRiskServerResponse QueryRiskServerEx(QueryRiskServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.risk.server.query",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    QueryRiskServerResponse queryRiskServerResponse = new QueryRiskServerResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return queryRiskServerResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryRiskServerResponse>(DoRequest("1.0", "di.realperson.risk.server.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 提供私有化刷脸的风险咨询
        /// Summary: 人脸风险咨询服务</para>
        /// </description>
        public async Task<QueryRiskServerResponse> QueryRiskServerExAsync(QueryRiskServerRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.risk.server.query",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    QueryRiskServerResponse queryRiskServerResponse = new QueryRiskServerResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return queryRiskServerResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryRiskServerResponse>(await DoRequestAsync("1.0", "di.realperson.risk.server.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户资产验证
        /// Summary: 用户资产验证</para>
        /// </description>
        public QueryUserAssetResponse QueryUserAsset(QueryUserAssetRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryUserAssetEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户资产验证
        /// Summary: 用户资产验证</para>
        /// </description>
        public async Task<QueryUserAssetResponse> QueryUserAssetAsync(QueryUserAssetRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryUserAssetExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户资产验证
        /// Summary: 用户资产验证</para>
        /// </description>
        public QueryUserAssetResponse QueryUserAssetEx(QueryUserAssetRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryUserAssetResponse>(DoRequest("1.0", "di.realperson.user.asset.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户资产验证
        /// Summary: 用户资产验证</para>
        /// </description>
        public async Task<QueryUserAssetResponse> QueryUserAssetExAsync(QueryUserAssetRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryUserAssetResponse>(await DoRequestAsync("1.0", "di.realperson.user.asset.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 文件上传接口
        /// Summary: 文件上传接口</para>
        /// </description>
        public UploadFileResponse UploadFile(UploadFileRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return UploadFileEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 文件上传接口
        /// Summary: 文件上传接口</para>
        /// </description>
        public async Task<UploadFileResponse> UploadFileAsync(UploadFileRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await UploadFileExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 文件上传接口
        /// Summary: 文件上传接口</para>
        /// </description>
        public UploadFileResponse UploadFileEx(UploadFileRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.file.upload",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = CreateAntcloudGatewayxFileUploadEx(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    UploadFileResponse uploadFileResponse = new UploadFileResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return uploadFileResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<UploadFileResponse>(DoRequest("1.0", "di.realperson.file.upload", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 文件上传接口
        /// Summary: 文件上传接口</para>
        /// </description>
        public async Task<UploadFileResponse> UploadFileExAsync(UploadFileRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            if (!AlibabaCloud.TeaUtil.Common.IsUnset(request.FileObject))
            {
                CreateAntcloudGatewayxFileUploadRequest uploadReq = new CreateAntcloudGatewayxFileUploadRequest
                {
                    AuthToken = request.AuthToken,
                    ApiCode = "di.realperson.file.upload",
                    FileName = request.FileObjectName,
                };
                CreateAntcloudGatewayxFileUploadResponse uploadResp = await CreateAntcloudGatewayxFileUploadExAsync(uploadReq, headers, runtime);
                if (!AntChain.AlipayUtil.AntchainUtils.IsSuccess(uploadResp.ResultCode, "ok"))
                {
                    UploadFileResponse uploadFileResponse = new UploadFileResponse
                    {
                        ReqMsgId = uploadResp.ReqMsgId,
                        ResultCode = uploadResp.ResultCode,
                        ResultMsg = uploadResp.ResultMsg,
                    };
                    return uploadFileResponse;
                }
                Dictionary<string, string> uploadHeaders = AntChain.AlipayUtil.AntchainUtils.ParseUploadHeaders(uploadResp.UploadHeaders);
                AntChain.AlipayUtil.AntchainUtils.PutObject(request.FileObject, uploadHeaders, uploadResp.UploadUrl);
                request.FileId = uploadResp.FileId;
                request.FileObject = null;
            }
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<UploadFileResponse>(await DoRequestAsync("1.0", "di.realperson.file.upload", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户身份核验
        /// Summary: 用户身份核验</para>
        /// </description>
        public QueryRiderQualificationResponse QueryRiderQualification(QueryRiderQualificationRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryRiderQualificationEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户身份核验
        /// Summary: 用户身份核验</para>
        /// </description>
        public async Task<QueryRiderQualificationResponse> QueryRiderQualificationAsync(QueryRiderQualificationRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryRiderQualificationExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户身份核验
        /// Summary: 用户身份核验</para>
        /// </description>
        public QueryRiderQualificationResponse QueryRiderQualificationEx(QueryRiderQualificationRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryRiderQualificationResponse>(DoRequest("1.0", "di.realperson.rider.qualification.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户身份核验
        /// Summary: 用户身份核验</para>
        /// </description>
        public async Task<QueryRiderQualificationResponse> QueryRiderQualificationExAsync(QueryRiderQualificationRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryRiderQualificationResponse>(await DoRequestAsync("1.0", "di.realperson.rider.qualification.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户车辆资产验证
        /// Summary: 用户车辆资产验证</para>
        /// </description>
        public VerificationUserVehicleResponse VerificationUserVehicle(VerificationUserVehicleRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return VerificationUserVehicleEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户车辆资产验证
        /// Summary: 用户车辆资产验证</para>
        /// </description>
        public async Task<VerificationUserVehicleResponse> VerificationUserVehicleAsync(VerificationUserVehicleRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await VerificationUserVehicleExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户车辆资产验证
        /// Summary: 用户车辆资产验证</para>
        /// </description>
        public VerificationUserVehicleResponse VerificationUserVehicleEx(VerificationUserVehicleRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<VerificationUserVehicleResponse>(DoRequest("1.0", "di.realperson.user.vehicle.verification", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 用户车辆资产验证
        /// Summary: 用户车辆资产验证</para>
        /// </description>
        public async Task<VerificationUserVehicleResponse> VerificationUserVehicleExAsync(VerificationUserVehicleRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<VerificationUserVehicleResponse>(await DoRequestAsync("1.0", "di.realperson.user.vehicle.verification", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 运营商二次放号增强版扩展接口
        /// Summary: 运营商二次放号增强版扩展接口</para>
        /// </description>
        public QueryThreemetaPhonereuseproxResponse QueryThreemetaPhonereuseprox(QueryThreemetaPhonereuseproxRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryThreemetaPhonereuseproxEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 运营商二次放号增强版扩展接口
        /// Summary: 运营商二次放号增强版扩展接口</para>
        /// </description>
        public async Task<QueryThreemetaPhonereuseproxResponse> QueryThreemetaPhonereuseproxAsync(QueryThreemetaPhonereuseproxRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryThreemetaPhonereuseproxExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 运营商二次放号增强版扩展接口
        /// Summary: 运营商二次放号增强版扩展接口</para>
        /// </description>
        public QueryThreemetaPhonereuseproxResponse QueryThreemetaPhonereuseproxEx(QueryThreemetaPhonereuseproxRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryThreemetaPhonereuseproxResponse>(DoRequest("1.0", "di.realperson.threemeta.phonereuseprox.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 运营商二次放号增强版扩展接口
        /// Summary: 运营商二次放号增强版扩展接口</para>
        /// </description>
        public async Task<QueryThreemetaPhonereuseproxResponse> QueryThreemetaPhonereuseproxExAsync(QueryThreemetaPhonereuseproxRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryThreemetaPhonereuseproxResponse>(await DoRequestAsync("1.0", "di.realperson.threemeta.phonereuseprox.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 运营商二次放号扩展接口
        /// Summary: 运营商二次放号扩展接口</para>
        /// </description>
        public QueryThreemetaPhonereusexResponse QueryThreemetaPhonereusex(QueryThreemetaPhonereusexRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryThreemetaPhonereusexEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 运营商二次放号扩展接口
        /// Summary: 运营商二次放号扩展接口</para>
        /// </description>
        public async Task<QueryThreemetaPhonereusexResponse> QueryThreemetaPhonereusexAsync(QueryThreemetaPhonereusexRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryThreemetaPhonereusexExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 运营商二次放号扩展接口
        /// Summary: 运营商二次放号扩展接口</para>
        /// </description>
        public QueryThreemetaPhonereusexResponse QueryThreemetaPhonereusexEx(QueryThreemetaPhonereusexRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryThreemetaPhonereusexResponse>(DoRequest("1.0", "di.realperson.threemeta.phonereusex.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 运营商二次放号扩展接口
        /// Summary: 运营商二次放号扩展接口</para>
        /// </description>
        public async Task<QueryThreemetaPhonereusexResponse> QueryThreemetaPhonereusexExAsync(QueryThreemetaPhonereusexRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryThreemetaPhonereusexResponse>(await DoRequestAsync("1.0", "di.realperson.threemeta.phonereusex.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 分布式身份凭证查询VP接口
        /// Summary: 分布式身份凭证查询VP接口</para>
        /// </description>
        public QueryCredentialVpResponse QueryCredentialVp(QueryCredentialVpRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCredentialVpEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 分布式身份凭证查询VP接口
        /// Summary: 分布式身份凭证查询VP接口</para>
        /// </description>
        public async Task<QueryCredentialVpResponse> QueryCredentialVpAsync(QueryCredentialVpRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCredentialVpExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 分布式身份凭证查询VP接口
        /// Summary: 分布式身份凭证查询VP接口</para>
        /// </description>
        public QueryCredentialVpResponse QueryCredentialVpEx(QueryCredentialVpRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCredentialVpResponse>(DoRequest("1.0", "di.realperson.credential.vp.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 分布式身份凭证查询VP接口
        /// Summary: 分布式身份凭证查询VP接口</para>
        /// </description>
        public async Task<QueryCredentialVpResponse> QueryCredentialVpExAsync(QueryCredentialVpRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCredentialVpResponse>(await DoRequestAsync("1.0", "di.realperson.credential.vp.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人手机号归属地查询
        /// Summary: 个人手机号归属地查询</para>
        /// </description>
        public QueryMobileAttributionResponse QueryMobileAttribution(QueryMobileAttributionRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryMobileAttributionEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人手机号归属地查询
        /// Summary: 个人手机号归属地查询</para>
        /// </description>
        public async Task<QueryMobileAttributionResponse> QueryMobileAttributionAsync(QueryMobileAttributionRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryMobileAttributionExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人手机号归属地查询
        /// Summary: 个人手机号归属地查询</para>
        /// </description>
        public QueryMobileAttributionResponse QueryMobileAttributionEx(QueryMobileAttributionRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryMobileAttributionResponse>(DoRequest("1.0", "di.realperson.mobile.attribution.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人手机号归属地查询
        /// Summary: 个人手机号归属地查询</para>
        /// </description>
        public async Task<QueryMobileAttributionResponse> QueryMobileAttributionExAsync(QueryMobileAttributionRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryMobileAttributionResponse>(await DoRequestAsync("1.0", "di.realperson.mobile.attribution.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 意愿认证服务端初始化
        /// Summary: 意愿认证服务端初始化</para>
        /// </description>
        public InitServerWillauthResponse InitServerWillauth(InitServerWillauthRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return InitServerWillauthEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 意愿认证服务端初始化
        /// Summary: 意愿认证服务端初始化</para>
        /// </description>
        public async Task<InitServerWillauthResponse> InitServerWillauthAsync(InitServerWillauthRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await InitServerWillauthExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 意愿认证服务端初始化
        /// Summary: 意愿认证服务端初始化</para>
        /// </description>
        public InitServerWillauthResponse InitServerWillauthEx(InitServerWillauthRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<InitServerWillauthResponse>(DoRequest("1.0", "di.realperson.server.willauth.init", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 意愿认证服务端初始化
        /// Summary: 意愿认证服务端初始化</para>
        /// </description>
        public async Task<InitServerWillauthResponse> InitServerWillauthExAsync(InitServerWillauthRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<InitServerWillauthResponse>(await DoRequestAsync("1.0", "di.realperson.server.willauth.init", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 意愿认证服务端查询
        /// Summary: 意愿认证服务端查询</para>
        /// </description>
        public QueryServerWillauthResponse QueryServerWillauth(QueryServerWillauthRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryServerWillauthEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 意愿认证服务端查询
        /// Summary: 意愿认证服务端查询</para>
        /// </description>
        public async Task<QueryServerWillauthResponse> QueryServerWillauthAsync(QueryServerWillauthRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryServerWillauthExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 意愿认证服务端查询
        /// Summary: 意愿认证服务端查询</para>
        /// </description>
        public QueryServerWillauthResponse QueryServerWillauthEx(QueryServerWillauthRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryServerWillauthResponse>(DoRequest("1.0", "di.realperson.server.willauth.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 意愿认证服务端查询
        /// Summary: 意愿认证服务端查询</para>
        /// </description>
        public async Task<QueryServerWillauthResponse> QueryServerWillauthExAsync(QueryServerWillauthRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryServerWillauthResponse>(await DoRequestAsync("1.0", "di.realperson.server.willauth.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 意愿认证服务端材料查询
        /// Summary: 意愿认证服务端材料查询</para>
        /// </description>
        public QueryServerWillauthmaterialResponse QueryServerWillauthmaterial(QueryServerWillauthmaterialRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryServerWillauthmaterialEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 意愿认证服务端材料查询
        /// Summary: 意愿认证服务端材料查询</para>
        /// </description>
        public async Task<QueryServerWillauthmaterialResponse> QueryServerWillauthmaterialAsync(QueryServerWillauthmaterialRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryServerWillauthmaterialExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 意愿认证服务端材料查询
        /// Summary: 意愿认证服务端材料查询</para>
        /// </description>
        public QueryServerWillauthmaterialResponse QueryServerWillauthmaterialEx(QueryServerWillauthmaterialRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryServerWillauthmaterialResponse>(DoRequest("1.0", "di.realperson.server.willauthmaterial.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 意愿认证服务端材料查询
        /// Summary: 意愿认证服务端材料查询</para>
        /// </description>
        public async Task<QueryServerWillauthmaterialResponse> QueryServerWillauthmaterialExAsync(QueryServerWillauthmaterialRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryServerWillauthmaterialResponse>(await DoRequestAsync("1.0", "di.realperson.server.willauthmaterial.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 支付宝返照ASOP开通租户
        /// Summary: 支付宝返照ASOP开通租户</para>
        /// </description>
        public SyncFaceverifyAlipayResponse SyncFaceverifyAlipay(SyncFaceverifyAlipayRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return SyncFaceverifyAlipayEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 支付宝返照ASOP开通租户
        /// Summary: 支付宝返照ASOP开通租户</para>
        /// </description>
        public async Task<SyncFaceverifyAlipayResponse> SyncFaceverifyAlipayAsync(SyncFaceverifyAlipayRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await SyncFaceverifyAlipayExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 支付宝返照ASOP开通租户
        /// Summary: 支付宝返照ASOP开通租户</para>
        /// </description>
        public SyncFaceverifyAlipayResponse SyncFaceverifyAlipayEx(SyncFaceverifyAlipayRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<SyncFaceverifyAlipayResponse>(DoRequest("1.0", "di.realperson.faceverify.alipay.sync", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 支付宝返照ASOP开通租户
        /// Summary: 支付宝返照ASOP开通租户</para>
        /// </description>
        public async Task<SyncFaceverifyAlipayResponse> SyncFaceverifyAlipayExAsync(SyncFaceverifyAlipayRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<SyncFaceverifyAlipayResponse>(await DoRequestAsync("1.0", "di.realperson.faceverify.alipay.sync", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣一键绑卡签约
        /// Summary: 银行卡代扣一键绑卡签约</para>
        /// </description>
        public BindCutpaymentOneclickResponse BindCutpaymentOneclick(BindCutpaymentOneclickRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return BindCutpaymentOneclickEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣一键绑卡签约
        /// Summary: 银行卡代扣一键绑卡签约</para>
        /// </description>
        public async Task<BindCutpaymentOneclickResponse> BindCutpaymentOneclickAsync(BindCutpaymentOneclickRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await BindCutpaymentOneclickExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣一键绑卡签约
        /// Summary: 银行卡代扣一键绑卡签约</para>
        /// </description>
        public BindCutpaymentOneclickResponse BindCutpaymentOneclickEx(BindCutpaymentOneclickRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<BindCutpaymentOneclickResponse>(DoRequest("1.0", "di.realperson.cutpayment.oneclick.bind", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣一键绑卡签约
        /// Summary: 银行卡代扣一键绑卡签约</para>
        /// </description>
        public async Task<BindCutpaymentOneclickResponse> BindCutpaymentOneclickExAsync(BindCutpaymentOneclickRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<BindCutpaymentOneclickResponse>(await DoRequestAsync("1.0", "di.realperson.cutpayment.oneclick.bind", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣一键绑卡查询
        /// Summary: 银行卡代扣一键绑卡查询</para>
        /// </description>
        public QueryCutpaymentOneclickResponse QueryCutpaymentOneclick(QueryCutpaymentOneclickRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryCutpaymentOneclickEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣一键绑卡查询
        /// Summary: 银行卡代扣一键绑卡查询</para>
        /// </description>
        public async Task<QueryCutpaymentOneclickResponse> QueryCutpaymentOneclickAsync(QueryCutpaymentOneclickRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryCutpaymentOneclickExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣一键绑卡查询
        /// Summary: 银行卡代扣一键绑卡查询</para>
        /// </description>
        public QueryCutpaymentOneclickResponse QueryCutpaymentOneclickEx(QueryCutpaymentOneclickRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentOneclickResponse>(DoRequest("1.0", "di.realperson.cutpayment.oneclick.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 银行卡代扣一键绑卡查询
        /// Summary: 银行卡代扣一键绑卡查询</para>
        /// </description>
        public async Task<QueryCutpaymentOneclickResponse> QueryCutpaymentOneclickExAsync(QueryCutpaymentOneclickRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryCutpaymentOneclickResponse>(await DoRequestAsync("1.0", "di.realperson.cutpayment.oneclick.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 卡状态 y 标回流
        /// Summary: 卡状态 y 标回流</para>
        /// </description>
        public ApplyExtYdataResponse ApplyExtYdata(ApplyExtYdataRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return ApplyExtYdataEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 卡状态 y 标回流
        /// Summary: 卡状态 y 标回流</para>
        /// </description>
        public async Task<ApplyExtYdataResponse> ApplyExtYdataAsync(ApplyExtYdataRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await ApplyExtYdataExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 卡状态 y 标回流
        /// Summary: 卡状态 y 标回流</para>
        /// </description>
        public ApplyExtYdataResponse ApplyExtYdataEx(ApplyExtYdataRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyExtYdataResponse>(DoRequest("1.0", "di.realperson.ext.ydata.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 卡状态 y 标回流
        /// Summary: 卡状态 y 标回流</para>
        /// </description>
        public async Task<ApplyExtYdataResponse> ApplyExtYdataExAsync(ApplyExtYdataRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<ApplyExtYdataResponse>(await DoRequestAsync("1.0", "di.realperson.ext.ydata.apply", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人运营商二次放号专业版
        /// Summary: 个人运营商二次放号专业版</para>
        /// </description>
        public QueryThreemetaPhonereuseproResponse QueryThreemetaPhonereusepro(QueryThreemetaPhonereuseproRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return QueryThreemetaPhonereuseproEx(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人运营商二次放号专业版
        /// Summary: 个人运营商二次放号专业版</para>
        /// </description>
        public async Task<QueryThreemetaPhonereuseproResponse> QueryThreemetaPhonereuseproAsync(QueryThreemetaPhonereuseproRequest request)
        {
            AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime = new AlibabaCloud.TeaUtil.Models.RuntimeOptions();
            Dictionary<string, string> headers = new Dictionary<string, string>(){};
            return await QueryThreemetaPhonereuseproExAsync(request, headers, runtime);
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人运营商二次放号专业版
        /// Summary: 个人运营商二次放号专业版</para>
        /// </description>
        public QueryThreemetaPhonereuseproResponse QueryThreemetaPhonereuseproEx(QueryThreemetaPhonereuseproRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryThreemetaPhonereuseproResponse>(DoRequest("1.0", "di.realperson.threemeta.phonereusepro.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
        }

        /// <term><b>Description:</b></term>
        /// <description>
        /// <para>Description: 个人运营商二次放号专业版
        /// Summary: 个人运营商二次放号专业版</para>
        /// </description>
        public async Task<QueryThreemetaPhonereuseproResponse> QueryThreemetaPhonereuseproExAsync(QueryThreemetaPhonereuseproRequest request, Dictionary<string, string> headers, AlibabaCloud.TeaUtil.Models.RuntimeOptions runtime)
        {
            AlibabaCloud.TeaUtil.Common.ValidateModel(request);
            return TeaModel.ToObject<QueryThreemetaPhonereuseproResponse>(await DoRequestAsync("1.0", "di.realperson.threemeta.phonereusepro.query", "HTTPS", "POST", "/gateway.do", request.ToMap(), headers, runtime));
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
