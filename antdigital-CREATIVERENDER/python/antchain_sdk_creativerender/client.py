# -*- coding: utf-8 -*-
# This file is auto-generated, don't edit it. Thanks.
import time

from Tea.exceptions import TeaException, UnretryableException
from Tea.request import TeaRequest
from Tea.core import TeaCore
from antchain_alipay_util.antchain_utils import AntchainUtils
from typing import Dict

from antchain_sdk_creativerender import models as creativerender_models
from alibabacloud_tea_util.client import Client as UtilClient
from alibabacloud_tea_util import models as util_models
from alibabacloud_rpc_util.client import Client as RPCUtilClient


class Client:
    _endpoint: str = None
    _region_id: str = None
    _access_key_id: str = None
    _access_key_secret: str = None
    _protocol: str = None
    _user_agent: str = None
    _read_timeout: int = None
    _connect_timeout: int = None
    _http_proxy: str = None
    _https_proxy: str = None
    _socks_5proxy: str = None
    _socks_5net_work: str = None
    _no_proxy: str = None
    _max_idle_conns: int = None
    _security_token: str = None
    _max_idle_time_millis: int = None
    _keep_alive_duration_millis: int = None
    _max_requests: int = None
    _max_requests_per_host: int = None

    def __init__(
        self, 
        config: creativerender_models.Config,
    ):
        """
        Init client with Config
        @param config: config contains the necessary information to create a client
        """
        if UtilClient.is_unset(config):
            raise TeaException({
                'code': 'ParameterMissing',
                'message': "'config' can not be unset"
            })
        self._access_key_id = config.access_key_id
        self._access_key_secret = config.access_key_secret
        self._security_token = config.security_token
        self._endpoint = config.endpoint
        self._protocol = config.protocol
        self._user_agent = config.user_agent
        self._read_timeout = UtilClient.default_number(config.read_timeout, 20000)
        self._connect_timeout = UtilClient.default_number(config.connect_timeout, 20000)
        self._http_proxy = config.http_proxy
        self._https_proxy = config.https_proxy
        self._no_proxy = config.no_proxy
        self._socks_5proxy = config.socks_5proxy
        self._socks_5net_work = config.socks_5net_work
        self._max_idle_conns = UtilClient.default_number(config.max_idle_conns, 60000)
        self._max_idle_time_millis = UtilClient.default_number(config.max_idle_time_millis, 5)
        self._keep_alive_duration_millis = UtilClient.default_number(config.keep_alive_duration_millis, 5000)
        self._max_requests = UtilClient.default_number(config.max_requests, 100)
        self._max_requests_per_host = UtilClient.default_number(config.max_requests_per_host, 100)

    def do_request(
        self,
        version: str,
        action: str,
        protocol: str,
        method: str,
        pathname: str,
        request: dict,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dict:
        """
        Encapsulate the request and invoke the network
        @param action: api name
        @param protocol: http or https
        @param method: e.g. GET
        @param pathname: pathname of every api
        @param request: which contains request params
        @param runtime: which controls some details of call api, such as retry times
        @return: the response
        """
        runtime.validate()
        _runtime = {
            'timeouted': 'retry',
            'readTimeout': UtilClient.default_number(runtime.read_timeout, self._read_timeout),
            'connectTimeout': UtilClient.default_number(runtime.connect_timeout, self._connect_timeout),
            'httpProxy': UtilClient.default_string(runtime.http_proxy, self._http_proxy),
            'httpsProxy': UtilClient.default_string(runtime.https_proxy, self._https_proxy),
            'noProxy': UtilClient.default_string(runtime.no_proxy, self._no_proxy),
            'maxIdleConns': UtilClient.default_number(runtime.max_idle_conns, self._max_idle_conns),
            'maxIdleTimeMillis': self._max_idle_time_millis,
            'keepAliveDuration': self._keep_alive_duration_millis,
            'maxRequests': self._max_requests,
            'maxRequestsPerHost': self._max_requests_per_host,
            'retry': {
                'retryable': runtime.autoretry,
                'maxAttempts': UtilClient.default_number(runtime.max_attempts, 3)
            },
            'backoff': {
                'policy': UtilClient.default_string(runtime.backoff_policy, 'no'),
                'period': UtilClient.default_number(runtime.backoff_period, 1)
            },
            'ignoreSSL': runtime.ignore_ssl,
            # DataPart represents a structured blob.
        }
        _last_request = None
        _last_exception = None
        _now = time.time()
        _retry_times = 0
        while TeaCore.allow_retry(_runtime.get('retry'), _retry_times, _now):
            if _retry_times > 0:
                _backoff_time = TeaCore.get_backoff_time(_runtime.get('backoff'), _retry_times)
                if _backoff_time > 0:
                    TeaCore.sleep(_backoff_time)
            _retry_times = _retry_times + 1
            try:
                _request = TeaRequest()
                _request.protocol = UtilClient.default_string(self._protocol, protocol)
                _request.method = method
                _request.pathname = pathname
                _request.query = {
                    'method': action,
                    'version': version,
                    'sign_type': 'HmacSHA1',
                    'req_time': AntchainUtils.get_timestamp(),
                    'req_msg_id': AntchainUtils.get_nonce(),
                    'access_key': self._access_key_id,
                    'base_sdk_version': 'TeaSDK-2.0',
                    'sdk_version': '2.2.16',
                    '_prod_code': 'CREATIVERENDER',
                    '_prod_channel': 'default'
                }
                if not UtilClient.empty(self._security_token):
                    _request.query['security_token'] = self._security_token
                _request.headers = TeaCore.merge({
                    'host': UtilClient.default_string(self._endpoint, 'openapi.antchain.antgroup.com'),
                    'user-agent': UtilClient.get_user_agent(self._user_agent)
                }, headers)
                tmp = UtilClient.anyify_map_value(RPCUtilClient.query(request))
                _request.body = UtilClient.to_form_string(tmp)
                _request.headers['content-type'] = 'application/x-www-form-urlencoded'
                signed_param = TeaCore.merge(_request.query,
                    RPCUtilClient.query(request))
                _request.query['sign'] = AntchainUtils.get_signature(signed_param, self._access_key_secret)
                _last_request = _request
                _response = TeaCore.do_action(_request, _runtime)
                raw = UtilClient.read_as_string(_response.body)
                obj = UtilClient.parse_json(raw)
                res = UtilClient.assert_as_map(obj)
                resp = UtilClient.assert_as_map(res.get('response'))
                if AntchainUtils.has_error(raw, self._access_key_secret):
                    raise TeaException({
                        'message': resp.get('result_msg'),
                        'data': resp,
                        'code': resp.get('result_code')
                    })
                return resp
            except Exception as e:
                if TeaCore.is_retryable(e):
                    _last_exception = e
                    continue
                raise e
        raise UnretryableException(_last_request, _last_exception)

    async def do_request_async(
        self,
        version: str,
        action: str,
        protocol: str,
        method: str,
        pathname: str,
        request: dict,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dict:
        """
        Encapsulate the request and invoke the network
        @param action: api name
        @param protocol: http or https
        @param method: e.g. GET
        @param pathname: pathname of every api
        @param request: which contains request params
        @param runtime: which controls some details of call api, such as retry times
        @return: the response
        """
        runtime.validate()
        _runtime = {
            'timeouted': 'retry',
            'readTimeout': UtilClient.default_number(runtime.read_timeout, self._read_timeout),
            'connectTimeout': UtilClient.default_number(runtime.connect_timeout, self._connect_timeout),
            'httpProxy': UtilClient.default_string(runtime.http_proxy, self._http_proxy),
            'httpsProxy': UtilClient.default_string(runtime.https_proxy, self._https_proxy),
            'noProxy': UtilClient.default_string(runtime.no_proxy, self._no_proxy),
            'maxIdleConns': UtilClient.default_number(runtime.max_idle_conns, self._max_idle_conns),
            'maxIdleTimeMillis': self._max_idle_time_millis,
            'keepAliveDuration': self._keep_alive_duration_millis,
            'maxRequests': self._max_requests,
            'maxRequestsPerHost': self._max_requests_per_host,
            'retry': {
                'retryable': runtime.autoretry,
                'maxAttempts': UtilClient.default_number(runtime.max_attempts, 3)
            },
            'backoff': {
                'policy': UtilClient.default_string(runtime.backoff_policy, 'no'),
                'period': UtilClient.default_number(runtime.backoff_period, 1)
            },
            'ignoreSSL': runtime.ignore_ssl,
            # DataPart represents a structured blob.
        }
        _last_request = None
        _last_exception = None
        _now = time.time()
        _retry_times = 0
        while TeaCore.allow_retry(_runtime.get('retry'), _retry_times, _now):
            if _retry_times > 0:
                _backoff_time = TeaCore.get_backoff_time(_runtime.get('backoff'), _retry_times)
                if _backoff_time > 0:
                    TeaCore.sleep(_backoff_time)
            _retry_times = _retry_times + 1
            try:
                _request = TeaRequest()
                _request.protocol = UtilClient.default_string(self._protocol, protocol)
                _request.method = method
                _request.pathname = pathname
                _request.query = {
                    'method': action,
                    'version': version,
                    'sign_type': 'HmacSHA1',
                    'req_time': AntchainUtils.get_timestamp(),
                    'req_msg_id': AntchainUtils.get_nonce(),
                    'access_key': self._access_key_id,
                    'base_sdk_version': 'TeaSDK-2.0',
                    'sdk_version': '2.2.16',
                    '_prod_code': 'CREATIVERENDER',
                    '_prod_channel': 'default'
                }
                if not UtilClient.empty(self._security_token):
                    _request.query['security_token'] = self._security_token
                _request.headers = TeaCore.merge({
                    'host': UtilClient.default_string(self._endpoint, 'openapi.antchain.antgroup.com'),
                    'user-agent': UtilClient.get_user_agent(self._user_agent)
                }, headers)
                tmp = UtilClient.anyify_map_value(RPCUtilClient.query(request))
                _request.body = UtilClient.to_form_string(tmp)
                _request.headers['content-type'] = 'application/x-www-form-urlencoded'
                signed_param = TeaCore.merge(_request.query,
                    RPCUtilClient.query(request))
                _request.query['sign'] = AntchainUtils.get_signature(signed_param, self._access_key_secret)
                _last_request = _request
                _response = await TeaCore.async_do_action(_request, _runtime)
                raw = await UtilClient.read_as_string_async(_response.body)
                obj = UtilClient.parse_json(raw)
                res = UtilClient.assert_as_map(obj)
                resp = UtilClient.assert_as_map(res.get('response'))
                if AntchainUtils.has_error(raw, self._access_key_secret):
                    raise TeaException({
                        'message': resp.get('result_msg'),
                        'data': resp,
                        'code': resp.get('result_code')
                    })
                return resp
            except Exception as e:
                if TeaCore.is_retryable(e):
                    _last_exception = e
                    continue
                raise e
        raise UnretryableException(_last_request, _last_exception)

    def exec_antcloud_marketingagent_chat_creative(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentChatCreativeRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentChatCreativeResponse:
        """
        Description: 创意素材中心chat生图接口
        Summary: 创意素材中心chat生图接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_chat_creative_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_chat_creative_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentChatCreativeRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentChatCreativeResponse:
        """
        Description: 创意素材中心chat生图接口
        Summary: 创意素材中心chat生图接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_chat_creative_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_chat_creative_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentChatCreativeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentChatCreativeResponse:
        """
        Description: 创意素材中心chat生图接口
        Summary: 创意素材中心chat生图接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentChatCreativeResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.chat.creative.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_chat_creative_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentChatCreativeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentChatCreativeResponse:
        """
        Description: 创意素材中心chat生图接口
        Summary: 创意素材中心chat生图接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentChatCreativeResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.chat.creative.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_creative_chat(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeChatRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeChatResponse:
        """
        Description: 创意素材chat接口
        Summary: 创意素材chat接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_creative_chat_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_creative_chat_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeChatRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeChatResponse:
        """
        Description: 创意素材chat接口
        Summary: 创意素材chat接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_creative_chat_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_creative_chat_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeChatRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeChatResponse:
        """
        Description: 创意素材chat接口
        Summary: 创意素材chat接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeChatResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.chat.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_creative_chat_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeChatRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeChatResponse:
        """
        Description: 创意素材chat接口
        Summary: 创意素材chat接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeChatResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.chat.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_creative_result(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeResultRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeResultResponse:
        """
        Description: chat结果查询接口
        Summary: chat结果查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_creative_result_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_creative_result_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeResultRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeResultResponse:
        """
        Description: chat结果查询接口
        Summary: chat结果查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_creative_result_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_creative_result_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeResultRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeResultResponse:
        """
        Description: chat结果查询接口
        Summary: chat结果查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeResultResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.result.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_creative_result_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeResultRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeResultResponse:
        """
        Description: chat结果查询接口
        Summary: chat结果查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeResultResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.result.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_task_credit(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentTaskCreditRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentTaskCreditResponse:
        """
        Description: credit查询
        Summary: credit查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_task_credit_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_task_credit_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentTaskCreditRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentTaskCreditResponse:
        """
        Description: credit查询
        Summary: credit查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_task_credit_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_task_credit_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentTaskCreditRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentTaskCreditResponse:
        """
        Description: credit查询
        Summary: credit查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentTaskCreditResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.task.credit.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_task_credit_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentTaskCreditRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentTaskCreditResponse:
        """
        Description: credit查询
        Summary: credit查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentTaskCreditResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.task.credit.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_creative_material(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeMaterialRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeMaterialResponse:
        """
        Description: 素材查询接口
        Summary: 素材查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_creative_material_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_creative_material_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeMaterialRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeMaterialResponse:
        """
        Description: 素材查询接口
        Summary: 素材查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_creative_material_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_creative_material_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeMaterialRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeMaterialResponse:
        """
        Description: 素材查询接口
        Summary: 素材查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeMaterialResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.material.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_creative_material_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeMaterialRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeMaterialResponse:
        """
        Description: 素材查询接口
        Summary: 素材查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeMaterialResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.material.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_creative_video(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeVideoRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeVideoResponse:
        """
        Description: AI视频生成接口
        Summary: AI视频生成接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_creative_video_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_creative_video_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeVideoRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeVideoResponse:
        """
        Description: AI视频生成接口
        Summary: AI视频生成接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_creative_video_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_creative_video_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeVideoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeVideoResponse:
        """
        Description: AI视频生成接口
        Summary: AI视频生成接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeVideoResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.video.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_creative_video_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeVideoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeVideoResponse:
        """
        Description: AI视频生成接口
        Summary: AI视频生成接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeVideoResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.video.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_creative_video(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeVideoRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeVideoResponse:
        """
        Description: 视频任务查询接口
        Summary: 视频任务查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_creative_video_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_creative_video_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeVideoRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeVideoResponse:
        """
        Description: 视频任务查询接口
        Summary: 视频任务查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_creative_video_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_creative_video_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeVideoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeVideoResponse:
        """
        Description: 视频任务查询接口
        Summary: 视频任务查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeVideoResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.video.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_creative_video_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeVideoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeVideoResponse:
        """
        Description: 视频任务查询接口
        Summary: 视频任务查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeVideoResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.video.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_creative_imageedit(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeImageeditRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeImageeditResponse:
        """
        Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
        Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_creative_imageedit_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_creative_imageedit_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeImageeditRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeImageeditResponse:
        """
        Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
        Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_creative_imageedit_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_creative_imageedit_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeImageeditRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeImageeditResponse:
        """
        Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
        Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeImageeditResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.imageedit.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_creative_imageedit_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeImageeditRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeImageeditResponse:
        """
        Description: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
        Summary: 基于已有成功子图版本提交提示词编辑，异步生成修改后的图片。返回独立 messageId 和新 segmentVersionId，通过子图编辑查询接口获取任务进度及结果；成功版本可用于下一轮修改。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeImageeditResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.imageedit.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_creative_imageedit(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeImageeditRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeImageeditResponse:
        """
        Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
        Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_creative_imageedit_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_creative_imageedit_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeImageeditRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeImageeditResponse:
        """
        Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
        Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_creative_imageedit_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_creative_imageedit_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeImageeditRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeImageeditResponse:
        """
        Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
        Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeImageeditResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.imageedit.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_creative_imageedit_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeImageeditRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeImageeditResponse:
        """
        Description: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
        Summary: 根据子图编辑接口返回的 message_id，查询当前调用用户及租户下的子图编辑任务进度和结果。返回新版本 ID、任务状态、成功图片地址或失败原因；查询成功不代表图片生成成功。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeImageeditResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.imageedit.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_file_upload(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentFileUploadRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentFileUploadResponse:
        """
        Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
        Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_file_upload_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_file_upload_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentFileUploadRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentFileUploadResponse:
        """
        Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
        Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_file_upload_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_file_upload_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentFileUploadRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentFileUploadResponse:
        """
        Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
        Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.file.upload.exec',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                exec_antcloud_marketingagent_file_upload_response = creativerender_models.ExecAntcloudMarketingagentFileUploadResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return exec_antcloud_marketingagent_file_upload_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentFileUploadResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.file.upload.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_file_upload_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentFileUploadRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentFileUploadResponse:
        """
        Description: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
        Summary: 上传创意图片文件，返回文件 ID、OSS 路径和可访问 URL，供文生视频使用。支持 JPG、JPEG、PNG，文件最大 30 MiB。
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.file.upload.exec',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                exec_antcloud_marketingagent_file_upload_response = creativerender_models.ExecAntcloudMarketingagentFileUploadResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return exec_antcloud_marketingagent_file_upload_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentFileUploadResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.file.upload.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_creative_script(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeScriptRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeScriptResponse:
        """
        Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
        Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_creative_script_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_creative_script_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeScriptRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeScriptResponse:
        """
        Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
        Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_creative_script_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_creative_script_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeScriptRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeScriptResponse:
        """
        Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
        Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeScriptResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.script.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_creative_script_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeScriptRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeScriptResponse:
        """
        Description: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
        Summary: 发起脚本扩写，复用现有文生视频的脚本扩写逻辑，异步返回任务标识。现有文生视频接口保持不变。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeScriptResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.script.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_creative_script(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeScriptRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeScriptResponse:
        """
        Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
        Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_creative_script_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_creative_script_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeScriptRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeScriptResponse:
        """
        Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
        Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_creative_script_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_creative_script_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeScriptRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeScriptResponse:
        """
        Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
        Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeScriptResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.script.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_creative_script_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeScriptRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeScriptResponse:
        """
        Description: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
        Summary: 查询脚本扩写任务状态、扩写结果及失败信息。复用现有扩写逻辑，现有文生视频接口保持不变。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeScriptResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.script.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_creative_scriptexpand(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeScriptexpandRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeScriptexpandResponse:
        """
        Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
        Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_creative_scriptexpand_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_creative_scriptexpand_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeScriptexpandRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeScriptexpandResponse:
        """
        Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
        Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_creative_scriptexpand_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_creative_scriptexpand_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeScriptexpandRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeScriptexpandResponse:
        """
        Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
        Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeScriptexpandResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.scriptexpand.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_creative_scriptexpand_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeScriptexpandRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeScriptexpandResponse:
        """
        Description: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
        Summary: 发起脚本扩写，复用现有文生视频脚本扩写逻辑，异步返回任务标识。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeScriptexpandResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.scriptexpand.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_creative_scriptexpand(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeScriptexpandRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeScriptexpandResponse:
        """
        Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
        Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_creative_scriptexpand_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_creative_scriptexpand_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeScriptexpandRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeScriptexpandResponse:
        """
        Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
        Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_creative_scriptexpand_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_creative_scriptexpand_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeScriptexpandRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeScriptexpandResponse:
        """
        Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
        Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeScriptexpandResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.scriptexpand.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_creative_scriptexpand_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeScriptexpandRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeScriptexpandResponse:
        """
        Description: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
        Summary: 查询脚本扩写任务状态、扩写结果及失败信息，复用现有扩写逻辑。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeScriptexpandResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.scriptexpand.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_creative_template(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeTemplateRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeTemplateResponse:
        """
        Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
        Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_creative_template_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_creative_template_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeTemplateRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeTemplateResponse:
        """
        Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
        Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_creative_template_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_creative_template_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeTemplateResponse:
        """
        Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
        Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeTemplateResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.template.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_creative_template_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeTemplateResponse:
        """
        Description: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
        Summary: 按 templateId 查询参考样式图片或视频模板的提示词。templateId 对应模板素材 materialId，返回 templatePrompt；按调用方租户和素材权限校验。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeTemplateResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.template.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_creative_storyboard(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeStoryboardRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeStoryboardResponse:
        """
        Description: 传入视频和修改图片以及要求返回拆解任务id
        Summary: 传入视频和修改图片以及要求返回拆解任务id
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_creative_storyboard_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_creative_storyboard_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeStoryboardRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeStoryboardResponse:
        """
        Description: 传入视频和修改图片以及要求返回拆解任务id
        Summary: 传入视频和修改图片以及要求返回拆解任务id
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_creative_storyboard_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_creative_storyboard_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeStoryboardRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeStoryboardResponse:
        """
        Description: 传入视频和修改图片以及要求返回拆解任务id
        Summary: 传入视频和修改图片以及要求返回拆解任务id
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.storyboard.exec',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                exec_antcloud_marketingagent_creative_storyboard_response = creativerender_models.ExecAntcloudMarketingagentCreativeStoryboardResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return exec_antcloud_marketingagent_creative_storyboard_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeStoryboardResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.storyboard.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_creative_storyboard_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeStoryboardRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeStoryboardResponse:
        """
        Description: 传入视频和修改图片以及要求返回拆解任务id
        Summary: 传入视频和修改图片以及要求返回拆解任务id
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.storyboard.exec',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                exec_antcloud_marketingagent_creative_storyboard_response = creativerender_models.ExecAntcloudMarketingagentCreativeStoryboardResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return exec_antcloud_marketingagent_creative_storyboard_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeStoryboardResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.storyboard.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_creative_storyboard(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeStoryboardRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeStoryboardResponse:
        """
        Description: 查询拆解任务结果
        Summary: 查询拆解任务结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_creative_storyboard_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_creative_storyboard_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeStoryboardRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeStoryboardResponse:
        """
        Description: 查询拆解任务结果
        Summary: 查询拆解任务结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_creative_storyboard_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_creative_storyboard_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeStoryboardRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeStoryboardResponse:
        """
        Description: 查询拆解任务结果
        Summary: 查询拆解任务结果
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.storyboard.query',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                query_antcloud_marketingagent_creative_storyboard_response = creativerender_models.QueryAntcloudMarketingagentCreativeStoryboardResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return query_antcloud_marketingagent_creative_storyboard_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeStoryboardResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.storyboard.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_creative_storyboard_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeStoryboardRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeStoryboardResponse:
        """
        Description: 查询拆解任务结果
        Summary: 查询拆解任务结果
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.storyboard.query',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                query_antcloud_marketingagent_creative_storyboard_response = creativerender_models.QueryAntcloudMarketingagentCreativeStoryboardResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return query_antcloud_marketingagent_creative_storyboard_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeStoryboardResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.storyboard.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_creative_remake(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeRemakeRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeRemakeResponse:
        """
        Description: 根据拆解结果和新分镜生成视频
        Summary: 根据拆解结果和新分镜生成视频
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_creative_remake_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_creative_remake_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeRemakeRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeRemakeResponse:
        """
        Description: 根据拆解结果和新分镜生成视频
        Summary: 根据拆解结果和新分镜生成视频
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_creative_remake_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_creative_remake_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeRemakeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeRemakeResponse:
        """
        Description: 根据拆解结果和新分镜生成视频
        Summary: 根据拆解结果和新分镜生成视频
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.remake.exec',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                exec_antcloud_marketingagent_creative_remake_response = creativerender_models.ExecAntcloudMarketingagentCreativeRemakeResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return exec_antcloud_marketingagent_creative_remake_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeRemakeResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.remake.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_creative_remake_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentCreativeRemakeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentCreativeRemakeResponse:
        """
        Description: 根据拆解结果和新分镜生成视频
        Summary: 根据拆解结果和新分镜生成视频
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.remake.exec',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                exec_antcloud_marketingagent_creative_remake_response = creativerender_models.ExecAntcloudMarketingagentCreativeRemakeResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return exec_antcloud_marketingagent_creative_remake_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentCreativeRemakeResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.remake.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_creative_remake(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeRemakeRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeRemakeResponse:
        """
        Description: 查询复刻视频生成结果
        Summary: 查询复刻视频生成结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_creative_remake_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_creative_remake_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeRemakeRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeRemakeResponse:
        """
        Description: 查询复刻视频生成结果
        Summary: 查询复刻视频生成结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_creative_remake_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_creative_remake_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeRemakeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeRemakeResponse:
        """
        Description: 查询复刻视频生成结果
        Summary: 查询复刻视频生成结果
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.remake.query',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                query_antcloud_marketingagent_creative_remake_response = creativerender_models.QueryAntcloudMarketingagentCreativeRemakeResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return query_antcloud_marketingagent_creative_remake_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeRemakeResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.remake.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_creative_remake_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeRemakeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeRemakeResponse:
        """
        Description: 查询复刻视频生成结果
        Summary: 查询复刻视频生成结果
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.remake.query',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                query_antcloud_marketingagent_creative_remake_response = creativerender_models.QueryAntcloudMarketingagentCreativeRemakeResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return query_antcloud_marketingagent_creative_remake_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeRemakeResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.remake.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_antcloud_marketingagent_creative_material(
        self,
        request: creativerender_models.PushAntcloudMarketingagentCreativeMaterialRequest,
    ) -> creativerender_models.PushAntcloudMarketingagentCreativeMaterialResponse:
        """
        Description: 素材上传接口
        Summary: 素材上传接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_antcloud_marketingagent_creative_material_ex(request, headers, runtime)

    async def push_antcloud_marketingagent_creative_material_async(
        self,
        request: creativerender_models.PushAntcloudMarketingagentCreativeMaterialRequest,
    ) -> creativerender_models.PushAntcloudMarketingagentCreativeMaterialResponse:
        """
        Description: 素材上传接口
        Summary: 素材上传接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_antcloud_marketingagent_creative_material_ex_async(request, headers, runtime)

    def push_antcloud_marketingagent_creative_material_ex(
        self,
        request: creativerender_models.PushAntcloudMarketingagentCreativeMaterialRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.PushAntcloudMarketingagentCreativeMaterialResponse:
        """
        Description: 素材上传接口
        Summary: 素材上传接口
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.material.push',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                push_antcloud_marketingagent_creative_material_response = creativerender_models.PushAntcloudMarketingagentCreativeMaterialResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return push_antcloud_marketingagent_creative_material_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.PushAntcloudMarketingagentCreativeMaterialResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.material.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_antcloud_marketingagent_creative_material_ex_async(
        self,
        request: creativerender_models.PushAntcloudMarketingagentCreativeMaterialRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.PushAntcloudMarketingagentCreativeMaterialResponse:
        """
        Description: 素材上传接口
        Summary: 素材上传接口
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.material.push',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                push_antcloud_marketingagent_creative_material_response = creativerender_models.PushAntcloudMarketingagentCreativeMaterialResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return push_antcloud_marketingagent_creative_material_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.PushAntcloudMarketingagentCreativeMaterialResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.material.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_template_analysis(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentTemplateAnalysisRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentTemplateAnalysisResponse:
        """
        Description: 视频解析
        Summary: 视频解析
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_template_analysis_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_template_analysis_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentTemplateAnalysisRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentTemplateAnalysisResponse:
        """
        Description: 视频解析
        Summary: 视频解析
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_template_analysis_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_template_analysis_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentTemplateAnalysisRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentTemplateAnalysisResponse:
        """
        Description: 视频解析
        Summary: 视频解析
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.template.analysis.exec',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                exec_antcloud_marketingagent_template_analysis_response = creativerender_models.ExecAntcloudMarketingagentTemplateAnalysisResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return exec_antcloud_marketingagent_template_analysis_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentTemplateAnalysisResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.template.analysis.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_template_analysis_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentTemplateAnalysisRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentTemplateAnalysisResponse:
        """
        Description: 视频解析
        Summary: 视频解析
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.template.analysis.exec',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                exec_antcloud_marketingagent_template_analysis_response = creativerender_models.ExecAntcloudMarketingagentTemplateAnalysisResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return exec_antcloud_marketingagent_template_analysis_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentTemplateAnalysisResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.template.analysis.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_template_analysis(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentTemplateAnalysisRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentTemplateAnalysisResponse:
        """
        Description: 视频拆解查询
        Summary: 视频拆解查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_template_analysis_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_template_analysis_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentTemplateAnalysisRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentTemplateAnalysisResponse:
        """
        Description: 视频拆解查询
        Summary: 视频拆解查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_template_analysis_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_template_analysis_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentTemplateAnalysisRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentTemplateAnalysisResponse:
        """
        Description: 视频拆解查询
        Summary: 视频拆解查询
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.template.analysis.query',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                query_antcloud_marketingagent_template_analysis_response = creativerender_models.QueryAntcloudMarketingagentTemplateAnalysisResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return query_antcloud_marketingagent_template_analysis_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentTemplateAnalysisResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.template.analysis.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_template_analysis_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentTemplateAnalysisRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentTemplateAnalysisResponse:
        """
        Description: 视频拆解查询
        Summary: 视频拆解查询
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.template.analysis.query',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                query_antcloud_marketingagent_template_analysis_response = creativerender_models.QueryAntcloudMarketingagentTemplateAnalysisResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return query_antcloud_marketingagent_template_analysis_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentTemplateAnalysisResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.template.analysis.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_video_storyboard(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentVideoStoryboardRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentVideoStoryboardResponse:
        """
        Description: 传入视频和修改图片以及要求返回拆解任务id
        Summary: 传入视频和修改图片以及要求返回拆解任务id
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_video_storyboard_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_video_storyboard_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentVideoStoryboardRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentVideoStoryboardResponse:
        """
        Description: 传入视频和修改图片以及要求返回拆解任务id
        Summary: 传入视频和修改图片以及要求返回拆解任务id
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_video_storyboard_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_video_storyboard_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentVideoStoryboardRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentVideoStoryboardResponse:
        """
        Description: 传入视频和修改图片以及要求返回拆解任务id
        Summary: 传入视频和修改图片以及要求返回拆解任务id
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentVideoStoryboardResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.video.storyboard.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_video_storyboard_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentVideoStoryboardRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentVideoStoryboardResponse:
        """
        Description: 传入视频和修改图片以及要求返回拆解任务id
        Summary: 传入视频和修改图片以及要求返回拆解任务id
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentVideoStoryboardResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.video.storyboard.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_video_storyboard(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentVideoStoryboardRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentVideoStoryboardResponse:
        """
        Description: 查询拆解任务结果
        Summary: 查询拆解任务结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_video_storyboard_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_video_storyboard_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentVideoStoryboardRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentVideoStoryboardResponse:
        """
        Description: 查询拆解任务结果
        Summary: 查询拆解任务结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_video_storyboard_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_video_storyboard_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentVideoStoryboardRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentVideoStoryboardResponse:
        """
        Description: 查询拆解任务结果
        Summary: 查询拆解任务结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentVideoStoryboardResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.video.storyboard.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_video_storyboard_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentVideoStoryboardRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentVideoStoryboardResponse:
        """
        Description: 查询拆解任务结果
        Summary: 查询拆解任务结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentVideoStoryboardResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.video.storyboard.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_video_remake(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentVideoRemakeRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentVideoRemakeResponse:
        """
        Description: 查询复刻视频生成结果
        Summary: 查询复刻视频生成结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_video_remake_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_video_remake_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentVideoRemakeRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentVideoRemakeResponse:
        """
        Description: 查询复刻视频生成结果
        Summary: 查询复刻视频生成结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_video_remake_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_video_remake_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentVideoRemakeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentVideoRemakeResponse:
        """
        Description: 查询复刻视频生成结果
        Summary: 查询复刻视频生成结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentVideoRemakeResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.video.remake.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_video_remake_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentVideoRemakeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentVideoRemakeResponse:
        """
        Description: 查询复刻视频生成结果
        Summary: 查询复刻视频生成结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentVideoRemakeResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.video.remake.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_video_remake(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentVideoRemakeRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentVideoRemakeResponse:
        """
        Description: 根据拆解结果和新分镜生成视频
        Summary: 根据拆解结果和新分镜生成视频
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_video_remake_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_video_remake_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentVideoRemakeRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentVideoRemakeResponse:
        """
        Description: 根据拆解结果和新分镜生成视频
        Summary: 根据拆解结果和新分镜生成视频
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_video_remake_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_video_remake_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentVideoRemakeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentVideoRemakeResponse:
        """
        Description: 根据拆解结果和新分镜生成视频
        Summary: 根据拆解结果和新分镜生成视频
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentVideoRemakeResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.video.remake.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_video_remake_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentVideoRemakeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentVideoRemakeResponse:
        """
        Description: 根据拆解结果和新分镜生成视频
        Summary: 根据拆解结果和新分镜生成视频
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentVideoRemakeResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.video.remake.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_videotemplate_analysis(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentVideotemplateAnalysisRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentVideotemplateAnalysisResponse:
        """
        Description: AI视频解析
        Summary: AI视频解析
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_videotemplate_analysis_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_videotemplate_analysis_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentVideotemplateAnalysisRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentVideotemplateAnalysisResponse:
        """
        Description: AI视频解析
        Summary: AI视频解析
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_videotemplate_analysis_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_videotemplate_analysis_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentVideotemplateAnalysisRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentVideotemplateAnalysisResponse:
        """
        Description: AI视频解析
        Summary: AI视频解析
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentVideotemplateAnalysisResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.videotemplate.analysis.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_videotemplate_analysis_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentVideotemplateAnalysisRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentVideotemplateAnalysisResponse:
        """
        Description: AI视频解析
        Summary: AI视频解析
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentVideotemplateAnalysisResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.videotemplate.analysis.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_videotemplate_analysis(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentVideotemplateAnalysisRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentVideotemplateAnalysisResponse:
        """
        Description: 视频拆解查询结果
        Summary: 视频拆解查询结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_videotemplate_analysis_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_videotemplate_analysis_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentVideotemplateAnalysisRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentVideotemplateAnalysisResponse:
        """
        Description: 视频拆解查询结果
        Summary: 视频拆解查询结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_videotemplate_analysis_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_videotemplate_analysis_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentVideotemplateAnalysisRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentVideotemplateAnalysisResponse:
        """
        Description: 视频拆解查询结果
        Summary: 视频拆解查询结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentVideotemplateAnalysisResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.videotemplate.analysis.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_videotemplate_analysis_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentVideotemplateAnalysisRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentVideotemplateAnalysisResponse:
        """
        Description: 视频拆解查询结果
        Summary: 视频拆解查询结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentVideotemplateAnalysisResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.videotemplate.analysis.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_antcloud_marketingagent_creative_materialtemplate(
        self,
        request: creativerender_models.PushAntcloudMarketingagentCreativeMaterialtemplateRequest,
    ) -> creativerender_models.PushAntcloudMarketingagentCreativeMaterialtemplateResponse:
        """
        Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
        Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_antcloud_marketingagent_creative_materialtemplate_ex(request, headers, runtime)

    async def push_antcloud_marketingagent_creative_materialtemplate_async(
        self,
        request: creativerender_models.PushAntcloudMarketingagentCreativeMaterialtemplateRequest,
    ) -> creativerender_models.PushAntcloudMarketingagentCreativeMaterialtemplateResponse:
        """
        Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
        Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_antcloud_marketingagent_creative_materialtemplate_ex_async(request, headers, runtime)

    def push_antcloud_marketingagent_creative_materialtemplate_ex(
        self,
        request: creativerender_models.PushAntcloudMarketingagentCreativeMaterialtemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.PushAntcloudMarketingagentCreativeMaterialtemplateResponse:
        """
        Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
        Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.materialtemplate.push',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                push_antcloud_marketingagent_creative_materialtemplate_response = creativerender_models.PushAntcloudMarketingagentCreativeMaterialtemplateResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return push_antcloud_marketingagent_creative_materialtemplate_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.PushAntcloudMarketingagentCreativeMaterialtemplateResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.materialtemplate.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_antcloud_marketingagent_creative_materialtemplate_ex_async(
        self,
        request: creativerender_models.PushAntcloudMarketingagentCreativeMaterialtemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.PushAntcloudMarketingagentCreativeMaterialtemplateResponse:
        """
        Description: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
        Summary: 每次上传一个视频文件，由 AI 解析视频分镜。受理后仅返回 task_id。调用方查询任务时，服务端确认解析成功才将其存为参考素材并返回 material_id。
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.materialtemplate.push',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                push_antcloud_marketingagent_creative_materialtemplate_response = creativerender_models.PushAntcloudMarketingagentCreativeMaterialtemplateResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return push_antcloud_marketingagent_creative_materialtemplate_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.PushAntcloudMarketingagentCreativeMaterialtemplateResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.materialtemplate.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_creative_materialtemplate(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeMaterialtemplateRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeMaterialtemplateResponse:
        """
        Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
        Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_creative_materialtemplate_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_creative_materialtemplate_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeMaterialtemplateRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeMaterialtemplateResponse:
        """
        Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
        Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_creative_materialtemplate_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_creative_materialtemplate_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeMaterialtemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeMaterialtemplateResponse:
        """
        Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
        Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeMaterialtemplateResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.materialtemplate.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_creative_materialtemplate_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentCreativeMaterialtemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentCreativeMaterialtemplateResponse:
        """
        Description: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
        Summary: 查询视频的 AI 解析任务。仅原用户在同一租户下可查。查询确认解析成功后才存为参考素材，保存成功返回 COMPLETED 和 material_id。重复查询复用同一素材。分镜及解析明细仅服务端可见。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentCreativeMaterialtemplateResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.materialtemplate.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_mix_script(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentMixScriptRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentMixScriptResponse:
        """
        Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
        Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_mix_script_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_mix_script_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentMixScriptRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentMixScriptResponse:
        """
        Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
        Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_mix_script_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_mix_script_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentMixScriptRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentMixScriptResponse:
        """
        Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
        Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentMixScriptResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.mix.script.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_mix_script_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentMixScriptRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentMixScriptResponse:
        """
        Description: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
        Summary: 提交混剪脚本任务：根据素材和主题生成混剪脚本，受理后返回 task_id 用于查询。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentMixScriptResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.mix.script.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_mix_script(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentMixScriptRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentMixScriptResponse:
        """
        Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
        Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_mix_script_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_mix_script_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentMixScriptRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentMixScriptResponse:
        """
        Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
        Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_mix_script_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_mix_script_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentMixScriptRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentMixScriptResponse:
        """
        Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
        Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentMixScriptResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.mix.script.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_mix_script_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentMixScriptRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentMixScriptResponse:
        """
        Description: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
        Summary: 查询混剪脚本任务：按 task_id 查询脚本生成状态、脚本列表与素材解析结果。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentMixScriptResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.mix.script.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_mix_regenerate(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentMixRegenerateRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentMixRegenerateResponse:
        """
        Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
        Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_mix_regenerate_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_mix_regenerate_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentMixRegenerateRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentMixRegenerateResponse:
        """
        Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
        Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_mix_regenerate_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_mix_regenerate_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentMixRegenerateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentMixRegenerateResponse:
        """
        Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
        Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentMixRegenerateResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.mix.regenerate.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_mix_regenerate_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentMixRegenerateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentMixRegenerateResponse:
        """
        Description: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
        Summary: 重生成混剪脚本：基于最新已完成脚本任务全量或局部重写脚本。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentMixRegenerateResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.mix.regenerate.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_antcloud_marketingagent_mix_render(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentMixRenderRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentMixRenderResponse:
        """
        Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
        Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_antcloud_marketingagent_mix_render_ex(request, headers, runtime)

    async def exec_antcloud_marketingagent_mix_render_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentMixRenderRequest,
    ) -> creativerender_models.ExecAntcloudMarketingagentMixRenderResponse:
        """
        Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
        Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_antcloud_marketingagent_mix_render_ex_async(request, headers, runtime)

    def exec_antcloud_marketingagent_mix_render_ex(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentMixRenderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentMixRenderResponse:
        """
        Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
        Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentMixRenderResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.mix.render.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_antcloud_marketingagent_mix_render_ex_async(
        self,
        request: creativerender_models.ExecAntcloudMarketingagentMixRenderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.ExecAntcloudMarketingagentMixRenderResponse:
        """
        Description: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
        Summary: 提交混剪视频渲染任务：按已完成脚本任务生成成片，效果参数沿用脚本快照。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.ExecAntcloudMarketingagentMixRenderResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.mix.render.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_antcloud_marketingagent_mix_render(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentMixRenderRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentMixRenderResponse:
        """
        Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
        Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_antcloud_marketingagent_mix_render_ex(request, headers, runtime)

    async def query_antcloud_marketingagent_mix_render_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentMixRenderRequest,
    ) -> creativerender_models.QueryAntcloudMarketingagentMixRenderResponse:
        """
        Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
        Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_antcloud_marketingagent_mix_render_ex_async(request, headers, runtime)

    def query_antcloud_marketingagent_mix_render_ex(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentMixRenderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentMixRenderResponse:
        """
        Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
        Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentMixRenderResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.mix.render.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_antcloud_marketingagent_mix_render_ex_async(
        self,
        request: creativerender_models.QueryAntcloudMarketingagentMixRenderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.QueryAntcloudMarketingagentMixRenderResponse:
        """
        Description: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
        Summary: 查询混剪视频渲染结果：按 task_id 查询成片、失败脚本与渲染阶段费用。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.QueryAntcloudMarketingagentMixRenderResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.mix.render.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def init_antcloud_marketingagent_creative_chunk(
        self,
        request: creativerender_models.InitAntcloudMarketingagentCreativeChunkRequest,
    ) -> creativerender_models.InitAntcloudMarketingagentCreativeChunkResponse:
        """
        Description: OSS Multipart 分片上传：初始化上传会话
        Summary: OSS Multipart 分片上传：初始化上传会话
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.init_antcloud_marketingagent_creative_chunk_ex(request, headers, runtime)

    async def init_antcloud_marketingagent_creative_chunk_async(
        self,
        request: creativerender_models.InitAntcloudMarketingagentCreativeChunkRequest,
    ) -> creativerender_models.InitAntcloudMarketingagentCreativeChunkResponse:
        """
        Description: OSS Multipart 分片上传：初始化上传会话
        Summary: OSS Multipart 分片上传：初始化上传会话
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.init_antcloud_marketingagent_creative_chunk_ex_async(request, headers, runtime)

    def init_antcloud_marketingagent_creative_chunk_ex(
        self,
        request: creativerender_models.InitAntcloudMarketingagentCreativeChunkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.InitAntcloudMarketingagentCreativeChunkResponse:
        """
        Description: OSS Multipart 分片上传：初始化上传会话
        Summary: OSS Multipart 分片上传：初始化上传会话
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.InitAntcloudMarketingagentCreativeChunkResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.chunk.init', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def init_antcloud_marketingagent_creative_chunk_ex_async(
        self,
        request: creativerender_models.InitAntcloudMarketingagentCreativeChunkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.InitAntcloudMarketingagentCreativeChunkResponse:
        """
        Description: OSS Multipart 分片上传：初始化上传会话
        Summary: OSS Multipart 分片上传：初始化上传会话
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.InitAntcloudMarketingagentCreativeChunkResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.chunk.init', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_antcloud_marketingagent_creative_chunk(
        self,
        request: creativerender_models.PushAntcloudMarketingagentCreativeChunkRequest,
    ) -> creativerender_models.PushAntcloudMarketingagentCreativeChunkResponse:
        """
        Description: OSS Multipart 分片上传：提交单个分片
        Summary: OSS Multipart 分片上传：提交单个分片
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_antcloud_marketingagent_creative_chunk_ex(request, headers, runtime)

    async def push_antcloud_marketingagent_creative_chunk_async(
        self,
        request: creativerender_models.PushAntcloudMarketingagentCreativeChunkRequest,
    ) -> creativerender_models.PushAntcloudMarketingagentCreativeChunkResponse:
        """
        Description: OSS Multipart 分片上传：提交单个分片
        Summary: OSS Multipart 分片上传：提交单个分片
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_antcloud_marketingagent_creative_chunk_ex_async(request, headers, runtime)

    def push_antcloud_marketingagent_creative_chunk_ex(
        self,
        request: creativerender_models.PushAntcloudMarketingagentCreativeChunkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.PushAntcloudMarketingagentCreativeChunkResponse:
        """
        Description: OSS Multipart 分片上传：提交单个分片
        Summary: OSS Multipart 分片上传：提交单个分片
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.chunk.push',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                push_antcloud_marketingagent_creative_chunk_response = creativerender_models.PushAntcloudMarketingagentCreativeChunkResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return push_antcloud_marketingagent_creative_chunk_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.PushAntcloudMarketingagentCreativeChunkResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.chunk.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_antcloud_marketingagent_creative_chunk_ex_async(
        self,
        request: creativerender_models.PushAntcloudMarketingagentCreativeChunkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.PushAntcloudMarketingagentCreativeChunkResponse:
        """
        Description: OSS Multipart 分片上传：提交单个分片
        Summary: OSS Multipart 分片上传：提交单个分片
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = creativerender_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antcloud.marketingagent.creative.chunk.push',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                push_antcloud_marketingagent_creative_chunk_response = creativerender_models.PushAntcloudMarketingagentCreativeChunkResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return push_antcloud_marketingagent_creative_chunk_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.PushAntcloudMarketingagentCreativeChunkResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.chunk.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def save_antcloud_marketingagent_creative_chunk(
        self,
        request: creativerender_models.SaveAntcloudMarketingagentCreativeChunkRequest,
    ) -> creativerender_models.SaveAntcloudMarketingagentCreativeChunkResponse:
        """
        Description: OSS Multipart 分片上传：合并并确认完成
        Summary: OSS Multipart 分片上传：合并并确认完成
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.save_antcloud_marketingagent_creative_chunk_ex(request, headers, runtime)

    async def save_antcloud_marketingagent_creative_chunk_async(
        self,
        request: creativerender_models.SaveAntcloudMarketingagentCreativeChunkRequest,
    ) -> creativerender_models.SaveAntcloudMarketingagentCreativeChunkResponse:
        """
        Description: OSS Multipart 分片上传：合并并确认完成
        Summary: OSS Multipart 分片上传：合并并确认完成
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.save_antcloud_marketingagent_creative_chunk_ex_async(request, headers, runtime)

    def save_antcloud_marketingagent_creative_chunk_ex(
        self,
        request: creativerender_models.SaveAntcloudMarketingagentCreativeChunkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.SaveAntcloudMarketingagentCreativeChunkResponse:
        """
        Description: OSS Multipart 分片上传：合并并确认完成
        Summary: OSS Multipart 分片上传：合并并确认完成
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.SaveAntcloudMarketingagentCreativeChunkResponse(),
            self.do_request('1.0', 'antcloud.marketingagent.creative.chunk.save', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def save_antcloud_marketingagent_creative_chunk_ex_async(
        self,
        request: creativerender_models.SaveAntcloudMarketingagentCreativeChunkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.SaveAntcloudMarketingagentCreativeChunkResponse:
        """
        Description: OSS Multipart 分片上传：合并并确认完成
        Summary: OSS Multipart 分片上传：合并并确认完成
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.SaveAntcloudMarketingagentCreativeChunkResponse(),
            await self.do_request_async('1.0', 'antcloud.marketingagent.creative.chunk.save', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_antcloud_gatewayx_file_upload(
        self,
        request: creativerender_models.CreateAntcloudGatewayxFileUploadRequest,
    ) -> creativerender_models.CreateAntcloudGatewayxFileUploadResponse:
        """
        Description: 创建HTTP PUT提交的文件上传
        Summary: 文件上传创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_antcloud_gatewayx_file_upload_ex(request, headers, runtime)

    async def create_antcloud_gatewayx_file_upload_async(
        self,
        request: creativerender_models.CreateAntcloudGatewayxFileUploadRequest,
    ) -> creativerender_models.CreateAntcloudGatewayxFileUploadResponse:
        """
        Description: 创建HTTP PUT提交的文件上传
        Summary: 文件上传创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_antcloud_gatewayx_file_upload_ex_async(request, headers, runtime)

    def create_antcloud_gatewayx_file_upload_ex(
        self,
        request: creativerender_models.CreateAntcloudGatewayxFileUploadRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.CreateAntcloudGatewayxFileUploadResponse:
        """
        Description: 创建HTTP PUT提交的文件上传
        Summary: 文件上传创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.CreateAntcloudGatewayxFileUploadResponse(),
            self.do_request('1.0', 'antcloud.gatewayx.file.upload.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_antcloud_gatewayx_file_upload_ex_async(
        self,
        request: creativerender_models.CreateAntcloudGatewayxFileUploadRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> creativerender_models.CreateAntcloudGatewayxFileUploadResponse:
        """
        Description: 创建HTTP PUT提交的文件上传
        Summary: 文件上传创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            creativerender_models.CreateAntcloudGatewayxFileUploadResponse(),
            await self.do_request_async('1.0', 'antcloud.gatewayx.file.upload.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )
