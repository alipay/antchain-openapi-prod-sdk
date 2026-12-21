# -*- coding: utf-8 -*-
# This file is auto-generated, don't edit it. Thanks.
import time

from Tea.exceptions import TeaException, UnretryableException
from Tea.request import TeaRequest
from Tea.core import TeaCore
from antchain_alipay_util.antchain_utils import AntchainUtils
from typing import Dict

from antchain_sdk_dtcallagent import models as dtcallagent_models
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
        config: dtcallagent_models.Config,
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
            # 外呼任务简单对象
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
                    'sdk_version': '1.0.1',
                    '_prod_code': 'DTCALLAGENT',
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
            # 外呼任务简单对象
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
                    'sdk_version': '1.0.1',
                    '_prod_code': 'DTCALLAGENT',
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

    def query_voiceservice_querycalldetail(
        self,
        request: dtcallagent_models.QueryVoiceserviceQuerycalldetailRequest,
    ) -> dtcallagent_models.QueryVoiceserviceQuerycalldetailResponse:
        """
        Description: 通过租户ID、业务Code、通话的唯一识别ID以及通话时间查询呼叫详情数据
        Summary: 呼叫详情查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_voiceservice_querycalldetail_ex(request, headers, runtime)

    async def query_voiceservice_querycalldetail_async(
        self,
        request: dtcallagent_models.QueryVoiceserviceQuerycalldetailRequest,
    ) -> dtcallagent_models.QueryVoiceserviceQuerycalldetailResponse:
        """
        Description: 通过租户ID、业务Code、通话的唯一识别ID以及通话时间查询呼叫详情数据
        Summary: 呼叫详情查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_voiceservice_querycalldetail_ex_async(request, headers, runtime)

    def query_voiceservice_querycalldetail_ex(
        self,
        request: dtcallagent_models.QueryVoiceserviceQuerycalldetailRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.QueryVoiceserviceQuerycalldetailResponse:
        """
        Description: 通过租户ID、业务Code、通话的唯一识别ID以及通话时间查询呼叫详情数据
        Summary: 呼叫详情查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.QueryVoiceserviceQuerycalldetailResponse(),
            self.do_request('1.0', 'antcloud.dtcallagent.voiceservice.querycalldetail.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_voiceservice_querycalldetail_ex_async(
        self,
        request: dtcallagent_models.QueryVoiceserviceQuerycalldetailRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.QueryVoiceserviceQuerycalldetailResponse:
        """
        Description: 通过租户ID、业务Code、通话的唯一识别ID以及通话时间查询呼叫详情数据
        Summary: 呼叫详情查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.QueryVoiceserviceQuerycalldetailResponse(),
            await self.do_request_async('1.0', 'antcloud.dtcallagent.voiceservice.querycalldetail.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def send_voiceservice_singlecall(
        self,
        request: dtcallagent_models.SendVoiceserviceSinglecallRequest,
    ) -> dtcallagent_models.SendVoiceserviceSinglecallResponse:
        """
        Description: 通知类外呼
        Summary: 通知类外呼
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.send_voiceservice_singlecall_ex(request, headers, runtime)

    async def send_voiceservice_singlecall_async(
        self,
        request: dtcallagent_models.SendVoiceserviceSinglecallRequest,
    ) -> dtcallagent_models.SendVoiceserviceSinglecallResponse:
        """
        Description: 通知类外呼
        Summary: 通知类外呼
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.send_voiceservice_singlecall_ex_async(request, headers, runtime)

    def send_voiceservice_singlecall_ex(
        self,
        request: dtcallagent_models.SendVoiceserviceSinglecallRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.SendVoiceserviceSinglecallResponse:
        """
        Description: 通知类外呼
        Summary: 通知类外呼
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.SendVoiceserviceSinglecallResponse(),
            self.do_request('1.0', 'antcloud.dtcallagent.voiceservice.singlecall.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def send_voiceservice_singlecall_ex_async(
        self,
        request: dtcallagent_models.SendVoiceserviceSinglecallRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.SendVoiceserviceSinglecallResponse:
        """
        Description: 通知类外呼
        Summary: 通知类外呼
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.SendVoiceserviceSinglecallResponse(),
            await self.do_request_async('1.0', 'antcloud.dtcallagent.voiceservice.singlecall.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def send_voiceservice_smartcall(
        self,
        request: dtcallagent_models.SendVoiceserviceSmartcallRequest,
    ) -> dtcallagent_models.SendVoiceserviceSmartcallResponse:
        """
        Description: 说明需要配合接入智能外呼回调接口联合使用，语音平台发起呼叫后会把转换后的语音文本回传给接入方，接入方把下一步的执行动作返回给语音平台
        Summary: 交互类外呼
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.send_voiceservice_smartcall_ex(request, headers, runtime)

    async def send_voiceservice_smartcall_async(
        self,
        request: dtcallagent_models.SendVoiceserviceSmartcallRequest,
    ) -> dtcallagent_models.SendVoiceserviceSmartcallResponse:
        """
        Description: 说明需要配合接入智能外呼回调接口联合使用，语音平台发起呼叫后会把转换后的语音文本回传给接入方，接入方把下一步的执行动作返回给语音平台
        Summary: 交互类外呼
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.send_voiceservice_smartcall_ex_async(request, headers, runtime)

    def send_voiceservice_smartcall_ex(
        self,
        request: dtcallagent_models.SendVoiceserviceSmartcallRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.SendVoiceserviceSmartcallResponse:
        """
        Description: 说明需要配合接入智能外呼回调接口联合使用，语音平台发起呼叫后会把转换后的语音文本回传给接入方，接入方把下一步的执行动作返回给语音平台
        Summary: 交互类外呼
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.SendVoiceserviceSmartcallResponse(),
            self.do_request('1.0', 'antcloud.dtcallagent.voiceservice.smartcall.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def send_voiceservice_smartcall_ex_async(
        self,
        request: dtcallagent_models.SendVoiceserviceSmartcallRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.SendVoiceserviceSmartcallResponse:
        """
        Description: 说明需要配合接入智能外呼回调接口联合使用，语音平台发起呼叫后会把转换后的语音文本回传给接入方，接入方把下一步的执行动作返回给语音平台
        Summary: 交互类外呼
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.SendVoiceserviceSmartcallResponse(),
            await self.do_request_async('1.0', 'antcloud.dtcallagent.voiceservice.smartcall.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_task(
        self,
        request: dtcallagent_models.QueryTaskRequest,
    ) -> dtcallagent_models.QueryTaskResponse:
        """
        Description: 外呼任务查询接口
        Summary: 外呼任务查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_task_ex(request, headers, runtime)

    async def query_task_async(
        self,
        request: dtcallagent_models.QueryTaskRequest,
    ) -> dtcallagent_models.QueryTaskResponse:
        """
        Description: 外呼任务查询接口
        Summary: 外呼任务查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_task_ex_async(request, headers, runtime)

    def query_task_ex(
        self,
        request: dtcallagent_models.QueryTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.QueryTaskResponse:
        """
        Description: 外呼任务查询接口
        Summary: 外呼任务查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.QueryTaskResponse(),
            self.do_request('1.0', 'antcloud.dtcallagent.task.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_task_ex_async(
        self,
        request: dtcallagent_models.QueryTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.QueryTaskResponse:
        """
        Description: 外呼任务查询接口
        Summary: 外呼任务查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.QueryTaskResponse(),
            await self.do_request_async('1.0', 'antcloud.dtcallagent.task.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_dispatcher_order(
        self,
        request: dtcallagent_models.ImportDispatcherOrderRequest,
    ) -> dtcallagent_models.ImportDispatcherOrderResponse:
        """
        Description: 对外批量收单接口
        Summary: 对外批量收单接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_dispatcher_order_ex(request, headers, runtime)

    async def import_dispatcher_order_async(
        self,
        request: dtcallagent_models.ImportDispatcherOrderRequest,
    ) -> dtcallagent_models.ImportDispatcherOrderResponse:
        """
        Description: 对外批量收单接口
        Summary: 对外批量收单接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_dispatcher_order_ex_async(request, headers, runtime)

    def import_dispatcher_order_ex(
        self,
        request: dtcallagent_models.ImportDispatcherOrderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.ImportDispatcherOrderResponse:
        """
        Description: 对外批量收单接口
        Summary: 对外批量收单接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.ImportDispatcherOrderResponse(),
            self.do_request('1.0', 'antcloud.dtcallagent.dispatcher.order.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_dispatcher_order_ex_async(
        self,
        request: dtcallagent_models.ImportDispatcherOrderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.ImportDispatcherOrderResponse:
        """
        Description: 对外批量收单接口
        Summary: 对外批量收单接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.ImportDispatcherOrderResponse(),
            await self.do_request_async('1.0', 'antcloud.dtcallagent.dispatcher.order.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def execute_voiceinspection(
        self,
        request: dtcallagent_models.ExecuteVoiceinspectionRequest,
    ) -> dtcallagent_models.ExecuteVoiceinspectionResponse:
        """
        Description: 黑牛质检接口
        Summary: 黑牛质检接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.execute_voiceinspection_ex(request, headers, runtime)

    async def execute_voiceinspection_async(
        self,
        request: dtcallagent_models.ExecuteVoiceinspectionRequest,
    ) -> dtcallagent_models.ExecuteVoiceinspectionResponse:
        """
        Description: 黑牛质检接口
        Summary: 黑牛质检接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.execute_voiceinspection_ex_async(request, headers, runtime)

    def execute_voiceinspection_ex(
        self,
        request: dtcallagent_models.ExecuteVoiceinspectionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.ExecuteVoiceinspectionResponse:
        """
        Description: 黑牛质检接口
        Summary: 黑牛质检接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.ExecuteVoiceinspectionResponse(),
            self.do_request('1.0', 'antcloud.dtcallagent.voiceinspection.execute', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def execute_voiceinspection_ex_async(
        self,
        request: dtcallagent_models.ExecuteVoiceinspectionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.ExecuteVoiceinspectionResponse:
        """
        Description: 黑牛质检接口
        Summary: 黑牛质检接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.ExecuteVoiceinspectionResponse(),
            await self.do_request_async('1.0', 'antcloud.dtcallagent.voiceinspection.execute', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_voiceinspection(
        self,
        request: dtcallagent_models.QueryVoiceinspectionRequest,
    ) -> dtcallagent_models.QueryVoiceinspectionResponse:
        """
        Description: 黑牛质检接口查询结果
        Summary: 黑牛质检接口查询结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_voiceinspection_ex(request, headers, runtime)

    async def query_voiceinspection_async(
        self,
        request: dtcallagent_models.QueryVoiceinspectionRequest,
    ) -> dtcallagent_models.QueryVoiceinspectionResponse:
        """
        Description: 黑牛质检接口查询结果
        Summary: 黑牛质检接口查询结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_voiceinspection_ex_async(request, headers, runtime)

    def query_voiceinspection_ex(
        self,
        request: dtcallagent_models.QueryVoiceinspectionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.QueryVoiceinspectionResponse:
        """
        Description: 黑牛质检接口查询结果
        Summary: 黑牛质检接口查询结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.QueryVoiceinspectionResponse(),
            self.do_request('1.0', 'antcloud.dtcallagent.voiceinspection.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_voiceinspection_ex_async(
        self,
        request: dtcallagent_models.QueryVoiceinspectionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.QueryVoiceinspectionResponse:
        """
        Description: 黑牛质检接口查询结果
        Summary: 黑牛质检接口查询结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.QueryVoiceinspectionResponse(),
            await self.do_request_async('1.0', 'antcloud.dtcallagent.voiceinspection.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_robotagentprompt(
        self,
        request: dtcallagent_models.UpdateRobotagentpromptRequest,
    ) -> dtcallagent_models.UpdateRobotagentpromptResponse:
        """
        Description: 数小言支持提示词编辑
        Summary: 数小言支持提示词编辑
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_robotagentprompt_ex(request, headers, runtime)

    async def update_robotagentprompt_async(
        self,
        request: dtcallagent_models.UpdateRobotagentpromptRequest,
    ) -> dtcallagent_models.UpdateRobotagentpromptResponse:
        """
        Description: 数小言支持提示词编辑
        Summary: 数小言支持提示词编辑
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_robotagentprompt_ex_async(request, headers, runtime)

    def update_robotagentprompt_ex(
        self,
        request: dtcallagent_models.UpdateRobotagentpromptRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.UpdateRobotagentpromptResponse:
        """
        Description: 数小言支持提示词编辑
        Summary: 数小言支持提示词编辑
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.UpdateRobotagentpromptResponse(),
            self.do_request('1.0', 'antcloud.dtcallagent.robotagentprompt.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_robotagentprompt_ex_async(
        self,
        request: dtcallagent_models.UpdateRobotagentpromptRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> dtcallagent_models.UpdateRobotagentpromptResponse:
        """
        Description: 数小言支持提示词编辑
        Summary: 数小言支持提示词编辑
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            dtcallagent_models.UpdateRobotagentpromptResponse(),
            await self.do_request_async('1.0', 'antcloud.dtcallagent.robotagentprompt.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )
