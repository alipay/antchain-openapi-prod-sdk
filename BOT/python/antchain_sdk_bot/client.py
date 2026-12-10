# -*- coding: utf-8 -*-
# This file is auto-generated, don't edit it. Thanks.
import time

from Tea.exceptions import TeaException, UnretryableException
from Tea.request import TeaRequest
from Tea.core import TeaCore
from antchain_alipay_util.antchain_utils import AntchainUtils
from typing import Dict

from antchain_sdk_bot import models as bot_models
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
        config: bot_models.Config,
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
            # 版本范围边界定义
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
                    'sdk_version': '1.23.1',
                    '_prod_code': 'BOT',
                    '_prod_channel': 'undefined'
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
            # 版本范围边界定义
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
                    'sdk_version': '1.23.1',
                    '_prod_code': 'BOT',
                    '_prod_channel': 'undefined'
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

    def open_acec_contract(
        self,
        request: bot_models.OpenAcecContractRequest,
    ) -> bot_models.OpenAcecContractResponse:
        """
        Description: acec提供的SPI服务开通接口
        Summary: acec提供的SPI服务开通接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.open_acec_contract_ex(request, headers, runtime)

    async def open_acec_contract_async(
        self,
        request: bot_models.OpenAcecContractRequest,
    ) -> bot_models.OpenAcecContractResponse:
        """
        Description: acec提供的SPI服务开通接口
        Summary: acec提供的SPI服务开通接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.open_acec_contract_ex_async(request, headers, runtime)

    def open_acec_contract_ex(
        self,
        request: bot_models.OpenAcecContractRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OpenAcecContractResponse:
        """
        Description: acec提供的SPI服务开通接口
        Summary: acec提供的SPI服务开通接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OpenAcecContractResponse(),
            self.do_request('1.0', 'blockchain.bot.acec.contract.open', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def open_acec_contract_ex_async(
        self,
        request: bot_models.OpenAcecContractRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OpenAcecContractResponse:
        """
        Description: acec提供的SPI服务开通接口
        Summary: acec提供的SPI服务开通接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OpenAcecContractResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.acec.contract.open', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def stop_acec_contract(
        self,
        request: bot_models.StopAcecContractRequest,
    ) -> bot_models.StopAcecContractResponse:
        """
        Description: AI服务组提供的SPI服务停止接口
        Summary: acec提供的SPI服务停止接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.stop_acec_contract_ex(request, headers, runtime)

    async def stop_acec_contract_async(
        self,
        request: bot_models.StopAcecContractRequest,
    ) -> bot_models.StopAcecContractResponse:
        """
        Description: AI服务组提供的SPI服务停止接口
        Summary: acec提供的SPI服务停止接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.stop_acec_contract_ex_async(request, headers, runtime)

    def stop_acec_contract_ex(
        self,
        request: bot_models.StopAcecContractRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StopAcecContractResponse:
        """
        Description: AI服务组提供的SPI服务停止接口
        Summary: acec提供的SPI服务停止接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StopAcecContractResponse(),
            self.do_request('1.0', 'blockchain.bot.acec.contract.stop', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def stop_acec_contract_ex_async(
        self,
        request: bot_models.StopAcecContractRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StopAcecContractResponse:
        """
        Description: AI服务组提供的SPI服务停止接口
        Summary: acec提供的SPI服务停止接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StopAcecContractResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.acec.contract.stop', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def resume_acec_contract(
        self,
        request: bot_models.ResumeAcecContractRequest,
    ) -> bot_models.ResumeAcecContractResponse:
        """
        Description: acec提供的SPI服务复入接口
        Summary: acec提供的SPI服务复入接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.resume_acec_contract_ex(request, headers, runtime)

    async def resume_acec_contract_async(
        self,
        request: bot_models.ResumeAcecContractRequest,
    ) -> bot_models.ResumeAcecContractResponse:
        """
        Description: acec提供的SPI服务复入接口
        Summary: acec提供的SPI服务复入接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.resume_acec_contract_ex_async(request, headers, runtime)

    def resume_acec_contract_ex(
        self,
        request: bot_models.ResumeAcecContractRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ResumeAcecContractResponse:
        """
        Description: acec提供的SPI服务复入接口
        Summary: acec提供的SPI服务复入接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ResumeAcecContractResponse(),
            self.do_request('1.0', 'blockchain.bot.acec.contract.resume', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def resume_acec_contract_ex_async(
        self,
        request: bot_models.ResumeAcecContractRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ResumeAcecContractResponse:
        """
        Description: acec提供的SPI服务复入接口
        Summary: acec提供的SPI服务复入接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ResumeAcecContractResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.acec.contract.resume', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_lease_realperson(
        self,
        request: bot_models.CreateLeaseRealpersonRequest,
    ) -> bot_models.CreateLeaseRealpersonResponse:
        """
        Description: 租赁智能中心实人认证创建服务
        Summary: 租赁智能中心实人认证创建服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_lease_realperson_ex(request, headers, runtime)

    async def create_lease_realperson_async(
        self,
        request: bot_models.CreateLeaseRealpersonRequest,
    ) -> bot_models.CreateLeaseRealpersonResponse:
        """
        Description: 租赁智能中心实人认证创建服务
        Summary: 租赁智能中心实人认证创建服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_lease_realperson_ex_async(request, headers, runtime)

    def create_lease_realperson_ex(
        self,
        request: bot_models.CreateLeaseRealpersonRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateLeaseRealpersonResponse:
        """
        Description: 租赁智能中心实人认证创建服务
        Summary: 租赁智能中心实人认证创建服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateLeaseRealpersonResponse(),
            self.do_request('1.0', 'blockchain.bot.lease.realperson.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_lease_realperson_ex_async(
        self,
        request: bot_models.CreateLeaseRealpersonRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateLeaseRealpersonResponse:
        """
        Description: 租赁智能中心实人认证创建服务
        Summary: 租赁智能中心实人认证创建服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateLeaseRealpersonResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.lease.realperson.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_lease_realperson(
        self,
        request: bot_models.QueryLeaseRealpersonRequest,
    ) -> bot_models.QueryLeaseRealpersonResponse:
        """
        Description: 租赁智能中心实人认证查询服务
        Summary: 租赁智能中心实人认证查询服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_lease_realperson_ex(request, headers, runtime)

    async def query_lease_realperson_async(
        self,
        request: bot_models.QueryLeaseRealpersonRequest,
    ) -> bot_models.QueryLeaseRealpersonResponse:
        """
        Description: 租赁智能中心实人认证查询服务
        Summary: 租赁智能中心实人认证查询服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_lease_realperson_ex_async(request, headers, runtime)

    def query_lease_realperson_ex(
        self,
        request: bot_models.QueryLeaseRealpersonRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryLeaseRealpersonResponse:
        """
        Description: 租赁智能中心实人认证查询服务
        Summary: 租赁智能中心实人认证查询服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryLeaseRealpersonResponse(),
            self.do_request('1.0', 'blockchain.bot.lease.realperson.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_lease_realperson_ex_async(
        self,
        request: bot_models.QueryLeaseRealpersonRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryLeaseRealpersonResponse:
        """
        Description: 租赁智能中心实人认证查询服务
        Summary: 租赁智能中心实人认证查询服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryLeaseRealpersonResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.lease.realperson.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_lease_risk(
        self,
        request: bot_models.QueryLeaseRiskRequest,
    ) -> bot_models.QueryLeaseRiskResponse:
        """
        Description: 租赁智能中心风控查询服务
        Summary: 租赁智能中心风控查询服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_lease_risk_ex(request, headers, runtime)

    async def query_lease_risk_async(
        self,
        request: bot_models.QueryLeaseRiskRequest,
    ) -> bot_models.QueryLeaseRiskResponse:
        """
        Description: 租赁智能中心风控查询服务
        Summary: 租赁智能中心风控查询服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_lease_risk_ex_async(request, headers, runtime)

    def query_lease_risk_ex(
        self,
        request: bot_models.QueryLeaseRiskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryLeaseRiskResponse:
        """
        Description: 租赁智能中心风控查询服务
        Summary: 租赁智能中心风控查询服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryLeaseRiskResponse(),
            self.do_request('1.0', 'blockchain.bot.lease.risk.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_lease_risk_ex_async(
        self,
        request: bot_models.QueryLeaseRiskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryLeaseRiskResponse:
        """
        Description: 租赁智能中心风控查询服务
        Summary: 租赁智能中心风控查询服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryLeaseRiskResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.lease.risk.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_aiotdatalink_interface(
        self,
        request: bot_models.ExecAiotdatalinkInterfaceRequest,
    ) -> bot_models.ExecAiotdatalinkInterfaceResponse:
        """
        Description: 智能取数通用接口
        Summary: 智能取数通用接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_aiotdatalink_interface_ex(request, headers, runtime)

    async def exec_aiotdatalink_interface_async(
        self,
        request: bot_models.ExecAiotdatalinkInterfaceRequest,
    ) -> bot_models.ExecAiotdatalinkInterfaceResponse:
        """
        Description: 智能取数通用接口
        Summary: 智能取数通用接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_aiotdatalink_interface_ex_async(request, headers, runtime)

    def exec_aiotdatalink_interface_ex(
        self,
        request: bot_models.ExecAiotdatalinkInterfaceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecAiotdatalinkInterfaceResponse:
        """
        Description: 智能取数通用接口
        Summary: 智能取数通用接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecAiotdatalinkInterfaceResponse(),
            self.do_request('1.0', 'blockchain.bot.aiotdatalink.interface.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_aiotdatalink_interface_ex_async(
        self,
        request: bot_models.ExecAiotdatalinkInterfaceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecAiotdatalinkInterfaceResponse:
        """
        Description: 智能取数通用接口
        Summary: 智能取数通用接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecAiotdatalinkInterfaceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiotdatalink.interface.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def querycontract_aiotdatalink_antfinanceassistant(
        self,
        request: bot_models.QuerycontractAiotdatalinkAntfinanceassistantRequest,
    ) -> bot_models.QuerycontractAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
        Summary: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.querycontract_aiotdatalink_antfinanceassistant_ex(request, headers, runtime)

    async def querycontract_aiotdatalink_antfinanceassistant_async(
        self,
        request: bot_models.QuerycontractAiotdatalinkAntfinanceassistantRequest,
    ) -> bot_models.QuerycontractAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
        Summary: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.querycontract_aiotdatalink_antfinanceassistant_ex_async(request, headers, runtime)

    def querycontract_aiotdatalink_antfinanceassistant_ex(
        self,
        request: bot_models.QuerycontractAiotdatalinkAntfinanceassistantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QuerycontractAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
        Summary: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QuerycontractAiotdatalinkAntfinanceassistantResponse(),
            self.do_request('1.0', 'blockchain.bot.aiotdatalink.antfinanceassistant.querycontract', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def querycontract_aiotdatalink_antfinanceassistant_ex_async(
        self,
        request: bot_models.QuerycontractAiotdatalinkAntfinanceassistantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QuerycontractAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
        Summary: 蚂小财签约状态查询，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#ZHvWp
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QuerycontractAiotdatalinkAntfinanceassistantResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiotdatalink.antfinanceassistant.querycontract', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def signcontract_aiotdatalink_antfinanceassistant(
        self,
        request: bot_models.SigncontractAiotdatalinkAntfinanceassistantRequest,
    ) -> bot_models.SigncontractAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
        Summary: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.signcontract_aiotdatalink_antfinanceassistant_ex(request, headers, runtime)

    async def signcontract_aiotdatalink_antfinanceassistant_async(
        self,
        request: bot_models.SigncontractAiotdatalinkAntfinanceassistantRequest,
    ) -> bot_models.SigncontractAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
        Summary: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.signcontract_aiotdatalink_antfinanceassistant_ex_async(request, headers, runtime)

    def signcontract_aiotdatalink_antfinanceassistant_ex(
        self,
        request: bot_models.SigncontractAiotdatalinkAntfinanceassistantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SigncontractAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
        Summary: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SigncontractAiotdatalinkAntfinanceassistantResponse(),
            self.do_request('1.0', 'blockchain.bot.aiotdatalink.antfinanceassistant.signcontract', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def signcontract_aiotdatalink_antfinanceassistant_ex_async(
        self,
        request: bot_models.SigncontractAiotdatalinkAntfinanceassistantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SigncontractAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
        Summary: 蚂小财签约，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#bs3M4
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SigncontractAiotdatalinkAntfinanceassistantResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiotdatalink.antfinanceassistant.signcontract', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def chat_aiotdatalink_antfinanceassistant(
        self,
        request: bot_models.ChatAiotdatalinkAntfinanceassistantRequest,
    ) -> bot_models.ChatAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        Summary: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.chat_aiotdatalink_antfinanceassistant_ex(request, headers, runtime)

    async def chat_aiotdatalink_antfinanceassistant_async(
        self,
        request: bot_models.ChatAiotdatalinkAntfinanceassistantRequest,
    ) -> bot_models.ChatAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        Summary: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.chat_aiotdatalink_antfinanceassistant_ex_async(request, headers, runtime)

    def chat_aiotdatalink_antfinanceassistant_ex(
        self,
        request: bot_models.ChatAiotdatalinkAntfinanceassistantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ChatAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        Summary: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ChatAiotdatalinkAntfinanceassistantResponse(),
            self.do_request('1.0', 'blockchain.bot.aiotdatalink.antfinanceassistant.chat', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def chat_aiotdatalink_antfinanceassistant_ex_async(
        self,
        request: bot_models.ChatAiotdatalinkAntfinanceassistantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ChatAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        Summary: 蚂小财对话，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ChatAiotdatalinkAntfinanceassistantResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiotdatalink.antfinanceassistant.chat', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def streamchat_aiotdatalink_antfinanceassistant(
        self,
        request: bot_models.StreamchatAiotdatalinkAntfinanceassistantRequest,
    ) -> bot_models.StreamchatAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        Summary: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.streamchat_aiotdatalink_antfinanceassistant_ex(request, headers, runtime)

    async def streamchat_aiotdatalink_antfinanceassistant_async(
        self,
        request: bot_models.StreamchatAiotdatalinkAntfinanceassistantRequest,
    ) -> bot_models.StreamchatAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        Summary: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.streamchat_aiotdatalink_antfinanceassistant_ex_async(request, headers, runtime)

    def streamchat_aiotdatalink_antfinanceassistant_ex(
        self,
        request: bot_models.StreamchatAiotdatalinkAntfinanceassistantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StreamchatAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        Summary: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StreamchatAiotdatalinkAntfinanceassistantResponse(),
            self.do_request('1.0', 'blockchain.bot.aiotdatalink.antfinanceassistant.streamchat', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def streamchat_aiotdatalink_antfinanceassistant_ex_async(
        self,
        request: bot_models.StreamchatAiotdatalinkAntfinanceassistantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StreamchatAiotdatalinkAntfinanceassistantResponse:
        """
        Description: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        Summary: 蚂小财对话流式接口，参考RPC接口文档：https://yuque.antfin.com/pw3zzd/cplb7g/ghfep7wirmlxlg3u#nzb6S
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StreamchatAiotdatalinkAntfinanceassistantResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiotdatalink.antfinanceassistant.streamchat', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_aiotdatalink_askdata(
        self,
        request: bot_models.QueryAiotdatalinkAskdataRequest,
    ) -> bot_models.QueryAiotdatalinkAskdataResponse:
        """
        Description: 智能问数sse接口
        Summary: 智能问数sse接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_aiotdatalink_askdata_ex(request, headers, runtime)

    async def query_aiotdatalink_askdata_async(
        self,
        request: bot_models.QueryAiotdatalinkAskdataRequest,
    ) -> bot_models.QueryAiotdatalinkAskdataResponse:
        """
        Description: 智能问数sse接口
        Summary: 智能问数sse接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_aiotdatalink_askdata_ex_async(request, headers, runtime)

    def query_aiotdatalink_askdata_ex(
        self,
        request: bot_models.QueryAiotdatalinkAskdataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAiotdatalinkAskdataResponse:
        """
        Description: 智能问数sse接口
        Summary: 智能问数sse接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAiotdatalinkAskdataResponse(),
            self.do_request('1.0', 'blockchain.bot.aiotdatalink.askdata.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_aiotdatalink_askdata_ex_async(
        self,
        request: bot_models.QueryAiotdatalinkAskdataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAiotdatalinkAskdataResponse:
        """
        Description: 智能问数sse接口
        Summary: 智能问数sse接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAiotdatalinkAskdataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiotdatalink.askdata.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def chat_aiotdatalink_askdata(
        self,
        request: bot_models.ChatAiotdatalinkAskdataRequest,
    ) -> bot_models.ChatAiotdatalinkAskdataResponse:
        """
        Description: 智能问数chat 接口
        Summary: 智能问数chat 接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.chat_aiotdatalink_askdata_ex(request, headers, runtime)

    async def chat_aiotdatalink_askdata_async(
        self,
        request: bot_models.ChatAiotdatalinkAskdataRequest,
    ) -> bot_models.ChatAiotdatalinkAskdataResponse:
        """
        Description: 智能问数chat 接口
        Summary: 智能问数chat 接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.chat_aiotdatalink_askdata_ex_async(request, headers, runtime)

    def chat_aiotdatalink_askdata_ex(
        self,
        request: bot_models.ChatAiotdatalinkAskdataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ChatAiotdatalinkAskdataResponse:
        """
        Description: 智能问数chat 接口
        Summary: 智能问数chat 接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ChatAiotdatalinkAskdataResponse(),
            self.do_request('1.0', 'blockchain.bot.aiotdatalink.askdata.chat', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def chat_aiotdatalink_askdata_ex_async(
        self,
        request: bot_models.ChatAiotdatalinkAskdataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ChatAiotdatalinkAskdataResponse:
        """
        Description: 智能问数chat 接口
        Summary: 智能问数chat 接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ChatAiotdatalinkAskdataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiotdatalink.askdata.chat', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_xr_userticket(
        self,
        request: bot_models.CreateXrUserticketRequest,
    ) -> bot_models.CreateXrUserticketResponse:
        """
        Description: aiot-创建用户通行证
        Summary: aiot-创建用户通行证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_xr_userticket_ex(request, headers, runtime)

    async def create_xr_userticket_async(
        self,
        request: bot_models.CreateXrUserticketRequest,
    ) -> bot_models.CreateXrUserticketResponse:
        """
        Description: aiot-创建用户通行证
        Summary: aiot-创建用户通行证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_xr_userticket_ex_async(request, headers, runtime)

    def create_xr_userticket_ex(
        self,
        request: bot_models.CreateXrUserticketRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateXrUserticketResponse:
        """
        Description: aiot-创建用户通行证
        Summary: aiot-创建用户通行证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateXrUserticketResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.userticket.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_xr_userticket_ex_async(
        self,
        request: bot_models.CreateXrUserticketRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateXrUserticketResponse:
        """
        Description: aiot-创建用户通行证
        Summary: aiot-创建用户通行证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateXrUserticketResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.userticket.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_xr_xrticketpool(
        self,
        request: bot_models.ListXrXrticketpoolRequest,
    ) -> bot_models.ListXrXrticketpoolResponse:
        """
        Description: aiot-获取通行证资源池列表
        Summary: aiot-获取通行证资源池列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_xr_xrticketpool_ex(request, headers, runtime)

    async def list_xr_xrticketpool_async(
        self,
        request: bot_models.ListXrXrticketpoolRequest,
    ) -> bot_models.ListXrXrticketpoolResponse:
        """
        Description: aiot-获取通行证资源池列表
        Summary: aiot-获取通行证资源池列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_xr_xrticketpool_ex_async(request, headers, runtime)

    def list_xr_xrticketpool_ex(
        self,
        request: bot_models.ListXrXrticketpoolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListXrXrticketpoolResponse:
        """
        Description: aiot-获取通行证资源池列表
        Summary: aiot-获取通行证资源池列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListXrXrticketpoolResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.xrticketpool.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_xr_xrticketpool_ex_async(
        self,
        request: bot_models.ListXrXrticketpoolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListXrXrticketpoolResponse:
        """
        Description: aiot-获取通行证资源池列表
        Summary: aiot-获取通行证资源池列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListXrXrticketpoolResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.xrticketpool.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_xr_userticket(
        self,
        request: bot_models.PagequeryXrUserticketRequest,
    ) -> bot_models.PagequeryXrUserticketResponse:
        """
        Description: aiot-分页查询用户通行证
        Summary: aiot-分页查询用户通行证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_xr_userticket_ex(request, headers, runtime)

    async def pagequery_xr_userticket_async(
        self,
        request: bot_models.PagequeryXrUserticketRequest,
    ) -> bot_models.PagequeryXrUserticketResponse:
        """
        Description: aiot-分页查询用户通行证
        Summary: aiot-分页查询用户通行证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_xr_userticket_ex_async(request, headers, runtime)

    def pagequery_xr_userticket_ex(
        self,
        request: bot_models.PagequeryXrUserticketRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryXrUserticketResponse:
        """
        Description: aiot-分页查询用户通行证
        Summary: aiot-分页查询用户通行证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryXrUserticketResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.userticket.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_xr_userticket_ex_async(
        self,
        request: bot_models.PagequeryXrUserticketRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryXrUserticketResponse:
        """
        Description: aiot-分页查询用户通行证
        Summary: aiot-分页查询用户通行证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryXrUserticketResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.userticket.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_xr_userticket(
        self,
        request: bot_models.GetXrUserticketRequest,
    ) -> bot_models.GetXrUserticketResponse:
        """
        Description: aiot-查询用户通行证
        Summary: aiot-查询用户通行证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_xr_userticket_ex(request, headers, runtime)

    async def get_xr_userticket_async(
        self,
        request: bot_models.GetXrUserticketRequest,
    ) -> bot_models.GetXrUserticketResponse:
        """
        Description: aiot-查询用户通行证
        Summary: aiot-查询用户通行证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_xr_userticket_ex_async(request, headers, runtime)

    def get_xr_userticket_ex(
        self,
        request: bot_models.GetXrUserticketRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetXrUserticketResponse:
        """
        Description: aiot-查询用户通行证
        Summary: aiot-查询用户通行证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetXrUserticketResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.userticket.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_xr_userticket_ex_async(
        self,
        request: bot_models.GetXrUserticketRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetXrUserticketResponse:
        """
        Description: aiot-查询用户通行证
        Summary: aiot-查询用户通行证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetXrUserticketResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.userticket.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_xr_userticket(
        self,
        request: bot_models.OperateXrUserticketRequest,
    ) -> bot_models.OperateXrUserticketResponse:
        """
        Description: aiot-核销用户通行证
        Summary: aiot-核销用户通行证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_xr_userticket_ex(request, headers, runtime)

    async def operate_xr_userticket_async(
        self,
        request: bot_models.OperateXrUserticketRequest,
    ) -> bot_models.OperateXrUserticketResponse:
        """
        Description: aiot-核销用户通行证
        Summary: aiot-核销用户通行证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_xr_userticket_ex_async(request, headers, runtime)

    def operate_xr_userticket_ex(
        self,
        request: bot_models.OperateXrUserticketRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateXrUserticketResponse:
        """
        Description: aiot-核销用户通行证
        Summary: aiot-核销用户通行证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateXrUserticketResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.userticket.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_xr_userticket_ex_async(
        self,
        request: bot_models.OperateXrUserticketRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateXrUserticketResponse:
        """
        Description: aiot-核销用户通行证
        Summary: aiot-核销用户通行证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateXrUserticketResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.userticket.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_xr_resource(
        self,
        request: bot_models.ListXrResourceRequest,
    ) -> bot_models.ListXrResourceResponse:
        """
        Description: aiot-获取资源列表
        Summary: aiot-获取资源列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_xr_resource_ex(request, headers, runtime)

    async def list_xr_resource_async(
        self,
        request: bot_models.ListXrResourceRequest,
    ) -> bot_models.ListXrResourceResponse:
        """
        Description: aiot-获取资源列表
        Summary: aiot-获取资源列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_xr_resource_ex_async(request, headers, runtime)

    def list_xr_resource_ex(
        self,
        request: bot_models.ListXrResourceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListXrResourceResponse:
        """
        Description: aiot-获取资源列表
        Summary: aiot-获取资源列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListXrResourceResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.resource.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_xr_resource_ex_async(
        self,
        request: bot_models.ListXrResourceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListXrResourceResponse:
        """
        Description: aiot-获取资源列表
        Summary: aiot-获取资源列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListXrResourceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.resource.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_xr_xrverificationmodel(
        self,
        request: bot_models.PagequeryXrXrverificationmodelRequest,
    ) -> bot_models.PagequeryXrXrverificationmodelResponse:
        """
        Description: aiot-核销实例分页查询
        Summary: aiot-核销实例分页查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_xr_xrverificationmodel_ex(request, headers, runtime)

    async def pagequery_xr_xrverificationmodel_async(
        self,
        request: bot_models.PagequeryXrXrverificationmodelRequest,
    ) -> bot_models.PagequeryXrXrverificationmodelResponse:
        """
        Description: aiot-核销实例分页查询
        Summary: aiot-核销实例分页查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_xr_xrverificationmodel_ex_async(request, headers, runtime)

    def pagequery_xr_xrverificationmodel_ex(
        self,
        request: bot_models.PagequeryXrXrverificationmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryXrXrverificationmodelResponse:
        """
        Description: aiot-核销实例分页查询
        Summary: aiot-核销实例分页查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryXrXrverificationmodelResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.xrverificationmodel.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_xr_xrverificationmodel_ex_async(
        self,
        request: bot_models.PagequeryXrXrverificationmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryXrXrverificationmodelResponse:
        """
        Description: aiot-核销实例分页查询
        Summary: aiot-核销实例分页查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryXrXrverificationmodelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.xrverificationmodel.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_xr_customerdevice(
        self,
        request: bot_models.PagequeryXrCustomerdeviceRequest,
    ) -> bot_models.PagequeryXrCustomerdeviceResponse:
        """
        Description: aiot-客户对应设备分页查询
        Summary: aiot-客户对应设备分页查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_xr_customerdevice_ex(request, headers, runtime)

    async def pagequery_xr_customerdevice_async(
        self,
        request: bot_models.PagequeryXrCustomerdeviceRequest,
    ) -> bot_models.PagequeryXrCustomerdeviceResponse:
        """
        Description: aiot-客户对应设备分页查询
        Summary: aiot-客户对应设备分页查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_xr_customerdevice_ex_async(request, headers, runtime)

    def pagequery_xr_customerdevice_ex(
        self,
        request: bot_models.PagequeryXrCustomerdeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryXrCustomerdeviceResponse:
        """
        Description: aiot-客户对应设备分页查询
        Summary: aiot-客户对应设备分页查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryXrCustomerdeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.customerdevice.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_xr_customerdevice_ex_async(
        self,
        request: bot_models.PagequeryXrCustomerdeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryXrCustomerdeviceResponse:
        """
        Description: aiot-客户对应设备分页查询
        Summary: aiot-客户对应设备分页查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryXrCustomerdeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.customerdevice.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_xr_xrticketpool(
        self,
        request: bot_models.CreateXrXrticketpoolRequest,
    ) -> bot_models.CreateXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证创建
        Summary: aiot-xr通行证创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_xr_xrticketpool_ex(request, headers, runtime)

    async def create_xr_xrticketpool_async(
        self,
        request: bot_models.CreateXrXrticketpoolRequest,
    ) -> bot_models.CreateXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证创建
        Summary: aiot-xr通行证创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_xr_xrticketpool_ex_async(request, headers, runtime)

    def create_xr_xrticketpool_ex(
        self,
        request: bot_models.CreateXrXrticketpoolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证创建
        Summary: aiot-xr通行证创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateXrXrticketpoolResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.xrticketpool.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_xr_xrticketpool_ex_async(
        self,
        request: bot_models.CreateXrXrticketpoolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证创建
        Summary: aiot-xr通行证创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateXrXrticketpoolResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.xrticketpool.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_xr_xrticketpool(
        self,
        request: bot_models.UpdateXrXrticketpoolRequest,
    ) -> bot_models.UpdateXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证修改
        Summary: aiot-xr通行证修改
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_xr_xrticketpool_ex(request, headers, runtime)

    async def update_xr_xrticketpool_async(
        self,
        request: bot_models.UpdateXrXrticketpoolRequest,
    ) -> bot_models.UpdateXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证修改
        Summary: aiot-xr通行证修改
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_xr_xrticketpool_ex_async(request, headers, runtime)

    def update_xr_xrticketpool_ex(
        self,
        request: bot_models.UpdateXrXrticketpoolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证修改
        Summary: aiot-xr通行证修改
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateXrXrticketpoolResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.xrticketpool.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_xr_xrticketpool_ex_async(
        self,
        request: bot_models.UpdateXrXrticketpoolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证修改
        Summary: aiot-xr通行证修改
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateXrXrticketpoolResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.xrticketpool.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_xr_xrticketpool(
        self,
        request: bot_models.PagequeryXrXrticketpoolRequest,
    ) -> bot_models.PagequeryXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证分页查询
        Summary: aiot-xr通行证分页查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_xr_xrticketpool_ex(request, headers, runtime)

    async def pagequery_xr_xrticketpool_async(
        self,
        request: bot_models.PagequeryXrXrticketpoolRequest,
    ) -> bot_models.PagequeryXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证分页查询
        Summary: aiot-xr通行证分页查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_xr_xrticketpool_ex_async(request, headers, runtime)

    def pagequery_xr_xrticketpool_ex(
        self,
        request: bot_models.PagequeryXrXrticketpoolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证分页查询
        Summary: aiot-xr通行证分页查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryXrXrticketpoolResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.xrticketpool.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_xr_xrticketpool_ex_async(
        self,
        request: bot_models.PagequeryXrXrticketpoolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证分页查询
        Summary: aiot-xr通行证分页查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryXrXrticketpoolResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.xrticketpool.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def sync_device_screenstatus(
        self,
        request: bot_models.SyncDeviceScreenstatusRequest,
    ) -> bot_models.SyncDeviceScreenstatusResponse:
        """
        Description: aiot-同步设备屏幕状态
        Summary: aiot-同步设备屏幕状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.sync_device_screenstatus_ex(request, headers, runtime)

    async def sync_device_screenstatus_async(
        self,
        request: bot_models.SyncDeviceScreenstatusRequest,
    ) -> bot_models.SyncDeviceScreenstatusResponse:
        """
        Description: aiot-同步设备屏幕状态
        Summary: aiot-同步设备屏幕状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.sync_device_screenstatus_ex_async(request, headers, runtime)

    def sync_device_screenstatus_ex(
        self,
        request: bot_models.SyncDeviceScreenstatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncDeviceScreenstatusResponse:
        """
        Description: aiot-同步设备屏幕状态
        Summary: aiot-同步设备屏幕状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncDeviceScreenstatusResponse(),
            self.do_request('1.0', 'blockchain.bot.device.screenstatus.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def sync_device_screenstatus_ex_async(
        self,
        request: bot_models.SyncDeviceScreenstatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncDeviceScreenstatusResponse:
        """
        Description: aiot-同步设备屏幕状态
        Summary: aiot-同步设备屏幕状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncDeviceScreenstatusResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.screenstatus.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def batchcreate_xr_xrticketpool(
        self,
        request: bot_models.BatchcreateXrXrticketpoolRequest,
    ) -> bot_models.BatchcreateXrXrticketpoolResponse:
        """
        Description: xr通行证批量创建
        Summary: xr通行证批量创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.batchcreate_xr_xrticketpool_ex(request, headers, runtime)

    async def batchcreate_xr_xrticketpool_async(
        self,
        request: bot_models.BatchcreateXrXrticketpoolRequest,
    ) -> bot_models.BatchcreateXrXrticketpoolResponse:
        """
        Description: xr通行证批量创建
        Summary: xr通行证批量创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.batchcreate_xr_xrticketpool_ex_async(request, headers, runtime)

    def batchcreate_xr_xrticketpool_ex(
        self,
        request: bot_models.BatchcreateXrXrticketpoolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.BatchcreateXrXrticketpoolResponse:
        """
        Description: xr通行证批量创建
        Summary: xr通行证批量创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.BatchcreateXrXrticketpoolResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.xrticketpool.batchcreate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def batchcreate_xr_xrticketpool_ex_async(
        self,
        request: bot_models.BatchcreateXrXrticketpoolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.BatchcreateXrXrticketpoolResponse:
        """
        Description: xr通行证批量创建
        Summary: xr通行证批量创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.BatchcreateXrXrticketpoolResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.xrticketpool.batchcreate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_xr_xrverificationmodelinstance(
        self,
        request: bot_models.ListXrXrverificationmodelinstanceRequest,
    ) -> bot_models.ListXrXrverificationmodelinstanceResponse:
        """
        Description: aiot-获取资源实例列表
        Summary: aiot-获取资源实例列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_xr_xrverificationmodelinstance_ex(request, headers, runtime)

    async def list_xr_xrverificationmodelinstance_async(
        self,
        request: bot_models.ListXrXrverificationmodelinstanceRequest,
    ) -> bot_models.ListXrXrverificationmodelinstanceResponse:
        """
        Description: aiot-获取资源实例列表
        Summary: aiot-获取资源实例列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_xr_xrverificationmodelinstance_ex_async(request, headers, runtime)

    def list_xr_xrverificationmodelinstance_ex(
        self,
        request: bot_models.ListXrXrverificationmodelinstanceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListXrXrverificationmodelinstanceResponse:
        """
        Description: aiot-获取资源实例列表
        Summary: aiot-获取资源实例列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListXrXrverificationmodelinstanceResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.xrverificationmodelinstance.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_xr_xrverificationmodelinstance_ex_async(
        self,
        request: bot_models.ListXrXrverificationmodelinstanceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListXrXrverificationmodelinstanceResponse:
        """
        Description: aiot-获取资源实例列表
        Summary: aiot-获取资源实例列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListXrXrverificationmodelinstanceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.xrverificationmodelinstance.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def detail_xr_xrticketpool(
        self,
        request: bot_models.DetailXrXrticketpoolRequest,
    ) -> bot_models.DetailXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证详情查询
        Summary: aiot-xr通行证详情查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.detail_xr_xrticketpool_ex(request, headers, runtime)

    async def detail_xr_xrticketpool_async(
        self,
        request: bot_models.DetailXrXrticketpoolRequest,
    ) -> bot_models.DetailXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证详情查询
        Summary: aiot-xr通行证详情查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.detail_xr_xrticketpool_ex_async(request, headers, runtime)

    def detail_xr_xrticketpool_ex(
        self,
        request: bot_models.DetailXrXrticketpoolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DetailXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证详情查询
        Summary: aiot-xr通行证详情查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DetailXrXrticketpoolResponse(),
            self.do_request('1.0', 'blockchain.bot.xr.xrticketpool.detail', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def detail_xr_xrticketpool_ex_async(
        self,
        request: bot_models.DetailXrXrticketpoolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DetailXrXrticketpoolResponse:
        """
        Description: aiot-xr通行证详情查询
        Summary: aiot-xr通行证详情查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DetailXrXrticketpoolResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.xr.xrticketpool.detail', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_aiotnextbs_openapi(
        self,
        request: bot_models.OperateAiotnextbsOpenapiRequest,
    ) -> bot_models.OperateAiotnextbsOpenapiResponse:
        """
        Description: aiotnextbs-openApi操作
        Summary: aiotnextbs-openApi操作
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_aiotnextbs_openapi_ex(request, headers, runtime)

    async def operate_aiotnextbs_openapi_async(
        self,
        request: bot_models.OperateAiotnextbsOpenapiRequest,
    ) -> bot_models.OperateAiotnextbsOpenapiResponse:
        """
        Description: aiotnextbs-openApi操作
        Summary: aiotnextbs-openApi操作
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_aiotnextbs_openapi_ex_async(request, headers, runtime)

    def operate_aiotnextbs_openapi_ex(
        self,
        request: bot_models.OperateAiotnextbsOpenapiRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateAiotnextbsOpenapiResponse:
        """
        Description: aiotnextbs-openApi操作
        Summary: aiotnextbs-openApi操作
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateAiotnextbsOpenapiResponse(),
            self.do_request('1.0', 'blockchain.bot.aiotnextbs.openapi.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_aiotnextbs_openapi_ex_async(
        self,
        request: bot_models.OperateAiotnextbsOpenapiRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateAiotnextbsOpenapiResponse:
        """
        Description: aiotnextbs-openApi操作
        Summary: aiotnextbs-openApi操作
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateAiotnextbsOpenapiResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiotnextbs.openapi.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def set_energyproject_lightmode(
        self,
        request: bot_models.SetEnergyprojectLightmodeRequest,
    ) -> bot_models.SetEnergyprojectLightmodeResponse:
        """
        Description: aiotnext-节能项目设置照明模式
        Summary: aiotnext-节能项目设置照明模式
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.set_energyproject_lightmode_ex(request, headers, runtime)

    async def set_energyproject_lightmode_async(
        self,
        request: bot_models.SetEnergyprojectLightmodeRequest,
    ) -> bot_models.SetEnergyprojectLightmodeResponse:
        """
        Description: aiotnext-节能项目设置照明模式
        Summary: aiotnext-节能项目设置照明模式
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.set_energyproject_lightmode_ex_async(request, headers, runtime)

    def set_energyproject_lightmode_ex(
        self,
        request: bot_models.SetEnergyprojectLightmodeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SetEnergyprojectLightmodeResponse:
        """
        Description: aiotnext-节能项目设置照明模式
        Summary: aiotnext-节能项目设置照明模式
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SetEnergyprojectLightmodeResponse(),
            self.do_request('1.0', 'blockchain.bot.energyproject.lightmode.set', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def set_energyproject_lightmode_ex_async(
        self,
        request: bot_models.SetEnergyprojectLightmodeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SetEnergyprojectLightmodeResponse:
        """
        Description: aiotnext-节能项目设置照明模式
        Summary: aiotnext-节能项目设置照明模式
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SetEnergyprojectLightmodeResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.energyproject.lightmode.set', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def finish_trace_config(
        self,
        request: bot_models.FinishTraceConfigRequest,
    ) -> bot_models.FinishTraceConfigResponse:
        """
        Description: 私有化配置推送回告API
        Summary: 私有化配置推送回告API
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.finish_trace_config_ex(request, headers, runtime)

    async def finish_trace_config_async(
        self,
        request: bot_models.FinishTraceConfigRequest,
    ) -> bot_models.FinishTraceConfigResponse:
        """
        Description: 私有化配置推送回告API
        Summary: 私有化配置推送回告API
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.finish_trace_config_ex_async(request, headers, runtime)

    def finish_trace_config_ex(
        self,
        request: bot_models.FinishTraceConfigRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.FinishTraceConfigResponse:
        """
        Description: 私有化配置推送回告API
        Summary: 私有化配置推送回告API
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.FinishTraceConfigResponse(),
            self.do_request('1.0', 'blockchain.bot.trace.config.finish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def finish_trace_config_ex_async(
        self,
        request: bot_models.FinishTraceConfigRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.FinishTraceConfigResponse:
        """
        Description: 私有化配置推送回告API
        Summary: 私有化配置推送回告API
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.FinishTraceConfigResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.trace.config.finish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_bai_ocr(
        self,
        request: bot_models.QueryBaiOcrRequest,
    ) -> bot_models.QueryBaiOcrResponse:
        """
        Description: BAI提供的OCR服务接口
        Summary: BAI提供的OCR服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_bai_ocr_ex(request, headers, runtime)

    async def query_bai_ocr_async(
        self,
        request: bot_models.QueryBaiOcrRequest,
    ) -> bot_models.QueryBaiOcrResponse:
        """
        Description: BAI提供的OCR服务接口
        Summary: BAI提供的OCR服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_bai_ocr_ex_async(request, headers, runtime)

    def query_bai_ocr_ex(
        self,
        request: bot_models.QueryBaiOcrRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryBaiOcrResponse:
        """
        Description: BAI提供的OCR服务接口
        Summary: BAI提供的OCR服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryBaiOcrResponse(),
            self.do_request('1.0', 'blockchain.bot.bai.ocr.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_bai_ocr_ex_async(
        self,
        request: bot_models.QueryBaiOcrRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryBaiOcrResponse:
        """
        Description: BAI提供的OCR服务接口
        Summary: BAI提供的OCR服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryBaiOcrResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.bai.ocr.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_aiidentification_qrcode(
        self,
        request: bot_models.QueryAiidentificationQrcodeRequest,
    ) -> bot_models.QueryAiidentificationQrcodeResponse:
        """
        Description: AI二维码验真
        Summary: AI二维码验真
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_aiidentification_qrcode_ex(request, headers, runtime)

    async def query_aiidentification_qrcode_async(
        self,
        request: bot_models.QueryAiidentificationQrcodeRequest,
    ) -> bot_models.QueryAiidentificationQrcodeResponse:
        """
        Description: AI二维码验真
        Summary: AI二维码验真
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_aiidentification_qrcode_ex_async(request, headers, runtime)

    def query_aiidentification_qrcode_ex(
        self,
        request: bot_models.QueryAiidentificationQrcodeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAiidentificationQrcodeResponse:
        """
        Description: AI二维码验真
        Summary: AI二维码验真
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = bot_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='blockchain.bot.aiidentification.qrcode.query',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                query_aiidentification_qrcode_response = bot_models.QueryAiidentificationQrcodeResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return query_aiidentification_qrcode_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAiidentificationQrcodeResponse(),
            self.do_request('1.0', 'blockchain.bot.aiidentification.qrcode.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_aiidentification_qrcode_ex_async(
        self,
        request: bot_models.QueryAiidentificationQrcodeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAiidentificationQrcodeResponse:
        """
        Description: AI二维码验真
        Summary: AI二维码验真
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = bot_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='blockchain.bot.aiidentification.qrcode.query',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                query_aiidentification_qrcode_response = bot_models.QueryAiidentificationQrcodeResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return query_aiidentification_qrcode_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAiidentificationQrcodeResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiidentification.qrcode.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_aiidentification_goods(
        self,
        request: bot_models.QueryAiidentificationGoodsRequest,
    ) -> bot_models.QueryAiidentificationGoodsResponse:
        """
        Description: AI商品鉴定
        Summary: AI商品鉴定
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_aiidentification_goods_ex(request, headers, runtime)

    async def query_aiidentification_goods_async(
        self,
        request: bot_models.QueryAiidentificationGoodsRequest,
    ) -> bot_models.QueryAiidentificationGoodsResponse:
        """
        Description: AI商品鉴定
        Summary: AI商品鉴定
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_aiidentification_goods_ex_async(request, headers, runtime)

    def query_aiidentification_goods_ex(
        self,
        request: bot_models.QueryAiidentificationGoodsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAiidentificationGoodsResponse:
        """
        Description: AI商品鉴定
        Summary: AI商品鉴定
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAiidentificationGoodsResponse(),
            self.do_request('1.0', 'blockchain.bot.aiidentification.goods.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_aiidentification_goods_ex_async(
        self,
        request: bot_models.QueryAiidentificationGoodsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAiidentificationGoodsResponse:
        """
        Description: AI商品鉴定
        Summary: AI商品鉴定
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAiidentificationGoodsResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiidentification.goods.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def check_aiidentification_goodspoint(
        self,
        request: bot_models.CheckAiidentificationGoodspointRequest,
    ) -> bot_models.CheckAiidentificationGoodspointResponse:
        """
        Description: 商品鉴定点图片检测
        Summary: 商品鉴定点图片检测
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.check_aiidentification_goodspoint_ex(request, headers, runtime)

    async def check_aiidentification_goodspoint_async(
        self,
        request: bot_models.CheckAiidentificationGoodspointRequest,
    ) -> bot_models.CheckAiidentificationGoodspointResponse:
        """
        Description: 商品鉴定点图片检测
        Summary: 商品鉴定点图片检测
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.check_aiidentification_goodspoint_ex_async(request, headers, runtime)

    def check_aiidentification_goodspoint_ex(
        self,
        request: bot_models.CheckAiidentificationGoodspointRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CheckAiidentificationGoodspointResponse:
        """
        Description: 商品鉴定点图片检测
        Summary: 商品鉴定点图片检测
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CheckAiidentificationGoodspointResponse(),
            self.do_request('1.0', 'blockchain.bot.aiidentification.goodspoint.check', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def check_aiidentification_goodspoint_ex_async(
        self,
        request: bot_models.CheckAiidentificationGoodspointRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CheckAiidentificationGoodspointResponse:
        """
        Description: 商品鉴定点图片检测
        Summary: 商品鉴定点图片检测
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CheckAiidentificationGoodspointResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiidentification.goodspoint.check', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def check_aiidentification_qrcode(
        self,
        request: bot_models.CheckAiidentificationQrcodeRequest,
    ) -> bot_models.CheckAiidentificationQrcodeResponse:
        """
        Description: 溯源码比对服务
        Summary: AI溯源码验真
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.check_aiidentification_qrcode_ex(request, headers, runtime)

    async def check_aiidentification_qrcode_async(
        self,
        request: bot_models.CheckAiidentificationQrcodeRequest,
    ) -> bot_models.CheckAiidentificationQrcodeResponse:
        """
        Description: 溯源码比对服务
        Summary: AI溯源码验真
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.check_aiidentification_qrcode_ex_async(request, headers, runtime)

    def check_aiidentification_qrcode_ex(
        self,
        request: bot_models.CheckAiidentificationQrcodeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CheckAiidentificationQrcodeResponse:
        """
        Description: 溯源码比对服务
        Summary: AI溯源码验真
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CheckAiidentificationQrcodeResponse(),
            self.do_request('1.0', 'blockchain.bot.aiidentification.qrcode.check', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def check_aiidentification_qrcode_ex_async(
        self,
        request: bot_models.CheckAiidentificationQrcodeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CheckAiidentificationQrcodeResponse:
        """
        Description: 溯源码比对服务
        Summary: AI溯源码验真
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CheckAiidentificationQrcodeResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiidentification.qrcode.check', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_aiidentification_qrcode(
        self,
        request: bot_models.CreateAiidentificationQrcodeRequest,
    ) -> bot_models.CreateAiidentificationQrcodeResponse:
        """
        Description: 用于生成溯源防伪码
        Summary: 溯源防伪码生成接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_aiidentification_qrcode_ex(request, headers, runtime)

    async def create_aiidentification_qrcode_async(
        self,
        request: bot_models.CreateAiidentificationQrcodeRequest,
    ) -> bot_models.CreateAiidentificationQrcodeResponse:
        """
        Description: 用于生成溯源防伪码
        Summary: 溯源防伪码生成接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_aiidentification_qrcode_ex_async(request, headers, runtime)

    def create_aiidentification_qrcode_ex(
        self,
        request: bot_models.CreateAiidentificationQrcodeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateAiidentificationQrcodeResponse:
        """
        Description: 用于生成溯源防伪码
        Summary: 溯源防伪码生成接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateAiidentificationQrcodeResponse(),
            self.do_request('1.0', 'blockchain.bot.aiidentification.qrcode.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_aiidentification_qrcode_ex_async(
        self,
        request: bot_models.CreateAiidentificationQrcodeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateAiidentificationQrcodeResponse:
        """
        Description: 用于生成溯源防伪码
        Summary: 溯源防伪码生成接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateAiidentificationQrcodeResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiidentification.qrcode.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def verify_aiidentification_qrcode(
        self,
        request: bot_models.VerifyAiidentificationQrcodeRequest,
    ) -> bot_models.VerifyAiidentificationQrcodeResponse:
        """
        Description: B端二维码质检
        Summary: B端二维码质检
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.verify_aiidentification_qrcode_ex(request, headers, runtime)

    async def verify_aiidentification_qrcode_async(
        self,
        request: bot_models.VerifyAiidentificationQrcodeRequest,
    ) -> bot_models.VerifyAiidentificationQrcodeResponse:
        """
        Description: B端二维码质检
        Summary: B端二维码质检
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.verify_aiidentification_qrcode_ex_async(request, headers, runtime)

    def verify_aiidentification_qrcode_ex(
        self,
        request: bot_models.VerifyAiidentificationQrcodeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.VerifyAiidentificationQrcodeResponse:
        """
        Description: B端二维码质检
        Summary: B端二维码质检
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.VerifyAiidentificationQrcodeResponse(),
            self.do_request('1.0', 'blockchain.bot.aiidentification.qrcode.verify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def verify_aiidentification_qrcode_ex_async(
        self,
        request: bot_models.VerifyAiidentificationQrcodeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.VerifyAiidentificationQrcodeResponse:
        """
        Description: B端二维码质检
        Summary: B端二维码质检
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.VerifyAiidentificationQrcodeResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiidentification.qrcode.verify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_aiidentification_goodspoint(
        self,
        request: bot_models.QueryAiidentificationGoodspointRequest,
    ) -> bot_models.QueryAiidentificationGoodspointResponse:
        """
        Description: 商品鉴定
        Summary: 商品鉴定
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_aiidentification_goodspoint_ex(request, headers, runtime)

    async def query_aiidentification_goodspoint_async(
        self,
        request: bot_models.QueryAiidentificationGoodspointRequest,
    ) -> bot_models.QueryAiidentificationGoodspointResponse:
        """
        Description: 商品鉴定
        Summary: 商品鉴定
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_aiidentification_goodspoint_ex_async(request, headers, runtime)

    def query_aiidentification_goodspoint_ex(
        self,
        request: bot_models.QueryAiidentificationGoodspointRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAiidentificationGoodspointResponse:
        """
        Description: 商品鉴定
        Summary: 商品鉴定
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAiidentificationGoodspointResponse(),
            self.do_request('1.0', 'blockchain.bot.aiidentification.goodspoint.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_aiidentification_goodspoint_ex_async(
        self,
        request: bot_models.QueryAiidentificationGoodspointRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAiidentificationGoodspointResponse:
        """
        Description: 商品鉴定
        Summary: 商品鉴定
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAiidentificationGoodspointResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiidentification.goodspoint.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def register_aiidentification_goodsdigitalfingerprint(
        self,
        request: bot_models.RegisterAiidentificationGoodsdigitalfingerprintRequest,
    ) -> bot_models.RegisterAiidentificationGoodsdigitalfingerprintResponse:
        """
        Description: AI商品数字指纹注册
        Summary: AI数字指纹注册
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.register_aiidentification_goodsdigitalfingerprint_ex(request, headers, runtime)

    async def register_aiidentification_goodsdigitalfingerprint_async(
        self,
        request: bot_models.RegisterAiidentificationGoodsdigitalfingerprintRequest,
    ) -> bot_models.RegisterAiidentificationGoodsdigitalfingerprintResponse:
        """
        Description: AI商品数字指纹注册
        Summary: AI数字指纹注册
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.register_aiidentification_goodsdigitalfingerprint_ex_async(request, headers, runtime)

    def register_aiidentification_goodsdigitalfingerprint_ex(
        self,
        request: bot_models.RegisterAiidentificationGoodsdigitalfingerprintRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RegisterAiidentificationGoodsdigitalfingerprintResponse:
        """
        Description: AI商品数字指纹注册
        Summary: AI数字指纹注册
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RegisterAiidentificationGoodsdigitalfingerprintResponse(),
            self.do_request('1.0', 'blockchain.bot.aiidentification.goodsdigitalfingerprint.register', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def register_aiidentification_goodsdigitalfingerprint_ex_async(
        self,
        request: bot_models.RegisterAiidentificationGoodsdigitalfingerprintRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RegisterAiidentificationGoodsdigitalfingerprintResponse:
        """
        Description: AI商品数字指纹注册
        Summary: AI数字指纹注册
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RegisterAiidentificationGoodsdigitalfingerprintResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiidentification.goodsdigitalfingerprint.register', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def check_aiidentification_goodsdigitalfingerprint(
        self,
        request: bot_models.CheckAiidentificationGoodsdigitalfingerprintRequest,
    ) -> bot_models.CheckAiidentificationGoodsdigitalfingerprintResponse:
        """
        Description: AI商品数字指纹鉴定
        Summary: AI商品数字指纹鉴定
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.check_aiidentification_goodsdigitalfingerprint_ex(request, headers, runtime)

    async def check_aiidentification_goodsdigitalfingerprint_async(
        self,
        request: bot_models.CheckAiidentificationGoodsdigitalfingerprintRequest,
    ) -> bot_models.CheckAiidentificationGoodsdigitalfingerprintResponse:
        """
        Description: AI商品数字指纹鉴定
        Summary: AI商品数字指纹鉴定
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.check_aiidentification_goodsdigitalfingerprint_ex_async(request, headers, runtime)

    def check_aiidentification_goodsdigitalfingerprint_ex(
        self,
        request: bot_models.CheckAiidentificationGoodsdigitalfingerprintRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CheckAiidentificationGoodsdigitalfingerprintResponse:
        """
        Description: AI商品数字指纹鉴定
        Summary: AI商品数字指纹鉴定
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CheckAiidentificationGoodsdigitalfingerprintResponse(),
            self.do_request('1.0', 'blockchain.bot.aiidentification.goodsdigitalfingerprint.check', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def check_aiidentification_goodsdigitalfingerprint_ex_async(
        self,
        request: bot_models.CheckAiidentificationGoodsdigitalfingerprintRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CheckAiidentificationGoodsdigitalfingerprintResponse:
        """
        Description: AI商品数字指纹鉴定
        Summary: AI商品数字指纹鉴定
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CheckAiidentificationGoodsdigitalfingerprintResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiidentification.goodsdigitalfingerprint.check', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_aiidentification_qrcode(
        self,
        request: bot_models.GetAiidentificationQrcodeRequest,
    ) -> bot_models.GetAiidentificationQrcodeResponse:
        """
        Description: 识别票据上的二维码
        Summary: AI二维码识别
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_aiidentification_qrcode_ex(request, headers, runtime)

    async def get_aiidentification_qrcode_async(
        self,
        request: bot_models.GetAiidentificationQrcodeRequest,
    ) -> bot_models.GetAiidentificationQrcodeResponse:
        """
        Description: 识别票据上的二维码
        Summary: AI二维码识别
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_aiidentification_qrcode_ex_async(request, headers, runtime)

    def get_aiidentification_qrcode_ex(
        self,
        request: bot_models.GetAiidentificationQrcodeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetAiidentificationQrcodeResponse:
        """
        Description: 识别票据上的二维码
        Summary: AI二维码识别
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetAiidentificationQrcodeResponse(),
            self.do_request('1.0', 'blockchain.bot.aiidentification.qrcode.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_aiidentification_qrcode_ex_async(
        self,
        request: bot_models.GetAiidentificationQrcodeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetAiidentificationQrcodeResponse:
        """
        Description: 识别票据上的二维码
        Summary: AI二维码识别
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetAiidentificationQrcodeResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aiidentification.qrcode.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def start_agent_chat(
        self,
        request: bot_models.StartAgentChatRequest,
    ) -> bot_models.StartAgentChatResponse:
        """
        Description: 智能体流式对话接口
        Summary: 智能体流式对话接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.start_agent_chat_ex(request, headers, runtime)

    async def start_agent_chat_async(
        self,
        request: bot_models.StartAgentChatRequest,
    ) -> bot_models.StartAgentChatResponse:
        """
        Description: 智能体流式对话接口
        Summary: 智能体流式对话接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.start_agent_chat_ex_async(request, headers, runtime)

    def start_agent_chat_ex(
        self,
        request: bot_models.StartAgentChatRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartAgentChatResponse:
        """
        Description: 智能体流式对话接口
        Summary: 智能体流式对话接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartAgentChatResponse(),
            self.do_request('1.0', 'blockchain.bot.agent.chat.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def start_agent_chat_ex_async(
        self,
        request: bot_models.StartAgentChatRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartAgentChatResponse:
        """
        Description: 智能体流式对话接口
        Summary: 智能体流式对话接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartAgentChatResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.agent.chat.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def generate_mcp_token(
        self,
        request: bot_models.GenerateMcpTokenRequest,
    ) -> bot_models.GenerateMcpTokenResponse:
        """
        Description: mcp token生成
        Summary: mcp token生成
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.generate_mcp_token_ex(request, headers, runtime)

    async def generate_mcp_token_async(
        self,
        request: bot_models.GenerateMcpTokenRequest,
    ) -> bot_models.GenerateMcpTokenResponse:
        """
        Description: mcp token生成
        Summary: mcp token生成
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.generate_mcp_token_ex_async(request, headers, runtime)

    def generate_mcp_token_ex(
        self,
        request: bot_models.GenerateMcpTokenRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GenerateMcpTokenResponse:
        """
        Description: mcp token生成
        Summary: mcp token生成
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GenerateMcpTokenResponse(),
            self.do_request('1.0', 'blockchain.bot.mcp.token.generate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def generate_mcp_token_ex_async(
        self,
        request: bot_models.GenerateMcpTokenRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GenerateMcpTokenResponse:
        """
        Description: mcp token生成
        Summary: mcp token生成
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GenerateMcpTokenResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.mcp.token.generate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_ioa_agent(
        self,
        request: bot_models.QueryIoaAgentRequest,
    ) -> bot_models.QueryIoaAgentResponse:
        """
        Description: 获取智能体信息
        Summary: 获取智能体信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_ioa_agent_ex(request, headers, runtime)

    async def query_ioa_agent_async(
        self,
        request: bot_models.QueryIoaAgentRequest,
    ) -> bot_models.QueryIoaAgentResponse:
        """
        Description: 获取智能体信息
        Summary: 获取智能体信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_ioa_agent_ex_async(request, headers, runtime)

    def query_ioa_agent_ex(
        self,
        request: bot_models.QueryIoaAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIoaAgentResponse:
        """
        Description: 获取智能体信息
        Summary: 获取智能体信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIoaAgentResponse(),
            self.do_request('1.0', 'blockchain.bot.ioa.agent.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_ioa_agent_ex_async(
        self,
        request: bot_models.QueryIoaAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIoaAgentResponse:
        """
        Description: 获取智能体信息
        Summary: 获取智能体信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIoaAgentResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.ioa.agent.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def save_ioa_agent(
        self,
        request: bot_models.SaveIoaAgentRequest,
    ) -> bot_models.SaveIoaAgentResponse:
        """
        Description: 更新智能体信息
        Summary: 更新智能体信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.save_ioa_agent_ex(request, headers, runtime)

    async def save_ioa_agent_async(
        self,
        request: bot_models.SaveIoaAgentRequest,
    ) -> bot_models.SaveIoaAgentResponse:
        """
        Description: 更新智能体信息
        Summary: 更新智能体信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.save_ioa_agent_ex_async(request, headers, runtime)

    def save_ioa_agent_ex(
        self,
        request: bot_models.SaveIoaAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SaveIoaAgentResponse:
        """
        Description: 更新智能体信息
        Summary: 更新智能体信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SaveIoaAgentResponse(),
            self.do_request('1.0', 'blockchain.bot.ioa.agent.save', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def save_ioa_agent_ex_async(
        self,
        request: bot_models.SaveIoaAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SaveIoaAgentResponse:
        """
        Description: 更新智能体信息
        Summary: 更新智能体信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SaveIoaAgentResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.ioa.agent.save', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_ioa_templates(
        self,
        request: bot_models.QueryIoaTemplatesRequest,
    ) -> bot_models.QueryIoaTemplatesResponse:
        """
        Description: 查询用户可选的模板列表详情
        Summary: 查询用户可选的模板列表详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_ioa_templates_ex(request, headers, runtime)

    async def query_ioa_templates_async(
        self,
        request: bot_models.QueryIoaTemplatesRequest,
    ) -> bot_models.QueryIoaTemplatesResponse:
        """
        Description: 查询用户可选的模板列表详情
        Summary: 查询用户可选的模板列表详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_ioa_templates_ex_async(request, headers, runtime)

    def query_ioa_templates_ex(
        self,
        request: bot_models.QueryIoaTemplatesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIoaTemplatesResponse:
        """
        Description: 查询用户可选的模板列表详情
        Summary: 查询用户可选的模板列表详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIoaTemplatesResponse(),
            self.do_request('1.0', 'blockchain.bot.ioa.templates.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_ioa_templates_ex_async(
        self,
        request: bot_models.QueryIoaTemplatesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIoaTemplatesResponse:
        """
        Description: 查询用户可选的模板列表详情
        Summary: 查询用户可选的模板列表详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIoaTemplatesResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.ioa.templates.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_agentchat_history(
        self,
        request: bot_models.QueryAgentchatHistoryRequest,
    ) -> bot_models.QueryAgentchatHistoryResponse:
        """
        Description: 查询聊天记录
        Summary: 查询聊天记录
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_agentchat_history_ex(request, headers, runtime)

    async def query_agentchat_history_async(
        self,
        request: bot_models.QueryAgentchatHistoryRequest,
    ) -> bot_models.QueryAgentchatHistoryResponse:
        """
        Description: 查询聊天记录
        Summary: 查询聊天记录
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_agentchat_history_ex_async(request, headers, runtime)

    def query_agentchat_history_ex(
        self,
        request: bot_models.QueryAgentchatHistoryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAgentchatHistoryResponse:
        """
        Description: 查询聊天记录
        Summary: 查询聊天记录
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAgentchatHistoryResponse(),
            self.do_request('1.0', 'blockchain.bot.agentchat.history.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_agentchat_history_ex_async(
        self,
        request: bot_models.QueryAgentchatHistoryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAgentchatHistoryResponse:
        """
        Description: 查询聊天记录
        Summary: 查询聊天记录
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAgentchatHistoryResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.agentchat.history.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_agent_sessions(
        self,
        request: bot_models.QueryAgentSessionsRequest,
    ) -> bot_models.QueryAgentSessionsResponse:
        """
        Description: 查询 Session 列表
        Summary: 查询 Session 列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_agent_sessions_ex(request, headers, runtime)

    async def query_agent_sessions_async(
        self,
        request: bot_models.QueryAgentSessionsRequest,
    ) -> bot_models.QueryAgentSessionsResponse:
        """
        Description: 查询 Session 列表
        Summary: 查询 Session 列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_agent_sessions_ex_async(request, headers, runtime)

    def query_agent_sessions_ex(
        self,
        request: bot_models.QueryAgentSessionsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAgentSessionsResponse:
        """
        Description: 查询 Session 列表
        Summary: 查询 Session 列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAgentSessionsResponse(),
            self.do_request('1.0', 'blockchain.bot.agent.sessions.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_agent_sessions_ex_async(
        self,
        request: bot_models.QueryAgentSessionsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAgentSessionsResponse:
        """
        Description: 查询 Session 列表
        Summary: 查询 Session 列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAgentSessionsResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.agent.sessions.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotagent_aidevice(
        self,
        request: bot_models.QueryIotagentAideviceRequest,
    ) -> bot_models.QueryIotagentAideviceResponse:
        """
        Description: 查询ai设备可用状态
        Summary: 查询ai设备可用状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotagent_aidevice_ex(request, headers, runtime)

    async def query_iotagent_aidevice_async(
        self,
        request: bot_models.QueryIotagentAideviceRequest,
    ) -> bot_models.QueryIotagentAideviceResponse:
        """
        Description: 查询ai设备可用状态
        Summary: 查询ai设备可用状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotagent_aidevice_ex_async(request, headers, runtime)

    def query_iotagent_aidevice_ex(
        self,
        request: bot_models.QueryIotagentAideviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentAideviceResponse:
        """
        Description: 查询ai设备可用状态
        Summary: 查询ai设备可用状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentAideviceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.aidevice.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotagent_aidevice_ex_async(
        self,
        request: bot_models.QueryIotagentAideviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentAideviceResponse:
        """
        Description: 查询ai设备可用状态
        Summary: 查询ai设备可用状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentAideviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.aidevice.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotagent_thingmodelrange(
        self,
        request: bot_models.QueryIotagentThingmodelrangeRequest,
    ) -> bot_models.QueryIotagentThingmodelrangeResponse:
        """
        Description: 查询物模型上报数据时间范围
        Summary: 查询物模型上报数据时间范围
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotagent_thingmodelrange_ex(request, headers, runtime)

    async def query_iotagent_thingmodelrange_async(
        self,
        request: bot_models.QueryIotagentThingmodelrangeRequest,
    ) -> bot_models.QueryIotagentThingmodelrangeResponse:
        """
        Description: 查询物模型上报数据时间范围
        Summary: 查询物模型上报数据时间范围
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotagent_thingmodelrange_ex_async(request, headers, runtime)

    def query_iotagent_thingmodelrange_ex(
        self,
        request: bot_models.QueryIotagentThingmodelrangeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentThingmodelrangeResponse:
        """
        Description: 查询物模型上报数据时间范围
        Summary: 查询物模型上报数据时间范围
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentThingmodelrangeResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.thingmodelrange.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotagent_thingmodelrange_ex_async(
        self,
        request: bot_models.QueryIotagentThingmodelrangeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentThingmodelrangeResponse:
        """
        Description: 查询物模型上报数据时间范围
        Summary: 查询物模型上报数据时间范围
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentThingmodelrangeResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.thingmodelrange.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotagent_thingmodeldata(
        self,
        request: bot_models.QueryIotagentThingmodeldataRequest,
    ) -> bot_models.QueryIotagentThingmodeldataResponse:
        """
        Description: 查询物模型上报数据
        Summary: 查询物模型上报数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotagent_thingmodeldata_ex(request, headers, runtime)

    async def query_iotagent_thingmodeldata_async(
        self,
        request: bot_models.QueryIotagentThingmodeldataRequest,
    ) -> bot_models.QueryIotagentThingmodeldataResponse:
        """
        Description: 查询物模型上报数据
        Summary: 查询物模型上报数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotagent_thingmodeldata_ex_async(request, headers, runtime)

    def query_iotagent_thingmodeldata_ex(
        self,
        request: bot_models.QueryIotagentThingmodeldataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentThingmodeldataResponse:
        """
        Description: 查询物模型上报数据
        Summary: 查询物模型上报数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentThingmodeldataResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.thingmodeldata.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotagent_thingmodeldata_ex_async(
        self,
        request: bot_models.QueryIotagentThingmodeldataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentThingmodeldataResponse:
        """
        Description: 查询物模型上报数据
        Summary: 查询物模型上报数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentThingmodeldataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.thingmodeldata.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def getsignurl_iotagent_plugincontract(
        self,
        request: bot_models.GetsignurlIotagentPlugincontractRequest,
    ) -> bot_models.GetsignurlIotagentPlugincontractResponse:
        """
        Description: IoT智能体插件签约URL获取接口
        Summary: IoT智能体插件签约URL获取接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.getsignurl_iotagent_plugincontract_ex(request, headers, runtime)

    async def getsignurl_iotagent_plugincontract_async(
        self,
        request: bot_models.GetsignurlIotagentPlugincontractRequest,
    ) -> bot_models.GetsignurlIotagentPlugincontractResponse:
        """
        Description: IoT智能体插件签约URL获取接口
        Summary: IoT智能体插件签约URL获取接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.getsignurl_iotagent_plugincontract_ex_async(request, headers, runtime)

    def getsignurl_iotagent_plugincontract_ex(
        self,
        request: bot_models.GetsignurlIotagentPlugincontractRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetsignurlIotagentPlugincontractResponse:
        """
        Description: IoT智能体插件签约URL获取接口
        Summary: IoT智能体插件签约URL获取接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetsignurlIotagentPlugincontractResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.plugincontract.getsignurl', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def getsignurl_iotagent_plugincontract_ex_async(
        self,
        request: bot_models.GetsignurlIotagentPlugincontractRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetsignurlIotagentPlugincontractResponse:
        """
        Description: IoT智能体插件签约URL获取接口
        Summary: IoT智能体插件签约URL获取接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetsignurlIotagentPlugincontractResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.plugincontract.getsignurl', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotagent_plugincontract(
        self,
        request: bot_models.QueryIotagentPlugincontractRequest,
    ) -> bot_models.QueryIotagentPlugincontractResponse:
        """
        Description: IoT智能体插件签约查询接口
        Summary: IoT智能体插件签约查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotagent_plugincontract_ex(request, headers, runtime)

    async def query_iotagent_plugincontract_async(
        self,
        request: bot_models.QueryIotagentPlugincontractRequest,
    ) -> bot_models.QueryIotagentPlugincontractResponse:
        """
        Description: IoT智能体插件签约查询接口
        Summary: IoT智能体插件签约查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotagent_plugincontract_ex_async(request, headers, runtime)

    def query_iotagent_plugincontract_ex(
        self,
        request: bot_models.QueryIotagentPlugincontractRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentPlugincontractResponse:
        """
        Description: IoT智能体插件签约查询接口
        Summary: IoT智能体插件签约查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentPlugincontractResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.plugincontract.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotagent_plugincontract_ex_async(
        self,
        request: bot_models.QueryIotagentPlugincontractRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentPlugincontractResponse:
        """
        Description: IoT智能体插件签约查询接口
        Summary: IoT智能体插件签约查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentPlugincontractResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.plugincontract.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotagent_userid(
        self,
        request: bot_models.QueryIotagentUseridRequest,
    ) -> bot_models.QueryIotagentUseridResponse:
        """
        Description: 根据tenant获取tenant下的userId
        Summary: 根据tenant获取tenant下的userId
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotagent_userid_ex(request, headers, runtime)

    async def query_iotagent_userid_async(
        self,
        request: bot_models.QueryIotagentUseridRequest,
    ) -> bot_models.QueryIotagentUseridResponse:
        """
        Description: 根据tenant获取tenant下的userId
        Summary: 根据tenant获取tenant下的userId
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotagent_userid_ex_async(request, headers, runtime)

    def query_iotagent_userid_ex(
        self,
        request: bot_models.QueryIotagentUseridRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentUseridResponse:
        """
        Description: 根据tenant获取tenant下的userId
        Summary: 根据tenant获取tenant下的userId
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentUseridResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.userid.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotagent_userid_ex_async(
        self,
        request: bot_models.QueryIotagentUseridRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentUseridResponse:
        """
        Description: 根据tenant获取tenant下的userId
        Summary: 根据tenant获取tenant下的userId
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentUseridResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.userid.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotagent_feature(
        self,
        request: bot_models.QueryIotagentFeatureRequest,
    ) -> bot_models.QueryIotagentFeatureResponse:
        """
        Description: 根据tenant获取featureId
        Summary: 根据tenant获取featureId
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotagent_feature_ex(request, headers, runtime)

    async def query_iotagent_feature_async(
        self,
        request: bot_models.QueryIotagentFeatureRequest,
    ) -> bot_models.QueryIotagentFeatureResponse:
        """
        Description: 根据tenant获取featureId
        Summary: 根据tenant获取featureId
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotagent_feature_ex_async(request, headers, runtime)

    def query_iotagent_feature_ex(
        self,
        request: bot_models.QueryIotagentFeatureRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentFeatureResponse:
        """
        Description: 根据tenant获取featureId
        Summary: 根据tenant获取featureId
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentFeatureResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.feature.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotagent_feature_ex_async(
        self,
        request: bot_models.QueryIotagentFeatureRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentFeatureResponse:
        """
        Description: 根据tenant获取featureId
        Summary: 根据tenant获取featureId
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentFeatureResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.feature.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_iotagent_agent(
        self,
        request: bot_models.CreateIotagentAgentRequest,
    ) -> bot_models.CreateIotagentAgentResponse:
        """
        Description: 智能体创建
        Summary: 智能体创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_iotagent_agent_ex(request, headers, runtime)

    async def create_iotagent_agent_async(
        self,
        request: bot_models.CreateIotagentAgentRequest,
    ) -> bot_models.CreateIotagentAgentResponse:
        """
        Description: 智能体创建
        Summary: 智能体创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_iotagent_agent_ex_async(request, headers, runtime)

    def create_iotagent_agent_ex(
        self,
        request: bot_models.CreateIotagentAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotagentAgentResponse:
        """
        Description: 智能体创建
        Summary: 智能体创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotagentAgentResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.agent.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_iotagent_agent_ex_async(
        self,
        request: bot_models.CreateIotagentAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotagentAgentResponse:
        """
        Description: 智能体创建
        Summary: 智能体创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotagentAgentResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.agent.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_iotagent_agent(
        self,
        request: bot_models.UpdateIotagentAgentRequest,
    ) -> bot_models.UpdateIotagentAgentResponse:
        """
        Description: 智能体更新
        Summary: 智能体更新
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_iotagent_agent_ex(request, headers, runtime)

    async def update_iotagent_agent_async(
        self,
        request: bot_models.UpdateIotagentAgentRequest,
    ) -> bot_models.UpdateIotagentAgentResponse:
        """
        Description: 智能体更新
        Summary: 智能体更新
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_iotagent_agent_ex_async(request, headers, runtime)

    def update_iotagent_agent_ex(
        self,
        request: bot_models.UpdateIotagentAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotagentAgentResponse:
        """
        Description: 智能体更新
        Summary: 智能体更新
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotagentAgentResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.agent.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_iotagent_agent_ex_async(
        self,
        request: bot_models.UpdateIotagentAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotagentAgentResponse:
        """
        Description: 智能体更新
        Summary: 智能体更新
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotagentAgentResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.agent.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def delete_iotagent_agent(
        self,
        request: bot_models.DeleteIotagentAgentRequest,
    ) -> bot_models.DeleteIotagentAgentResponse:
        """
        Description: 智能体删除
        Summary: 智能体删除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.delete_iotagent_agent_ex(request, headers, runtime)

    async def delete_iotagent_agent_async(
        self,
        request: bot_models.DeleteIotagentAgentRequest,
    ) -> bot_models.DeleteIotagentAgentResponse:
        """
        Description: 智能体删除
        Summary: 智能体删除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.delete_iotagent_agent_ex_async(request, headers, runtime)

    def delete_iotagent_agent_ex(
        self,
        request: bot_models.DeleteIotagentAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotagentAgentResponse:
        """
        Description: 智能体删除
        Summary: 智能体删除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotagentAgentResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.agent.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def delete_iotagent_agent_ex_async(
        self,
        request: bot_models.DeleteIotagentAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotagentAgentResponse:
        """
        Description: 智能体删除
        Summary: 智能体删除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotagentAgentResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.agent.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotagent_agent(
        self,
        request: bot_models.ListIotagentAgentRequest,
    ) -> bot_models.ListIotagentAgentResponse:
        """
        Description: 智能体列表
        Summary: 智能体列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotagent_agent_ex(request, headers, runtime)

    async def list_iotagent_agent_async(
        self,
        request: bot_models.ListIotagentAgentRequest,
    ) -> bot_models.ListIotagentAgentResponse:
        """
        Description: 智能体列表
        Summary: 智能体列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotagent_agent_ex_async(request, headers, runtime)

    def list_iotagent_agent_ex(
        self,
        request: bot_models.ListIotagentAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotagentAgentResponse:
        """
        Description: 智能体列表
        Summary: 智能体列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotagentAgentResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.agent.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotagent_agent_ex_async(
        self,
        request: bot_models.ListIotagentAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotagentAgentResponse:
        """
        Description: 智能体列表
        Summary: 智能体列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotagentAgentResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.agent.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_iotagent_agentteam(
        self,
        request: bot_models.CreateIotagentAgentteamRequest,
    ) -> bot_models.CreateIotagentAgentteamResponse:
        """
        Description: 智能体团队创建
        Summary: 智能体团队创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_iotagent_agentteam_ex(request, headers, runtime)

    async def create_iotagent_agentteam_async(
        self,
        request: bot_models.CreateIotagentAgentteamRequest,
    ) -> bot_models.CreateIotagentAgentteamResponse:
        """
        Description: 智能体团队创建
        Summary: 智能体团队创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_iotagent_agentteam_ex_async(request, headers, runtime)

    def create_iotagent_agentteam_ex(
        self,
        request: bot_models.CreateIotagentAgentteamRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotagentAgentteamResponse:
        """
        Description: 智能体团队创建
        Summary: 智能体团队创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotagentAgentteamResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.agentteam.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_iotagent_agentteam_ex_async(
        self,
        request: bot_models.CreateIotagentAgentteamRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotagentAgentteamResponse:
        """
        Description: 智能体团队创建
        Summary: 智能体团队创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotagentAgentteamResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.agentteam.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_iotagent_agentteam(
        self,
        request: bot_models.UpdateIotagentAgentteamRequest,
    ) -> bot_models.UpdateIotagentAgentteamResponse:
        """
        Description: 智能体团队编辑
        Summary: 智能体团队编辑
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_iotagent_agentteam_ex(request, headers, runtime)

    async def update_iotagent_agentteam_async(
        self,
        request: bot_models.UpdateIotagentAgentteamRequest,
    ) -> bot_models.UpdateIotagentAgentteamResponse:
        """
        Description: 智能体团队编辑
        Summary: 智能体团队编辑
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_iotagent_agentteam_ex_async(request, headers, runtime)

    def update_iotagent_agentteam_ex(
        self,
        request: bot_models.UpdateIotagentAgentteamRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotagentAgentteamResponse:
        """
        Description: 智能体团队编辑
        Summary: 智能体团队编辑
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotagentAgentteamResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.agentteam.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_iotagent_agentteam_ex_async(
        self,
        request: bot_models.UpdateIotagentAgentteamRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotagentAgentteamResponse:
        """
        Description: 智能体团队编辑
        Summary: 智能体团队编辑
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotagentAgentteamResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.agentteam.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def detail_iotagent_agent(
        self,
        request: bot_models.DetailIotagentAgentRequest,
    ) -> bot_models.DetailIotagentAgentResponse:
        """
        Description: 智能体详情
        Summary: 智能体详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.detail_iotagent_agent_ex(request, headers, runtime)

    async def detail_iotagent_agent_async(
        self,
        request: bot_models.DetailIotagentAgentRequest,
    ) -> bot_models.DetailIotagentAgentResponse:
        """
        Description: 智能体详情
        Summary: 智能体详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.detail_iotagent_agent_ex_async(request, headers, runtime)

    def detail_iotagent_agent_ex(
        self,
        request: bot_models.DetailIotagentAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DetailIotagentAgentResponse:
        """
        Description: 智能体详情
        Summary: 智能体详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DetailIotagentAgentResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.agent.detail', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def detail_iotagent_agent_ex_async(
        self,
        request: bot_models.DetailIotagentAgentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DetailIotagentAgentResponse:
        """
        Description: 智能体详情
        Summary: 智能体详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DetailIotagentAgentResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.agent.detail', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_iotagent_session(
        self,
        request: bot_models.CreateIotagentSessionRequest,
    ) -> bot_models.CreateIotagentSessionResponse:
        """
        Description: session创建
        Summary: session创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_iotagent_session_ex(request, headers, runtime)

    async def create_iotagent_session_async(
        self,
        request: bot_models.CreateIotagentSessionRequest,
    ) -> bot_models.CreateIotagentSessionResponse:
        """
        Description: session创建
        Summary: session创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_iotagent_session_ex_async(request, headers, runtime)

    def create_iotagent_session_ex(
        self,
        request: bot_models.CreateIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotagentSessionResponse:
        """
        Description: session创建
        Summary: session创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotagentSessionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_iotagent_session_ex_async(
        self,
        request: bot_models.CreateIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotagentSessionResponse:
        """
        Description: session创建
        Summary: session创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotagentSessionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def rename_iotagent_session(
        self,
        request: bot_models.RenameIotagentSessionRequest,
    ) -> bot_models.RenameIotagentSessionResponse:
        """
        Description: seesion名字修改
        Summary: seesion名字修改
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.rename_iotagent_session_ex(request, headers, runtime)

    async def rename_iotagent_session_async(
        self,
        request: bot_models.RenameIotagentSessionRequest,
    ) -> bot_models.RenameIotagentSessionResponse:
        """
        Description: seesion名字修改
        Summary: seesion名字修改
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.rename_iotagent_session_ex_async(request, headers, runtime)

    def rename_iotagent_session_ex(
        self,
        request: bot_models.RenameIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RenameIotagentSessionResponse:
        """
        Description: seesion名字修改
        Summary: seesion名字修改
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RenameIotagentSessionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.rename', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def rename_iotagent_session_ex_async(
        self,
        request: bot_models.RenameIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RenameIotagentSessionResponse:
        """
        Description: seesion名字修改
        Summary: seesion名字修改
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RenameIotagentSessionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.rename', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def delete_iotagent_session(
        self,
        request: bot_models.DeleteIotagentSessionRequest,
    ) -> bot_models.DeleteIotagentSessionResponse:
        """
        Description: session删除
        Summary: session删除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.delete_iotagent_session_ex(request, headers, runtime)

    async def delete_iotagent_session_async(
        self,
        request: bot_models.DeleteIotagentSessionRequest,
    ) -> bot_models.DeleteIotagentSessionResponse:
        """
        Description: session删除
        Summary: session删除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.delete_iotagent_session_ex_async(request, headers, runtime)

    def delete_iotagent_session_ex(
        self,
        request: bot_models.DeleteIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotagentSessionResponse:
        """
        Description: session删除
        Summary: session删除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotagentSessionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def delete_iotagent_session_ex_async(
        self,
        request: bot_models.DeleteIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotagentSessionResponse:
        """
        Description: session删除
        Summary: session删除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotagentSessionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def history_iotagent_session(
        self,
        request: bot_models.HistoryIotagentSessionRequest,
    ) -> bot_models.HistoryIotagentSessionResponse:
        """
        Description: session对话历史
        Summary: session对话历史
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.history_iotagent_session_ex(request, headers, runtime)

    async def history_iotagent_session_async(
        self,
        request: bot_models.HistoryIotagentSessionRequest,
    ) -> bot_models.HistoryIotagentSessionResponse:
        """
        Description: session对话历史
        Summary: session对话历史
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.history_iotagent_session_ex_async(request, headers, runtime)

    def history_iotagent_session_ex(
        self,
        request: bot_models.HistoryIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.HistoryIotagentSessionResponse:
        """
        Description: session对话历史
        Summary: session对话历史
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.HistoryIotagentSessionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.history', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def history_iotagent_session_ex_async(
        self,
        request: bot_models.HistoryIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.HistoryIotagentSessionResponse:
        """
        Description: session对话历史
        Summary: session对话历史
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.HistoryIotagentSessionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.history', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotagent_session(
        self,
        request: bot_models.ListIotagentSessionRequest,
    ) -> bot_models.ListIotagentSessionResponse:
        """
        Description: session 列表
        Summary: session 列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotagent_session_ex(request, headers, runtime)

    async def list_iotagent_session_async(
        self,
        request: bot_models.ListIotagentSessionRequest,
    ) -> bot_models.ListIotagentSessionResponse:
        """
        Description: session 列表
        Summary: session 列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotagent_session_ex_async(request, headers, runtime)

    def list_iotagent_session_ex(
        self,
        request: bot_models.ListIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotagentSessionResponse:
        """
        Description: session 列表
        Summary: session 列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotagentSessionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotagent_session_ex_async(
        self,
        request: bot_models.ListIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotagentSessionResponse:
        """
        Description: session 列表
        Summary: session 列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotagentSessionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def chat_iotagent_session(
        self,
        request: bot_models.ChatIotagentSessionRequest,
    ) -> bot_models.ChatIotagentSessionResponse:
        """
        Description: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
        Summary: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.chat_iotagent_session_ex(request, headers, runtime)

    async def chat_iotagent_session_async(
        self,
        request: bot_models.ChatIotagentSessionRequest,
    ) -> bot_models.ChatIotagentSessionResponse:
        """
        Description: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
        Summary: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.chat_iotagent_session_ex_async(request, headers, runtime)

    def chat_iotagent_session_ex(
        self,
        request: bot_models.ChatIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ChatIotagentSessionResponse:
        """
        Description: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
        Summary: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ChatIotagentSessionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.chat', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def chat_iotagent_session_ex_async(
        self,
        request: bot_models.ChatIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ChatIotagentSessionResponse:
        """
        Description: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
        Summary: chat 新建/续接双模式（系分 §8.1 v5）：不带 resume 新建 Turn；带 resume 续接原 Turn，可仅补发输出或携 DECIDE/ANSWER/CANCEL 命令
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ChatIotagentSessionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.chat', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def interrupt_iotagent_session(
        self,
        request: bot_models.InterruptIotagentSessionRequest,
    ) -> bot_models.InterruptIotagentSessionResponse:
        """
        Description: 会话打断
        Summary: 会话打断
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.interrupt_iotagent_session_ex(request, headers, runtime)

    async def interrupt_iotagent_session_async(
        self,
        request: bot_models.InterruptIotagentSessionRequest,
    ) -> bot_models.InterruptIotagentSessionResponse:
        """
        Description: 会话打断
        Summary: 会话打断
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.interrupt_iotagent_session_ex_async(request, headers, runtime)

    def interrupt_iotagent_session_ex(
        self,
        request: bot_models.InterruptIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.InterruptIotagentSessionResponse:
        """
        Description: 会话打断
        Summary: 会话打断
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.InterruptIotagentSessionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.interrupt', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def interrupt_iotagent_session_ex_async(
        self,
        request: bot_models.InterruptIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.InterruptIotagentSessionResponse:
        """
        Description: 会话打断
        Summary: 会话打断
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.InterruptIotagentSessionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.interrupt', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_iotagent_message(
        self,
        request: bot_models.PushIotagentMessageRequest,
    ) -> bot_models.PushIotagentMessageResponse:
        """
        Description: 智能体消息/指令推送
        Summary: 智能体消息/指令推送
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_iotagent_message_ex(request, headers, runtime)

    async def push_iotagent_message_async(
        self,
        request: bot_models.PushIotagentMessageRequest,
    ) -> bot_models.PushIotagentMessageResponse:
        """
        Description: 智能体消息/指令推送
        Summary: 智能体消息/指令推送
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_iotagent_message_ex_async(request, headers, runtime)

    def push_iotagent_message_ex(
        self,
        request: bot_models.PushIotagentMessageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushIotagentMessageResponse:
        """
        Description: 智能体消息/指令推送
        Summary: 智能体消息/指令推送
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushIotagentMessageResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.message.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_iotagent_message_ex_async(
        self,
        request: bot_models.PushIotagentMessageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushIotagentMessageResponse:
        """
        Description: 智能体消息/指令推送
        Summary: 智能体消息/指令推送
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushIotagentMessageResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.message.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def querypushstatus_iotagent_message(
        self,
        request: bot_models.QuerypushstatusIotagentMessageRequest,
    ) -> bot_models.QuerypushstatusIotagentMessageResponse:
        """
        Description: 查询智能体消息/指令推送状态
        Summary: 查询智能体消息/指令推送状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.querypushstatus_iotagent_message_ex(request, headers, runtime)

    async def querypushstatus_iotagent_message_async(
        self,
        request: bot_models.QuerypushstatusIotagentMessageRequest,
    ) -> bot_models.QuerypushstatusIotagentMessageResponse:
        """
        Description: 查询智能体消息/指令推送状态
        Summary: 查询智能体消息/指令推送状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.querypushstatus_iotagent_message_ex_async(request, headers, runtime)

    def querypushstatus_iotagent_message_ex(
        self,
        request: bot_models.QuerypushstatusIotagentMessageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QuerypushstatusIotagentMessageResponse:
        """
        Description: 查询智能体消息/指令推送状态
        Summary: 查询智能体消息/指令推送状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QuerypushstatusIotagentMessageResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.message.querypushstatus', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def querypushstatus_iotagent_message_ex_async(
        self,
        request: bot_models.QuerypushstatusIotagentMessageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QuerypushstatusIotagentMessageResponse:
        """
        Description: 查询智能体消息/指令推送状态
        Summary: 查询智能体消息/指令推送状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QuerypushstatusIotagentMessageResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.message.querypushstatus', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def listfiles_iotagent_session(
        self,
        request: bot_models.ListfilesIotagentSessionRequest,
    ) -> bot_models.ListfilesIotagentSessionResponse:
        """
        Description: session下的文件列表
        Summary: session下的文件列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.listfiles_iotagent_session_ex(request, headers, runtime)

    async def listfiles_iotagent_session_async(
        self,
        request: bot_models.ListfilesIotagentSessionRequest,
    ) -> bot_models.ListfilesIotagentSessionResponse:
        """
        Description: session下的文件列表
        Summary: session下的文件列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.listfiles_iotagent_session_ex_async(request, headers, runtime)

    def listfiles_iotagent_session_ex(
        self,
        request: bot_models.ListfilesIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListfilesIotagentSessionResponse:
        """
        Description: session下的文件列表
        Summary: session下的文件列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListfilesIotagentSessionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.listfiles', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def listfiles_iotagent_session_ex_async(
        self,
        request: bot_models.ListfilesIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListfilesIotagentSessionResponse:
        """
        Description: session下的文件列表
        Summary: session下的文件列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListfilesIotagentSessionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.listfiles', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def fliedownload_iotagent_session(
        self,
        request: bot_models.FliedownloadIotagentSessionRequest,
    ) -> bot_models.FliedownloadIotagentSessionResponse:
        """
        Description: 文件下载
        Summary: 文件下载
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.fliedownload_iotagent_session_ex(request, headers, runtime)

    async def fliedownload_iotagent_session_async(
        self,
        request: bot_models.FliedownloadIotagentSessionRequest,
    ) -> bot_models.FliedownloadIotagentSessionResponse:
        """
        Description: 文件下载
        Summary: 文件下载
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.fliedownload_iotagent_session_ex_async(request, headers, runtime)

    def fliedownload_iotagent_session_ex(
        self,
        request: bot_models.FliedownloadIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.FliedownloadIotagentSessionResponse:
        """
        Description: 文件下载
        Summary: 文件下载
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.FliedownloadIotagentSessionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.fliedownload', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def fliedownload_iotagent_session_ex_async(
        self,
        request: bot_models.FliedownloadIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.FliedownloadIotagentSessionResponse:
        """
        Description: 文件下载
        Summary: 文件下载
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.FliedownloadIotagentSessionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.fliedownload', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def filepreview_iotagent_session(
        self,
        request: bot_models.FilepreviewIotagentSessionRequest,
    ) -> bot_models.FilepreviewIotagentSessionResponse:
        """
        Description: 文件预览
        Summary: 文件预览
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.filepreview_iotagent_session_ex(request, headers, runtime)

    async def filepreview_iotagent_session_async(
        self,
        request: bot_models.FilepreviewIotagentSessionRequest,
    ) -> bot_models.FilepreviewIotagentSessionResponse:
        """
        Description: 文件预览
        Summary: 文件预览
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.filepreview_iotagent_session_ex_async(request, headers, runtime)

    def filepreview_iotagent_session_ex(
        self,
        request: bot_models.FilepreviewIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.FilepreviewIotagentSessionResponse:
        """
        Description: 文件预览
        Summary: 文件预览
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.FilepreviewIotagentSessionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.filepreview', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def filepreview_iotagent_session_ex_async(
        self,
        request: bot_models.FilepreviewIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.FilepreviewIotagentSessionResponse:
        """
        Description: 文件预览
        Summary: 文件预览
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.FilepreviewIotagentSessionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.filepreview', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_iotagent_audioscribe(
        self,
        request: bot_models.PushIotagentAudioscribeRequest,
    ) -> bot_models.PushIotagentAudioscribeResponse:
        """
        Description: 插件接口
        Summary: 插件接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_iotagent_audioscribe_ex(request, headers, runtime)

    async def push_iotagent_audioscribe_async(
        self,
        request: bot_models.PushIotagentAudioscribeRequest,
    ) -> bot_models.PushIotagentAudioscribeResponse:
        """
        Description: 插件接口
        Summary: 插件接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_iotagent_audioscribe_ex_async(request, headers, runtime)

    def push_iotagent_audioscribe_ex(
        self,
        request: bot_models.PushIotagentAudioscribeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushIotagentAudioscribeResponse:
        """
        Description: 插件接口
        Summary: 插件接口
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = bot_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='blockchain.bot.iotagent.audioscribe.push',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                push_iotagent_audioscribe_response = bot_models.PushIotagentAudioscribeResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return push_iotagent_audioscribe_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushIotagentAudioscribeResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.audioscribe.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_iotagent_audioscribe_ex_async(
        self,
        request: bot_models.PushIotagentAudioscribeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushIotagentAudioscribeResponse:
        """
        Description: 插件接口
        Summary: 插件接口
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = bot_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='blockchain.bot.iotagent.audioscribe.push',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                push_iotagent_audioscribe_response = bot_models.PushIotagentAudioscribeResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return push_iotagent_audioscribe_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushIotagentAudioscribeResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.audioscribe.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_iotagent_plugin(
        self,
        request: bot_models.ExecIotagentPluginRequest,
    ) -> bot_models.ExecIotagentPluginResponse:
        """
        Description: 插件通用HTTP接口
        Summary: 插件通用HTTP接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_iotagent_plugin_ex(request, headers, runtime)

    async def exec_iotagent_plugin_async(
        self,
        request: bot_models.ExecIotagentPluginRequest,
    ) -> bot_models.ExecIotagentPluginResponse:
        """
        Description: 插件通用HTTP接口
        Summary: 插件通用HTTP接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_iotagent_plugin_ex_async(request, headers, runtime)

    def exec_iotagent_plugin_ex(
        self,
        request: bot_models.ExecIotagentPluginRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecIotagentPluginResponse:
        """
        Description: 插件通用HTTP接口
        Summary: 插件通用HTTP接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecIotagentPluginResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.plugin.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_iotagent_plugin_ex_async(
        self,
        request: bot_models.ExecIotagentPluginRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecIotagentPluginResponse:
        """
        Description: 插件通用HTTP接口
        Summary: 插件通用HTTP接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecIotagentPluginResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.plugin.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_iotagent_workspace(
        self,
        request: bot_models.PushIotagentWorkspaceRequest,
    ) -> bot_models.PushIotagentWorkspaceResponse:
        """
        Description: 文件上传
        Summary: 文件上传
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_iotagent_workspace_ex(request, headers, runtime)

    async def push_iotagent_workspace_async(
        self,
        request: bot_models.PushIotagentWorkspaceRequest,
    ) -> bot_models.PushIotagentWorkspaceResponse:
        """
        Description: 文件上传
        Summary: 文件上传
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_iotagent_workspace_ex_async(request, headers, runtime)

    def push_iotagent_workspace_ex(
        self,
        request: bot_models.PushIotagentWorkspaceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushIotagentWorkspaceResponse:
        """
        Description: 文件上传
        Summary: 文件上传
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushIotagentWorkspaceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.workspace.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_iotagent_workspace_ex_async(
        self,
        request: bot_models.PushIotagentWorkspaceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushIotagentWorkspaceResponse:
        """
        Description: 文件上传
        Summary: 文件上传
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushIotagentWorkspaceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.workspace.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def confirm_iotagent_workspace(
        self,
        request: bot_models.ConfirmIotagentWorkspaceRequest,
    ) -> bot_models.ConfirmIotagentWorkspaceResponse:
        """
        Description: 文件上传确认
        Summary: 文件上传确认
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.confirm_iotagent_workspace_ex(request, headers, runtime)

    async def confirm_iotagent_workspace_async(
        self,
        request: bot_models.ConfirmIotagentWorkspaceRequest,
    ) -> bot_models.ConfirmIotagentWorkspaceResponse:
        """
        Description: 文件上传确认
        Summary: 文件上传确认
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.confirm_iotagent_workspace_ex_async(request, headers, runtime)

    def confirm_iotagent_workspace_ex(
        self,
        request: bot_models.ConfirmIotagentWorkspaceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ConfirmIotagentWorkspaceResponse:
        """
        Description: 文件上传确认
        Summary: 文件上传确认
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ConfirmIotagentWorkspaceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.workspace.confirm', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def confirm_iotagent_workspace_ex_async(
        self,
        request: bot_models.ConfirmIotagentWorkspaceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ConfirmIotagentWorkspaceResponse:
        """
        Description: 文件上传确认
        Summary: 文件上传确认
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ConfirmIotagentWorkspaceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.workspace.confirm', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def status_iotagent_music(
        self,
        request: bot_models.StatusIotagentMusicRequest,
    ) -> bot_models.StatusIotagentMusicResponse:
        """
        Description: 查询设备的云音乐登录状态及用户/VIP 信息。
        Summary: 查询设备的云音乐登录状态及用户/VIP 信息。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.status_iotagent_music_ex(request, headers, runtime)

    async def status_iotagent_music_async(
        self,
        request: bot_models.StatusIotagentMusicRequest,
    ) -> bot_models.StatusIotagentMusicResponse:
        """
        Description: 查询设备的云音乐登录状态及用户/VIP 信息。
        Summary: 查询设备的云音乐登录状态及用户/VIP 信息。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.status_iotagent_music_ex_async(request, headers, runtime)

    def status_iotagent_music_ex(
        self,
        request: bot_models.StatusIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StatusIotagentMusicResponse:
        """
        Description: 查询设备的云音乐登录状态及用户/VIP 信息。
        Summary: 查询设备的云音乐登录状态及用户/VIP 信息。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StatusIotagentMusicResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.music.status', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def status_iotagent_music_ex_async(
        self,
        request: bot_models.StatusIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StatusIotagentMusicResponse:
        """
        Description: 查询设备的云音乐登录状态及用户/VIP 信息。
        Summary: 查询设备的云音乐登录状态及用户/VIP 信息。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StatusIotagentMusicResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.music.status', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def loginurl_iotagent_music(
        self,
        request: bot_models.LoginurlIotagentMusicRequest,
    ) -> bot_models.LoginurlIotagentMusicResponse:
        """
        Description: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
        Summary: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.loginurl_iotagent_music_ex(request, headers, runtime)

    async def loginurl_iotagent_music_async(
        self,
        request: bot_models.LoginurlIotagentMusicRequest,
    ) -> bot_models.LoginurlIotagentMusicResponse:
        """
        Description: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
        Summary: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.loginurl_iotagent_music_ex_async(request, headers, runtime)

    def loginurl_iotagent_music_ex(
        self,
        request: bot_models.LoginurlIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.LoginurlIotagentMusicResponse:
        """
        Description: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
        Summary: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.LoginurlIotagentMusicResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.music.loginurl', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def loginurl_iotagent_music_ex_async(
        self,
        request: bot_models.LoginurlIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.LoginurlIotagentMusicResponse:
        """
        Description: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
        Summary: 获取云音乐 H5 OAuth 登录 URL（用于设备端引导用户授权）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.LoginurlIotagentMusicResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.music.loginurl', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def playhistory_iotagent_music(
        self,
        request: bot_models.PlayhistoryIotagentMusicRequest,
    ) -> bot_models.PlayhistoryIotagentMusicResponse:
        """
        Description: 查询云音乐播放历史
        Summary: 查询云音乐播放历史
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.playhistory_iotagent_music_ex(request, headers, runtime)

    async def playhistory_iotagent_music_async(
        self,
        request: bot_models.PlayhistoryIotagentMusicRequest,
    ) -> bot_models.PlayhistoryIotagentMusicResponse:
        """
        Description: 查询云音乐播放历史
        Summary: 查询云音乐播放历史
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.playhistory_iotagent_music_ex_async(request, headers, runtime)

    def playhistory_iotagent_music_ex(
        self,
        request: bot_models.PlayhistoryIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PlayhistoryIotagentMusicResponse:
        """
        Description: 查询云音乐播放历史
        Summary: 查询云音乐播放历史
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PlayhistoryIotagentMusicResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.music.playhistory', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def playhistory_iotagent_music_ex_async(
        self,
        request: bot_models.PlayhistoryIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PlayhistoryIotagentMusicResponse:
        """
        Description: 查询云音乐播放历史
        Summary: 查询云音乐播放历史
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PlayhistoryIotagentMusicResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.music.playhistory', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def favorites_iotagent_music(
        self,
        request: bot_models.FavoritesIotagentMusicRequest,
    ) -> bot_models.FavoritesIotagentMusicResponse:
        """
        Description: 分页查询红心歌曲
        Summary: 分页查询红心歌曲
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.favorites_iotagent_music_ex(request, headers, runtime)

    async def favorites_iotagent_music_async(
        self,
        request: bot_models.FavoritesIotagentMusicRequest,
    ) -> bot_models.FavoritesIotagentMusicResponse:
        """
        Description: 分页查询红心歌曲
        Summary: 分页查询红心歌曲
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.favorites_iotagent_music_ex_async(request, headers, runtime)

    def favorites_iotagent_music_ex(
        self,
        request: bot_models.FavoritesIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.FavoritesIotagentMusicResponse:
        """
        Description: 分页查询红心歌曲
        Summary: 分页查询红心歌曲
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.FavoritesIotagentMusicResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.music.favorites', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def favorites_iotagent_music_ex_async(
        self,
        request: bot_models.FavoritesIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.FavoritesIotagentMusicResponse:
        """
        Description: 分页查询红心歌曲
        Summary: 分页查询红心歌曲
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.FavoritesIotagentMusicResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.music.favorites', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def lyrics_iotagent_music(
        self,
        request: bot_models.LyricsIotagentMusicRequest,
    ) -> bot_models.LyricsIotagentMusicResponse:
        """
        Description: 查询指定歌曲的歌词。
        Summary: 查询指定歌曲的歌词。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.lyrics_iotagent_music_ex(request, headers, runtime)

    async def lyrics_iotagent_music_async(
        self,
        request: bot_models.LyricsIotagentMusicRequest,
    ) -> bot_models.LyricsIotagentMusicResponse:
        """
        Description: 查询指定歌曲的歌词。
        Summary: 查询指定歌曲的歌词。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.lyrics_iotagent_music_ex_async(request, headers, runtime)

    def lyrics_iotagent_music_ex(
        self,
        request: bot_models.LyricsIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.LyricsIotagentMusicResponse:
        """
        Description: 查询指定歌曲的歌词。
        Summary: 查询指定歌曲的歌词。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.LyricsIotagentMusicResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.music.lyrics', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def lyrics_iotagent_music_ex_async(
        self,
        request: bot_models.LyricsIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.LyricsIotagentMusicResponse:
        """
        Description: 查询指定歌曲的歌词。
        Summary: 查询指定歌曲的歌词。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.LyricsIotagentMusicResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.music.lyrics', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def like_iotagent_music(
        self,
        request: bot_models.LikeIotagentMusicRequest,
    ) -> bot_models.LikeIotagentMusicResponse:
        """
        Description: 对一首歌进行红心/取消红心操作。
        Summary: 对一首歌进行红心/取消红心操作。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.like_iotagent_music_ex(request, headers, runtime)

    async def like_iotagent_music_async(
        self,
        request: bot_models.LikeIotagentMusicRequest,
    ) -> bot_models.LikeIotagentMusicResponse:
        """
        Description: 对一首歌进行红心/取消红心操作。
        Summary: 对一首歌进行红心/取消红心操作。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.like_iotagent_music_ex_async(request, headers, runtime)

    def like_iotagent_music_ex(
        self,
        request: bot_models.LikeIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.LikeIotagentMusicResponse:
        """
        Description: 对一首歌进行红心/取消红心操作。
        Summary: 对一首歌进行红心/取消红心操作。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.LikeIotagentMusicResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.music.like', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def like_iotagent_music_ex_async(
        self,
        request: bot_models.LikeIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.LikeIotagentMusicResponse:
        """
        Description: 对一首歌进行红心/取消红心操作。
        Summary: 对一首歌进行红心/取消红心操作。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.LikeIotagentMusicResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.music.like', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def logout_iotagent_music(
        self,
        request: bot_models.LogoutIotagentMusicRequest,
    ) -> bot_models.LogoutIotagentMusicResponse:
        """
        Description: 退出云音乐登录，清理 token
        Summary: 退出云音乐登录，清理 token
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.logout_iotagent_music_ex(request, headers, runtime)

    async def logout_iotagent_music_async(
        self,
        request: bot_models.LogoutIotagentMusicRequest,
    ) -> bot_models.LogoutIotagentMusicResponse:
        """
        Description: 退出云音乐登录，清理 token
        Summary: 退出云音乐登录，清理 token
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.logout_iotagent_music_ex_async(request, headers, runtime)

    def logout_iotagent_music_ex(
        self,
        request: bot_models.LogoutIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.LogoutIotagentMusicResponse:
        """
        Description: 退出云音乐登录，清理 token
        Summary: 退出云音乐登录，清理 token
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.LogoutIotagentMusicResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.music.logout', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def logout_iotagent_music_ex_async(
        self,
        request: bot_models.LogoutIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.LogoutIotagentMusicResponse:
        """
        Description: 退出云音乐登录，清理 token
        Summary: 退出云音乐登录，清理 token
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.LogoutIotagentMusicResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.music.logout', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def callback_iotagent_music(
        self,
        request: bot_models.CallbackIotagentMusicRequest,
    ) -> bot_models.CallbackIotagentMusicResponse:
        """
        Description: 云音乐回调接口
        Summary: 云音乐回调接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.callback_iotagent_music_ex(request, headers, runtime)

    async def callback_iotagent_music_async(
        self,
        request: bot_models.CallbackIotagentMusicRequest,
    ) -> bot_models.CallbackIotagentMusicResponse:
        """
        Description: 云音乐回调接口
        Summary: 云音乐回调接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.callback_iotagent_music_ex_async(request, headers, runtime)

    def callback_iotagent_music_ex(
        self,
        request: bot_models.CallbackIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CallbackIotagentMusicResponse:
        """
        Description: 云音乐回调接口
        Summary: 云音乐回调接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CallbackIotagentMusicResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.music.callback', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def callback_iotagent_music_ex_async(
        self,
        request: bot_models.CallbackIotagentMusicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CallbackIotagentMusicResponse:
        """
        Description: 云音乐回调接口
        Summary: 云音乐回调接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CallbackIotagentMusicResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.music.callback', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def usage_iotagent_session(
        self,
        request: bot_models.UsageIotagentSessionRequest,
    ) -> bot_models.UsageIotagentSessionResponse:
        """
        Description: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
        Summary: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.usage_iotagent_session_ex(request, headers, runtime)

    async def usage_iotagent_session_async(
        self,
        request: bot_models.UsageIotagentSessionRequest,
    ) -> bot_models.UsageIotagentSessionResponse:
        """
        Description: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
        Summary: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.usage_iotagent_session_ex_async(request, headers, runtime)

    def usage_iotagent_session_ex(
        self,
        request: bot_models.UsageIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UsageIotagentSessionResponse:
        """
        Description: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
        Summary: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UsageIotagentSessionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.usage', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def usage_iotagent_session_ex_async(
        self,
        request: bot_models.UsageIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UsageIotagentSessionResponse:
        """
        Description: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
        Summary: 查询会话用量（按 sessionId 聚合  usage 记录，返回会话总量 + 轮次明细分页）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UsageIotagentSessionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.usage', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def action_iotagent_sessioncontext(
        self,
        request: bot_models.ActionIotagentSessioncontextRequest,
    ) -> bot_models.ActionIotagentSessioncontextResponse:
        """
        Description: 会话上下文处理操作
        Summary: 会话上下文处理操作
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.action_iotagent_sessioncontext_ex(request, headers, runtime)

    async def action_iotagent_sessioncontext_async(
        self,
        request: bot_models.ActionIotagentSessioncontextRequest,
    ) -> bot_models.ActionIotagentSessioncontextResponse:
        """
        Description: 会话上下文处理操作
        Summary: 会话上下文处理操作
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.action_iotagent_sessioncontext_ex_async(request, headers, runtime)

    def action_iotagent_sessioncontext_ex(
        self,
        request: bot_models.ActionIotagentSessioncontextRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ActionIotagentSessioncontextResponse:
        """
        Description: 会话上下文处理操作
        Summary: 会话上下文处理操作
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ActionIotagentSessioncontextResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.sessioncontext.action', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def action_iotagent_sessioncontext_ex_async(
        self,
        request: bot_models.ActionIotagentSessioncontextRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ActionIotagentSessioncontextResponse:
        """
        Description: 会话上下文处理操作
        Summary: 会话上下文处理操作
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ActionIotagentSessioncontextResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.sessioncontext.action', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotagent_sessioncontextaction(
        self,
        request: bot_models.QueryIotagentSessioncontextactionRequest,
    ) -> bot_models.QueryIotagentSessioncontextactionResponse:
        """
        Description: 查询上下文压缩操作结果
        Summary: 查询上下文压缩操作结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotagent_sessioncontextaction_ex(request, headers, runtime)

    async def query_iotagent_sessioncontextaction_async(
        self,
        request: bot_models.QueryIotagentSessioncontextactionRequest,
    ) -> bot_models.QueryIotagentSessioncontextactionResponse:
        """
        Description: 查询上下文压缩操作结果
        Summary: 查询上下文压缩操作结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotagent_sessioncontextaction_ex_async(request, headers, runtime)

    def query_iotagent_sessioncontextaction_ex(
        self,
        request: bot_models.QueryIotagentSessioncontextactionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentSessioncontextactionResponse:
        """
        Description: 查询上下文压缩操作结果
        Summary: 查询上下文压缩操作结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentSessioncontextactionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.sessioncontextaction.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotagent_sessioncontextaction_ex_async(
        self,
        request: bot_models.QueryIotagentSessioncontextactionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentSessioncontextactionResponse:
        """
        Description: 查询上下文压缩操作结果
        Summary: 查询上下文压缩操作结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentSessioncontextactionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.sessioncontextaction.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_agent_dailysummary(
        self,
        request: bot_models.QueryAgentDailysummaryRequest,
    ) -> bot_models.QueryAgentDailysummaryResponse:
        """
        Description: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
        Summary: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_agent_dailysummary_ex(request, headers, runtime)

    async def query_agent_dailysummary_async(
        self,
        request: bot_models.QueryAgentDailysummaryRequest,
    ) -> bot_models.QueryAgentDailysummaryResponse:
        """
        Description: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
        Summary: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_agent_dailysummary_ex_async(request, headers, runtime)

    def query_agent_dailysummary_ex(
        self,
        request: bot_models.QueryAgentDailysummaryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAgentDailysummaryResponse:
        """
        Description: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
        Summary: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAgentDailysummaryResponse(),
            self.do_request('1.0', 'blockchain.bot.agent.dailysummary.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_agent_dailysummary_ex_async(
        self,
        request: bot_models.QueryAgentDailysummaryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAgentDailysummaryResponse:
        """
        Description: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
        Summary: 查询智能体指定日期的聊天总结（只读，不触发生成；content 为空表示尚未生成或当日无对话）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAgentDailysummaryResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.agent.dailysummary.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def generate_agent_dailysummary(
        self,
        request: bot_models.GenerateAgentDailysummaryRequest,
    ) -> bot_models.GenerateAgentDailysummaryResponse:
        """
        Description: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
        Summary: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.generate_agent_dailysummary_ex(request, headers, runtime)

    async def generate_agent_dailysummary_async(
        self,
        request: bot_models.GenerateAgentDailysummaryRequest,
    ) -> bot_models.GenerateAgentDailysummaryResponse:
        """
        Description: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
        Summary: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.generate_agent_dailysummary_ex_async(request, headers, runtime)

    def generate_agent_dailysummary_ex(
        self,
        request: bot_models.GenerateAgentDailysummaryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GenerateAgentDailysummaryResponse:
        """
        Description: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
        Summary: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GenerateAgentDailysummaryResponse(),
            self.do_request('1.0', 'blockchain.bot.agent.dailysummary.generate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def generate_agent_dailysummary_ex_async(
        self,
        request: bot_models.GenerateAgentDailysummaryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GenerateAgentDailysummaryResponse:
        """
        Description: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
        Summary: 触发智能体指定日期的聊天总结生成（异步受理，立即返回；同一智能体同一天 60 秒内重复触发只生成一次，生成结果通过 daily summary 查询接口获取）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GenerateAgentDailysummaryResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.agent.dailysummary.generate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_askdata_source(
        self,
        request: bot_models.ExecAskdataSourceRequest,
    ) -> bot_models.ExecAskdataSourceResponse:
        """
        Description: 智能问数执行查询OB/STARROCKS 接口
        Summary: 智能问数执行查询OB/STARROCKS 接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_askdata_source_ex(request, headers, runtime)

    async def exec_askdata_source_async(
        self,
        request: bot_models.ExecAskdataSourceRequest,
    ) -> bot_models.ExecAskdataSourceResponse:
        """
        Description: 智能问数执行查询OB/STARROCKS 接口
        Summary: 智能问数执行查询OB/STARROCKS 接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_askdata_source_ex_async(request, headers, runtime)

    def exec_askdata_source_ex(
        self,
        request: bot_models.ExecAskdataSourceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecAskdataSourceResponse:
        """
        Description: 智能问数执行查询OB/STARROCKS 接口
        Summary: 智能问数执行查询OB/STARROCKS 接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecAskdataSourceResponse(),
            self.do_request('1.0', 'blockchain.bot.askdata.source.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_askdata_source_ex_async(
        self,
        request: bot_models.ExecAskdataSourceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecAskdataSourceResponse:
        """
        Description: 智能问数执行查询OB/STARROCKS 接口
        Summary: 智能问数执行查询OB/STARROCKS 接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecAskdataSourceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.askdata.source.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_askdata_source(
        self,
        request: bot_models.QueryAskdataSourceRequest,
    ) -> bot_models.QueryAskdataSourceResponse:
        """
        Description: 问数查询数据信息
        Summary: 问数查询数据信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_askdata_source_ex(request, headers, runtime)

    async def query_askdata_source_async(
        self,
        request: bot_models.QueryAskdataSourceRequest,
    ) -> bot_models.QueryAskdataSourceResponse:
        """
        Description: 问数查询数据信息
        Summary: 问数查询数据信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_askdata_source_ex_async(request, headers, runtime)

    def query_askdata_source_ex(
        self,
        request: bot_models.QueryAskdataSourceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAskdataSourceResponse:
        """
        Description: 问数查询数据信息
        Summary: 问数查询数据信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAskdataSourceResponse(),
            self.do_request('1.0', 'blockchain.bot.askdata.source.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_askdata_source_ex_async(
        self,
        request: bot_models.QueryAskdataSourceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAskdataSourceResponse:
        """
        Description: 问数查询数据信息
        Summary: 问数查询数据信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAskdataSourceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.askdata.source.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def trajectory_iotagent_session(
        self,
        request: bot_models.TrajectoryIotagentSessionRequest,
    ) -> bot_models.TrajectoryIotagentSessionResponse:
        """
        Description: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
        Summary: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.trajectory_iotagent_session_ex(request, headers, runtime)

    async def trajectory_iotagent_session_async(
        self,
        request: bot_models.TrajectoryIotagentSessionRequest,
    ) -> bot_models.TrajectoryIotagentSessionResponse:
        """
        Description: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
        Summary: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.trajectory_iotagent_session_ex_async(request, headers, runtime)

    def trajectory_iotagent_session_ex(
        self,
        request: bot_models.TrajectoryIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.TrajectoryIotagentSessionResponse:
        """
        Description: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
        Summary: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.TrajectoryIotagentSessionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.trajectory', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def trajectory_iotagent_session_ex_async(
        self,
        request: bot_models.TrajectoryIotagentSessionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.TrajectoryIotagentSessionResponse:
        """
        Description: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
        Summary: 查询会话执行轨迹索引，按作用域返回轮次列表、诊断摘要和统计计数
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.TrajectoryIotagentSessionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.trajectory', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def steps_iotagent_session_trajectory(
        self,
        request: bot_models.StepsIotagentSessionTrajectoryRequest,
    ) -> bot_models.StepsIotagentSessionTrajectoryResponse:
        """
        Description: 查询单轮/操作的执行步骤详情，展开执行树
        Summary: 查询单轮/操作的执行步骤详情，展开执行树
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.steps_iotagent_session_trajectory_ex(request, headers, runtime)

    async def steps_iotagent_session_trajectory_async(
        self,
        request: bot_models.StepsIotagentSessionTrajectoryRequest,
    ) -> bot_models.StepsIotagentSessionTrajectoryResponse:
        """
        Description: 查询单轮/操作的执行步骤详情，展开执行树
        Summary: 查询单轮/操作的执行步骤详情，展开执行树
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.steps_iotagent_session_trajectory_ex_async(request, headers, runtime)

    def steps_iotagent_session_trajectory_ex(
        self,
        request: bot_models.StepsIotagentSessionTrajectoryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StepsIotagentSessionTrajectoryResponse:
        """
        Description: 查询单轮/操作的执行步骤详情，展开执行树
        Summary: 查询单轮/操作的执行步骤详情，展开执行树
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StepsIotagentSessionTrajectoryResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.trajectory.steps', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def steps_iotagent_session_trajectory_ex_async(
        self,
        request: bot_models.StepsIotagentSessionTrajectoryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StepsIotagentSessionTrajectoryResponse:
        """
        Description: 查询单轮/操作的执行步骤详情，展开执行树
        Summary: 查询单轮/操作的执行步骤详情，展开执行树
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StepsIotagentSessionTrajectoryResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.trajectory.steps', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def uploadurl_iotagent_files(
        self,
        request: bot_models.UploadurlIotagentFilesRequest,
    ) -> bot_models.UploadurlIotagentFilesResponse:
        """
        Description: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
        Summary: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.uploadurl_iotagent_files_ex(request, headers, runtime)

    async def uploadurl_iotagent_files_async(
        self,
        request: bot_models.UploadurlIotagentFilesRequest,
    ) -> bot_models.UploadurlIotagentFilesResponse:
        """
        Description: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
        Summary: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.uploadurl_iotagent_files_ex_async(request, headers, runtime)

    def uploadurl_iotagent_files_ex(
        self,
        request: bot_models.UploadurlIotagentFilesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UploadurlIotagentFilesResponse:
        """
        Description: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
        Summary: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UploadurlIotagentFilesResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.files.uploadurl', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def uploadurl_iotagent_files_ex_async(
        self,
        request: bot_models.UploadurlIotagentFilesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UploadurlIotagentFilesResponse:
        """
        Description: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
        Summary: 文件上传地址签发（预签名 PUT 直传 OSS）；scene=SESSION_FILE 会话附件 / SKILL_PACKAGE 租户暂存（SKILL 上传复用）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UploadurlIotagentFilesResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.files.uploadurl', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def confirm_iotagent_files(
        self,
        request: bot_models.ConfirmIotagentFilesRequest,
    ) -> bot_models.ConfirmIotagentFilesResponse:
        """
        Description: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
        Summary: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.confirm_iotagent_files_ex(request, headers, runtime)

    async def confirm_iotagent_files_async(
        self,
        request: bot_models.ConfirmIotagentFilesRequest,
    ) -> bot_models.ConfirmIotagentFilesResponse:
        """
        Description: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
        Summary: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.confirm_iotagent_files_ex_async(request, headers, runtime)

    def confirm_iotagent_files_ex(
        self,
        request: bot_models.ConfirmIotagentFilesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ConfirmIotagentFilesResponse:
        """
        Description: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
        Summary: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ConfirmIotagentFilesResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.files.confirm', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def confirm_iotagent_files_ex_async(
        self,
        request: bot_models.ConfirmIotagentFilesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ConfirmIotagentFilesResponse:
        """
        Description: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
        Summary: 直传文件确认：HEAD 校验大小/类型后激活（INGESTING→ACTIVE），重复确认幂等
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ConfirmIotagentFilesResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.files.confirm', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def fileurl_iotagent_files(
        self,
        request: bot_models.FileurlIotagentFilesRequest,
    ) -> bot_models.FileurlIotagentFilesResponse:
        """
        Description: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
        Summary: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.fileurl_iotagent_files_ex(request, headers, runtime)

    async def fileurl_iotagent_files_async(
        self,
        request: bot_models.FileurlIotagentFilesRequest,
    ) -> bot_models.FileurlIotagentFilesResponse:
        """
        Description: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
        Summary: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.fileurl_iotagent_files_ex_async(request, headers, runtime)

    def fileurl_iotagent_files_ex(
        self,
        request: bot_models.FileurlIotagentFilesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.FileurlIotagentFilesResponse:
        """
        Description: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
        Summary: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.FileurlIotagentFilesResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.files.fileurl', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def fileurl_iotagent_files_ex_async(
        self,
        request: bot_models.FileurlIotagentFilesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.FileurlIotagentFilesResponse:
        """
        Description: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
        Summary: 为已确认（ACTIVE）的直传文件签发短期预签名下载 URL（TTL 默认24h）：会话附件引用与 SKILL 导入 sourceUrl 复用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.FileurlIotagentFilesResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.files.fileurl', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def mount_iotagent_kb(
        self,
        request: bot_models.MountIotagentKbRequest,
    ) -> bot_models.MountIotagentKbResponse:
        """
        Description: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
        Summary: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.mount_iotagent_kb_ex(request, headers, runtime)

    async def mount_iotagent_kb_async(
        self,
        request: bot_models.MountIotagentKbRequest,
    ) -> bot_models.MountIotagentKbResponse:
        """
        Description: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
        Summary: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.mount_iotagent_kb_ex_async(request, headers, runtime)

    def mount_iotagent_kb_ex(
        self,
        request: bot_models.MountIotagentKbRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.MountIotagentKbResponse:
        """
        Description: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
        Summary: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.MountIotagentKbResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.kb.mount', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def mount_iotagent_kb_ex_async(
        self,
        request: bot_models.MountIotagentKbRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.MountIotagentKbResponse:
        """
        Description: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
        Summary: 知识库挂载管理（IR）：Agent 挂载知识库（幂等）；携 instance_id 时校验 KB 对该实例可见；挂载关系不回写 plugin_list
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.MountIotagentKbResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.kb.mount', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def unmount_iotagent_kb(
        self,
        request: bot_models.UnmountIotagentKbRequest,
    ) -> bot_models.UnmountIotagentKbResponse:
        """
        Description: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
        Summary: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.unmount_iotagent_kb_ex(request, headers, runtime)

    async def unmount_iotagent_kb_async(
        self,
        request: bot_models.UnmountIotagentKbRequest,
    ) -> bot_models.UnmountIotagentKbResponse:
        """
        Description: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
        Summary: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.unmount_iotagent_kb_ex_async(request, headers, runtime)

    def unmount_iotagent_kb_ex(
        self,
        request: bot_models.UnmountIotagentKbRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UnmountIotagentKbResponse:
        """
        Description: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
        Summary: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UnmountIotagentKbResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.kb.unmount', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def unmount_iotagent_kb_ex_async(
        self,
        request: bot_models.UnmountIotagentKbRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UnmountIotagentKbResponse:
        """
        Description: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
        Summary: 知识库挂载管理（IR）：Agent 解绑知识库（幂等）；解绑不删除 KB 资产、不影响其他 Agent 挂载
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UnmountIotagentKbResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.kb.unmount', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotagent_kb(
        self,
        request: bot_models.ListIotagentKbRequest,
    ) -> bot_models.ListIotagentKbResponse:
        """
        Description: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
        Summary: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotagent_kb_ex(request, headers, runtime)

    async def list_iotagent_kb_async(
        self,
        request: bot_models.ListIotagentKbRequest,
    ) -> bot_models.ListIotagentKbResponse:
        """
        Description: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
        Summary: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotagent_kb_ex_async(request, headers, runtime)

    def list_iotagent_kb_ex(
        self,
        request: bot_models.ListIotagentKbRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotagentKbResponse:
        """
        Description: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
        Summary: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotagentKbResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.kb.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotagent_kb_ex_async(
        self,
        request: bot_models.ListIotagentKbRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotagentKbResponse:
        """
        Description: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
        Summary: 知识库挂载管理（IR）：查询 Agent 当前挂载的 kbIds（管理视角全集；运行期实际可用由挂载∩可见∩有效派生）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotagentKbResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.kb.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotagent_model(
        self,
        request: bot_models.ListIotagentModelRequest,
    ) -> bot_models.ListIotagentModelResponse:
        """
        Description: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
        Summary: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotagent_model_ex(request, headers, runtime)

    async def list_iotagent_model_async(
        self,
        request: bot_models.ListIotagentModelRequest,
    ) -> bot_models.ListIotagentModelResponse:
        """
        Description: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
        Summary: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotagent_model_ex_async(request, headers, runtime)

    def list_iotagent_model_ex(
        self,
        request: bot_models.ListIotagentModelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotagentModelResponse:
        """
        Description: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
        Summary: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotagentModelResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.model.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotagent_model_ex_async(
        self,
        request: bot_models.ListIotagentModelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotagentModelResponse:
        """
        Description: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
        Summary: 全局模型目录查询（IR）：按全局 ai_model 目录返回启用模型（modelKey/供应商/能力位/思考等级/默认标记），不按租户隔离；可选 capability 过滤；列表可见≠提交可用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotagentModelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.model.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_iotagent_task(
        self,
        request: bot_models.UpdateIotagentTaskRequest,
    ) -> bot_models.UpdateIotagentTaskResponse:
        """
        Description: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
        Summary: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_iotagent_task_ex(request, headers, runtime)

    async def update_iotagent_task_async(
        self,
        request: bot_models.UpdateIotagentTaskRequest,
    ) -> bot_models.UpdateIotagentTaskResponse:
        """
        Description: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
        Summary: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_iotagent_task_ex_async(request, headers, runtime)

    def update_iotagent_task_ex(
        self,
        request: bot_models.UpdateIotagentTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotagentTaskResponse:
        """
        Description: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
        Summary: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotagentTaskResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.task.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_iotagent_task_ex_async(
        self,
        request: bot_models.UpdateIotagentTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotagentTaskResponse:
        """
        Description: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
        Summary: 定时任务管理（IR）：编辑任务——标题/内容/触发时间/启停，非空字段生效；新增走对话内自然语言注册，本接口仅管理已有任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotagentTaskResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.task.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def delete_iotagent_task(
        self,
        request: bot_models.DeleteIotagentTaskRequest,
    ) -> bot_models.DeleteIotagentTaskResponse:
        """
        Description: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
        Summary: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.delete_iotagent_task_ex(request, headers, runtime)

    async def delete_iotagent_task_async(
        self,
        request: bot_models.DeleteIotagentTaskRequest,
    ) -> bot_models.DeleteIotagentTaskResponse:
        """
        Description: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
        Summary: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.delete_iotagent_task_ex_async(request, headers, runtime)

    def delete_iotagent_task_ex(
        self,
        request: bot_models.DeleteIotagentTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotagentTaskResponse:
        """
        Description: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
        Summary: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotagentTaskResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.task.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def delete_iotagent_task_ex_async(
        self,
        request: bot_models.DeleteIotagentTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotagentTaskResponse:
        """
        Description: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
        Summary: 定时任务管理（IR）：取消任务（软删除——不再触发，状态置 CANCELLED，历史执行轨迹保留可查）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotagentTaskResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.task.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotagent_task(
        self,
        request: bot_models.ListIotagentTaskRequest,
    ) -> bot_models.ListIotagentTaskResponse:
        """
        Description: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
        Summary: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotagent_task_ex(request, headers, runtime)

    async def list_iotagent_task_async(
        self,
        request: bot_models.ListIotagentTaskRequest,
    ) -> bot_models.ListIotagentTaskResponse:
        """
        Description: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
        Summary: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotagent_task_ex_async(request, headers, runtime)

    def list_iotagent_task_ex(
        self,
        request: bot_models.ListIotagentTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotagentTaskResponse:
        """
        Description: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
        Summary: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotagentTaskResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.task.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotagent_task_ex_async(
        self,
        request: bot_models.ListIotagentTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotagentTaskResponse:
        """
        Description: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
        Summary: 定时任务管理（IR）：分页查询当前实例下已注册的定时任务（含对话内自动创建的），返回任务清单与下次触发时间
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotagentTaskResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.task.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def usage_iotagent_session_turn(
        self,
        request: bot_models.UsageIotagentSessionTurnRequest,
    ) -> bot_models.UsageIotagentSessionTurnResponse:
        """
        Description: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
        Summary: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.usage_iotagent_session_turn_ex(request, headers, runtime)

    async def usage_iotagent_session_turn_async(
        self,
        request: bot_models.UsageIotagentSessionTurnRequest,
    ) -> bot_models.UsageIotagentSessionTurnResponse:
        """
        Description: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
        Summary: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.usage_iotagent_session_turn_ex_async(request, headers, runtime)

    def usage_iotagent_session_turn_ex(
        self,
        request: bot_models.UsageIotagentSessionTurnRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UsageIotagentSessionTurnResponse:
        """
        Description: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
        Summary: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UsageIotagentSessionTurnResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.session.turn.usage', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def usage_iotagent_session_turn_ex_async(
        self,
        request: bot_models.UsageIotagentSessionTurnRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UsageIotagentSessionTurnResponse:
        """
        Description: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
        Summary: 按 Turn 查询用量结算：返回与 Chat 收流帧同一份 totalUsage 及逐次模型调用明细；结算未完成时 settlement_status=PENDING 且不含可结算数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UsageIotagentSessionTurnResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.session.turn.usage', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_acs_device(
        self,
        request: bot_models.CreateAcsDeviceRequest,
    ) -> bot_models.CreateAcsDeviceResponse:
        """
        Description: biot 私有化 设备注册接口
        Summary: biot 私有化 设备注册接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_acs_device_ex(request, headers, runtime)

    async def create_acs_device_async(
        self,
        request: bot_models.CreateAcsDeviceRequest,
    ) -> bot_models.CreateAcsDeviceResponse:
        """
        Description: biot 私有化 设备注册接口
        Summary: biot 私有化 设备注册接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_acs_device_ex_async(request, headers, runtime)

    def create_acs_device_ex(
        self,
        request: bot_models.CreateAcsDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateAcsDeviceResponse:
        """
        Description: biot 私有化 设备注册接口
        Summary: biot 私有化 设备注册接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateAcsDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.acs.device.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_acs_device_ex_async(
        self,
        request: bot_models.CreateAcsDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateAcsDeviceResponse:
        """
        Description: biot 私有化 设备注册接口
        Summary: biot 私有化 设备注册接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateAcsDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.acs.device.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def send_acs_collector(
        self,
        request: bot_models.SendAcsCollectorRequest,
    ) -> bot_models.SendAcsCollectorResponse:
        """
        Description: biot 私有化 业务数据上报
        Summary: biot 私有化 业务数据上报
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.send_acs_collector_ex(request, headers, runtime)

    async def send_acs_collector_async(
        self,
        request: bot_models.SendAcsCollectorRequest,
    ) -> bot_models.SendAcsCollectorResponse:
        """
        Description: biot 私有化 业务数据上报
        Summary: biot 私有化 业务数据上报
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.send_acs_collector_ex_async(request, headers, runtime)

    def send_acs_collector_ex(
        self,
        request: bot_models.SendAcsCollectorRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendAcsCollectorResponse:
        """
        Description: biot 私有化 业务数据上报
        Summary: biot 私有化 业务数据上报
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendAcsCollectorResponse(),
            self.do_request('1.0', 'blockchain.bot.acs.collector.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def send_acs_collector_ex_async(
        self,
        request: bot_models.SendAcsCollectorRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendAcsCollectorResponse:
        """
        Description: biot 私有化 业务数据上报
        Summary: biot 私有化 业务数据上报
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendAcsCollectorResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.acs.collector.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotbasic_device(
        self,
        request: bot_models.QueryIotbasicDeviceRequest,
    ) -> bot_models.QueryIotbasicDeviceResponse:
        """
        Description: 提供设备基础信息查询服务
        Summary: IoT设备平台-设备查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotbasic_device_ex(request, headers, runtime)

    async def query_iotbasic_device_async(
        self,
        request: bot_models.QueryIotbasicDeviceRequest,
    ) -> bot_models.QueryIotbasicDeviceResponse:
        """
        Description: 提供设备基础信息查询服务
        Summary: IoT设备平台-设备查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotbasic_device_ex_async(request, headers, runtime)

    def query_iotbasic_device_ex(
        self,
        request: bot_models.QueryIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotbasicDeviceResponse:
        """
        Description: 提供设备基础信息查询服务
        Summary: IoT设备平台-设备查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotbasicDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.device.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotbasic_device_ex_async(
        self,
        request: bot_models.QueryIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotbasicDeviceResponse:
        """
        Description: 提供设备基础信息查询服务
        Summary: IoT设备平台-设备查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotbasicDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.device.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def recognize_iotbasic_customer(
        self,
        request: bot_models.RecognizeIotbasicCustomerRequest,
    ) -> bot_models.RecognizeIotbasicCustomerResponse:
        """
        Description: IoT产品开通状态查询
        Summary: IoT产品开通状态查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.recognize_iotbasic_customer_ex(request, headers, runtime)

    async def recognize_iotbasic_customer_async(
        self,
        request: bot_models.RecognizeIotbasicCustomerRequest,
    ) -> bot_models.RecognizeIotbasicCustomerResponse:
        """
        Description: IoT产品开通状态查询
        Summary: IoT产品开通状态查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.recognize_iotbasic_customer_ex_async(request, headers, runtime)

    def recognize_iotbasic_customer_ex(
        self,
        request: bot_models.RecognizeIotbasicCustomerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RecognizeIotbasicCustomerResponse:
        """
        Description: IoT产品开通状态查询
        Summary: IoT产品开通状态查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RecognizeIotbasicCustomerResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.customer.recognize', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def recognize_iotbasic_customer_ex_async(
        self,
        request: bot_models.RecognizeIotbasicCustomerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RecognizeIotbasicCustomerResponse:
        """
        Description: IoT产品开通状态查询
        Summary: IoT产品开通状态查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RecognizeIotbasicCustomerResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.customer.recognize', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def certify_iotbasic_device(
        self,
        request: bot_models.CertifyIotbasicDeviceRequest,
    ) -> bot_models.CertifyIotbasicDeviceResponse:
        """
        Description: IoT设备平台-设备认证
        Summary: IoT设备平台-设备认证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.certify_iotbasic_device_ex(request, headers, runtime)

    async def certify_iotbasic_device_async(
        self,
        request: bot_models.CertifyIotbasicDeviceRequest,
    ) -> bot_models.CertifyIotbasicDeviceResponse:
        """
        Description: IoT设备平台-设备认证
        Summary: IoT设备平台-设备认证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.certify_iotbasic_device_ex_async(request, headers, runtime)

    def certify_iotbasic_device_ex(
        self,
        request: bot_models.CertifyIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CertifyIotbasicDeviceResponse:
        """
        Description: IoT设备平台-设备认证
        Summary: IoT设备平台-设备认证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CertifyIotbasicDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.device.certify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def certify_iotbasic_device_ex_async(
        self,
        request: bot_models.CertifyIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CertifyIotbasicDeviceResponse:
        """
        Description: IoT设备平台-设备认证
        Summary: IoT设备平台-设备认证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CertifyIotbasicDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.device.certify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_user(
        self,
        request: bot_models.OperateIotbasicUserRequest,
    ) -> bot_models.OperateIotbasicUserResponse:
        """
        Description: iot平台用户注册操作，新增用户，删除用户，绑定角色等操作
        Summary: iot平台用户注册操作
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_user_ex(request, headers, runtime)

    async def operate_iotbasic_user_async(
        self,
        request: bot_models.OperateIotbasicUserRequest,
    ) -> bot_models.OperateIotbasicUserResponse:
        """
        Description: iot平台用户注册操作，新增用户，删除用户，绑定角色等操作
        Summary: iot平台用户注册操作
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_user_ex_async(request, headers, runtime)

    def operate_iotbasic_user_ex(
        self,
        request: bot_models.OperateIotbasicUserRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicUserResponse:
        """
        Description: iot平台用户注册操作，新增用户，删除用户，绑定角色等操作
        Summary: iot平台用户注册操作
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicUserResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.user.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_user_ex_async(
        self,
        request: bot_models.OperateIotbasicUserRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicUserResponse:
        """
        Description: iot平台用户注册操作，新增用户，删除用户，绑定角色等操作
        Summary: iot平台用户注册操作
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicUserResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.user.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_permission(
        self,
        request: bot_models.OperateIotbasicPermissionRequest,
    ) -> bot_models.OperateIotbasicPermissionResponse:
        """
        Description: iot 平台权限操作
        Summary: iot 平台权限操作
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_permission_ex(request, headers, runtime)

    async def operate_iotbasic_permission_async(
        self,
        request: bot_models.OperateIotbasicPermissionRequest,
    ) -> bot_models.OperateIotbasicPermissionResponse:
        """
        Description: iot 平台权限操作
        Summary: iot 平台权限操作
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_permission_ex_async(request, headers, runtime)

    def operate_iotbasic_permission_ex(
        self,
        request: bot_models.OperateIotbasicPermissionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicPermissionResponse:
        """
        Description: iot 平台权限操作
        Summary: iot 平台权限操作
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicPermissionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.permission.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_permission_ex_async(
        self,
        request: bot_models.OperateIotbasicPermissionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicPermissionResponse:
        """
        Description: iot 平台权限操作
        Summary: iot 平台权限操作
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicPermissionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.permission.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotbasic_sn(
        self,
        request: bot_models.QueryIotbasicSnRequest,
    ) -> bot_models.QueryIotbasicSnResponse:
        """
        Description: IoT设备平台-设备sn列表查询
        Summary: IoT设备平台-设备sn列表查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotbasic_sn_ex(request, headers, runtime)

    async def query_iotbasic_sn_async(
        self,
        request: bot_models.QueryIotbasicSnRequest,
    ) -> bot_models.QueryIotbasicSnResponse:
        """
        Description: IoT设备平台-设备sn列表查询
        Summary: IoT设备平台-设备sn列表查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotbasic_sn_ex_async(request, headers, runtime)

    def query_iotbasic_sn_ex(
        self,
        request: bot_models.QueryIotbasicSnRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotbasicSnResponse:
        """
        Description: IoT设备平台-设备sn列表查询
        Summary: IoT设备平台-设备sn列表查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotbasicSnResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.sn.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotbasic_sn_ex_async(
        self,
        request: bot_models.QueryIotbasicSnRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotbasicSnResponse:
        """
        Description: IoT设备平台-设备sn列表查询
        Summary: IoT设备平台-设备sn列表查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotbasicSnResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.sn.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_device_specs(
        self,
        request: bot_models.QueryDeviceSpecsRequest,
    ) -> bot_models.QueryDeviceSpecsResponse:
        """
        Description: IoT设备平台-设备规格查询
        Summary: IoT设备平台-设备规格查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_device_specs_ex(request, headers, runtime)

    async def query_device_specs_async(
        self,
        request: bot_models.QueryDeviceSpecsRequest,
    ) -> bot_models.QueryDeviceSpecsResponse:
        """
        Description: IoT设备平台-设备规格查询
        Summary: IoT设备平台-设备规格查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_device_specs_ex_async(request, headers, runtime)

    def query_device_specs_ex(
        self,
        request: bot_models.QueryDeviceSpecsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceSpecsResponse:
        """
        Description: IoT设备平台-设备规格查询
        Summary: IoT设备平台-设备规格查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceSpecsResponse(),
            self.do_request('1.0', 'blockchain.bot.device.specs.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_device_specs_ex_async(
        self,
        request: bot_models.QueryDeviceSpecsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceSpecsResponse:
        """
        Description: IoT设备平台-设备规格查询
        Summary: IoT设备平台-设备规格查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceSpecsResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.specs.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_relration(
        self,
        request: bot_models.OperateIotbasicRelrationRequest,
    ) -> bot_models.OperateIotbasicRelrationResponse:
        """
        Description: IoT设备平台-设备规格关系维护
        Summary: IoT设备平台-设备规格关系维护
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_relration_ex(request, headers, runtime)

    async def operate_iotbasic_relration_async(
        self,
        request: bot_models.OperateIotbasicRelrationRequest,
    ) -> bot_models.OperateIotbasicRelrationResponse:
        """
        Description: IoT设备平台-设备规格关系维护
        Summary: IoT设备平台-设备规格关系维护
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_relration_ex_async(request, headers, runtime)

    def operate_iotbasic_relration_ex(
        self,
        request: bot_models.OperateIotbasicRelrationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicRelrationResponse:
        """
        Description: IoT设备平台-设备规格关系维护
        Summary: IoT设备平台-设备规格关系维护
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicRelrationResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.relration.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_relration_ex_async(
        self,
        request: bot_models.OperateIotbasicRelrationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicRelrationResponse:
        """
        Description: IoT设备平台-设备规格关系维护
        Summary: IoT设备平台-设备规格关系维护
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicRelrationResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.relration.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_dictionary(
        self,
        request: bot_models.OperateIotbasicDictionaryRequest,
    ) -> bot_models.OperateIotbasicDictionaryResponse:
        """
        Description: IoT设备平台-设备字典数据维护
        Summary: IoT设备平台-设备字典数据维护
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_dictionary_ex(request, headers, runtime)

    async def operate_iotbasic_dictionary_async(
        self,
        request: bot_models.OperateIotbasicDictionaryRequest,
    ) -> bot_models.OperateIotbasicDictionaryResponse:
        """
        Description: IoT设备平台-设备字典数据维护
        Summary: IoT设备平台-设备字典数据维护
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_dictionary_ex_async(request, headers, runtime)

    def operate_iotbasic_dictionary_ex(
        self,
        request: bot_models.OperateIotbasicDictionaryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicDictionaryResponse:
        """
        Description: IoT设备平台-设备字典数据维护
        Summary: IoT设备平台-设备字典数据维护
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicDictionaryResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.dictionary.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_dictionary_ex_async(
        self,
        request: bot_models.OperateIotbasicDictionaryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicDictionaryResponse:
        """
        Description: IoT设备平台-设备字典数据维护
        Summary: IoT设备平台-设备字典数据维护
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicDictionaryResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.dictionary.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_category(
        self,
        request: bot_models.OperateIotbasicCategoryRequest,
    ) -> bot_models.OperateIotbasicCategoryResponse:
        """
        Description: IoT设备平台-设备品类数据维护
        Summary: IoT设备平台-设备品类数据维护
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_category_ex(request, headers, runtime)

    async def operate_iotbasic_category_async(
        self,
        request: bot_models.OperateIotbasicCategoryRequest,
    ) -> bot_models.OperateIotbasicCategoryResponse:
        """
        Description: IoT设备平台-设备品类数据维护
        Summary: IoT设备平台-设备品类数据维护
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_category_ex_async(request, headers, runtime)

    def operate_iotbasic_category_ex(
        self,
        request: bot_models.OperateIotbasicCategoryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicCategoryResponse:
        """
        Description: IoT设备平台-设备品类数据维护
        Summary: IoT设备平台-设备品类数据维护
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicCategoryResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.category.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_category_ex_async(
        self,
        request: bot_models.OperateIotbasicCategoryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicCategoryResponse:
        """
        Description: IoT设备平台-设备品类数据维护
        Summary: IoT设备平台-设备品类数据维护
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicCategoryResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.category.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_controlconfig(
        self,
        request: bot_models.OperateIotbasicControlconfigRequest,
    ) -> bot_models.OperateIotbasicControlconfigResponse:
        """
        Description: IoT设备平台-设备管控配置维护
        Summary: IoT设备平台-设备管控配置维护
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_controlconfig_ex(request, headers, runtime)

    async def operate_iotbasic_controlconfig_async(
        self,
        request: bot_models.OperateIotbasicControlconfigRequest,
    ) -> bot_models.OperateIotbasicControlconfigResponse:
        """
        Description: IoT设备平台-设备管控配置维护
        Summary: IoT设备平台-设备管控配置维护
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_controlconfig_ex_async(request, headers, runtime)

    def operate_iotbasic_controlconfig_ex(
        self,
        request: bot_models.OperateIotbasicControlconfigRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicControlconfigResponse:
        """
        Description: IoT设备平台-设备管控配置维护
        Summary: IoT设备平台-设备管控配置维护
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicControlconfigResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.controlconfig.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_controlconfig_ex_async(
        self,
        request: bot_models.OperateIotbasicControlconfigRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicControlconfigResponse:
        """
        Description: IoT设备平台-设备管控配置维护
        Summary: IoT设备平台-设备管控配置维护
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicControlconfigResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.controlconfig.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_chainmodel(
        self,
        request: bot_models.OperateIotbasicChainmodelRequest,
    ) -> bot_models.OperateIotbasicChainmodelResponse:
        """
        Description: IoT设备平台-上链业务模型配置维护
        Summary: IoT设备平台-上链业务模型配置维护
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_chainmodel_ex(request, headers, runtime)

    async def operate_iotbasic_chainmodel_async(
        self,
        request: bot_models.OperateIotbasicChainmodelRequest,
    ) -> bot_models.OperateIotbasicChainmodelResponse:
        """
        Description: IoT设备平台-上链业务模型配置维护
        Summary: IoT设备平台-上链业务模型配置维护
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_chainmodel_ex_async(request, headers, runtime)

    def operate_iotbasic_chainmodel_ex(
        self,
        request: bot_models.OperateIotbasicChainmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicChainmodelResponse:
        """
        Description: IoT设备平台-上链业务模型配置维护
        Summary: IoT设备平台-上链业务模型配置维护
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicChainmodelResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.chainmodel.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_chainmodel_ex_async(
        self,
        request: bot_models.OperateIotbasicChainmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicChainmodelResponse:
        """
        Description: IoT设备平台-上链业务模型配置维护
        Summary: IoT设备平台-上链业务模型配置维护
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicChainmodelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.chainmodel.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_device(
        self,
        request: bot_models.OperateIotbasicDeviceRequest,
    ) -> bot_models.OperateIotbasicDeviceResponse:
        """
        Description: IoT设备平台-设备不可操作标记更新
        Summary: IoT设备平台-设备不可操作标记更新
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_device_ex(request, headers, runtime)

    async def operate_iotbasic_device_async(
        self,
        request: bot_models.OperateIotbasicDeviceRequest,
    ) -> bot_models.OperateIotbasicDeviceResponse:
        """
        Description: IoT设备平台-设备不可操作标记更新
        Summary: IoT设备平台-设备不可操作标记更新
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_device_ex_async(request, headers, runtime)

    def operate_iotbasic_device_ex(
        self,
        request: bot_models.OperateIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicDeviceResponse:
        """
        Description: IoT设备平台-设备不可操作标记更新
        Summary: IoT设备平台-设备不可操作标记更新
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.device.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_device_ex_async(
        self,
        request: bot_models.OperateIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicDeviceResponse:
        """
        Description: IoT设备平台-设备不可操作标记更新
        Summary: IoT设备平台-设备不可操作标记更新
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.device.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_iotbasic_device(
        self,
        request: bot_models.CreateIotbasicDeviceRequest,
    ) -> bot_models.CreateIotbasicDeviceResponse:
        """
        Description: biot设备注册-创建设备
        Summary: biot设备注册-创建设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_iotbasic_device_ex(request, headers, runtime)

    async def create_iotbasic_device_async(
        self,
        request: bot_models.CreateIotbasicDeviceRequest,
    ) -> bot_models.CreateIotbasicDeviceResponse:
        """
        Description: biot设备注册-创建设备
        Summary: biot设备注册-创建设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_iotbasic_device_ex_async(request, headers, runtime)

    def create_iotbasic_device_ex(
        self,
        request: bot_models.CreateIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotbasicDeviceResponse:
        """
        Description: biot设备注册-创建设备
        Summary: biot设备注册-创建设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotbasicDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.device.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_iotbasic_device_ex_async(
        self,
        request: bot_models.CreateIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotbasicDeviceResponse:
        """
        Description: biot设备注册-创建设备
        Summary: biot设备注册-创建设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotbasicDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.device.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def batchcreate_iotbasic_device(
        self,
        request: bot_models.BatchcreateIotbasicDeviceRequest,
    ) -> bot_models.BatchcreateIotbasicDeviceResponse:
        """
        Description: biot设备注册-批量创建设备
        Summary: biot设备注册-批量创建设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.batchcreate_iotbasic_device_ex(request, headers, runtime)

    async def batchcreate_iotbasic_device_async(
        self,
        request: bot_models.BatchcreateIotbasicDeviceRequest,
    ) -> bot_models.BatchcreateIotbasicDeviceResponse:
        """
        Description: biot设备注册-批量创建设备
        Summary: biot设备注册-批量创建设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.batchcreate_iotbasic_device_ex_async(request, headers, runtime)

    def batchcreate_iotbasic_device_ex(
        self,
        request: bot_models.BatchcreateIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.BatchcreateIotbasicDeviceResponse:
        """
        Description: biot设备注册-批量创建设备
        Summary: biot设备注册-批量创建设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.BatchcreateIotbasicDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.device.batchcreate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def batchcreate_iotbasic_device_ex_async(
        self,
        request: bot_models.BatchcreateIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.BatchcreateIotbasicDeviceResponse:
        """
        Description: biot设备注册-批量创建设备
        Summary: biot设备注册-批量创建设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.BatchcreateIotbasicDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.device.batchcreate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def sync_iotbasic_devicestatus(
        self,
        request: bot_models.SyncIotbasicDevicestatusRequest,
    ) -> bot_models.SyncIotbasicDevicestatusResponse:
        """
        Description: biot设备状态同步
        Summary: iot平台-设备状态同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.sync_iotbasic_devicestatus_ex(request, headers, runtime)

    async def sync_iotbasic_devicestatus_async(
        self,
        request: bot_models.SyncIotbasicDevicestatusRequest,
    ) -> bot_models.SyncIotbasicDevicestatusResponse:
        """
        Description: biot设备状态同步
        Summary: iot平台-设备状态同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.sync_iotbasic_devicestatus_ex_async(request, headers, runtime)

    def sync_iotbasic_devicestatus_ex(
        self,
        request: bot_models.SyncIotbasicDevicestatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncIotbasicDevicestatusResponse:
        """
        Description: biot设备状态同步
        Summary: iot平台-设备状态同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncIotbasicDevicestatusResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.devicestatus.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def sync_iotbasic_devicestatus_ex_async(
        self,
        request: bot_models.SyncIotbasicDevicestatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncIotbasicDevicestatusResponse:
        """
        Description: biot设备状态同步
        Summary: iot平台-设备状态同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncIotbasicDevicestatusResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.devicestatus.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def verify_iotbasic_identify(
        self,
        request: bot_models.VerifyIotbasicIdentifyRequest,
    ) -> bot_models.VerifyIotbasicIdentifyResponse:
        """
        Description: biot设备-安全认证
        Summary: biot设备-安全认证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.verify_iotbasic_identify_ex(request, headers, runtime)

    async def verify_iotbasic_identify_async(
        self,
        request: bot_models.VerifyIotbasicIdentifyRequest,
    ) -> bot_models.VerifyIotbasicIdentifyResponse:
        """
        Description: biot设备-安全认证
        Summary: biot设备-安全认证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.verify_iotbasic_identify_ex_async(request, headers, runtime)

    def verify_iotbasic_identify_ex(
        self,
        request: bot_models.VerifyIotbasicIdentifyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.VerifyIotbasicIdentifyResponse:
        """
        Description: biot设备-安全认证
        Summary: biot设备-安全认证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.VerifyIotbasicIdentifyResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.identify.verify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def verify_iotbasic_identify_ex_async(
        self,
        request: bot_models.VerifyIotbasicIdentifyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.VerifyIotbasicIdentifyResponse:
        """
        Description: biot设备-安全认证
        Summary: biot设备-安全认证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.VerifyIotbasicIdentifyResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.identify.verify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_iotbasic_device(
        self,
        request: bot_models.UpdateIotbasicDeviceRequest,
    ) -> bot_models.UpdateIotbasicDeviceResponse:
        """
        Description: IoT设备平台-更新设备信息
        Summary: IoT设备平台-更新设备信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_iotbasic_device_ex(request, headers, runtime)

    async def update_iotbasic_device_async(
        self,
        request: bot_models.UpdateIotbasicDeviceRequest,
    ) -> bot_models.UpdateIotbasicDeviceResponse:
        """
        Description: IoT设备平台-更新设备信息
        Summary: IoT设备平台-更新设备信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_iotbasic_device_ex_async(request, headers, runtime)

    def update_iotbasic_device_ex(
        self,
        request: bot_models.UpdateIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotbasicDeviceResponse:
        """
        Description: IoT设备平台-更新设备信息
        Summary: IoT设备平台-更新设备信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotbasicDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.device.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_iotbasic_device_ex_async(
        self,
        request: bot_models.UpdateIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotbasicDeviceResponse:
        """
        Description: IoT设备平台-更新设备信息
        Summary: IoT设备平台-更新设备信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotbasicDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.device.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_devicecollect(
        self,
        request: bot_models.OperateIotbasicDevicecollectRequest,
    ) -> bot_models.OperateIotbasicDevicecollectResponse:
        """
        Description: IoT设备平台-设备上链
        Summary: IoT设备平台-设备上链
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_devicecollect_ex(request, headers, runtime)

    async def operate_iotbasic_devicecollect_async(
        self,
        request: bot_models.OperateIotbasicDevicecollectRequest,
    ) -> bot_models.OperateIotbasicDevicecollectResponse:
        """
        Description: IoT设备平台-设备上链
        Summary: IoT设备平台-设备上链
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_devicecollect_ex_async(request, headers, runtime)

    def operate_iotbasic_devicecollect_ex(
        self,
        request: bot_models.OperateIotbasicDevicecollectRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicDevicecollectResponse:
        """
        Description: IoT设备平台-设备上链
        Summary: IoT设备平台-设备上链
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicDevicecollectResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.devicecollect.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_devicecollect_ex_async(
        self,
        request: bot_models.OperateIotbasicDevicecollectRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicDevicecollectResponse:
        """
        Description: IoT设备平台-设备上链
        Summary: IoT设备平台-设备上链
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicDevicecollectResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.devicecollect.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_projectspace(
        self,
        request: bot_models.OperateIotbasicProjectspaceRequest,
    ) -> bot_models.OperateIotbasicProjectspaceResponse:
        """
        Description: IoT设备平台-项目空间数据维护
        Summary: IoT设备平台-项目空间数据维护
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_projectspace_ex(request, headers, runtime)

    async def operate_iotbasic_projectspace_async(
        self,
        request: bot_models.OperateIotbasicProjectspaceRequest,
    ) -> bot_models.OperateIotbasicProjectspaceResponse:
        """
        Description: IoT设备平台-项目空间数据维护
        Summary: IoT设备平台-项目空间数据维护
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_projectspace_ex_async(request, headers, runtime)

    def operate_iotbasic_projectspace_ex(
        self,
        request: bot_models.OperateIotbasicProjectspaceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicProjectspaceResponse:
        """
        Description: IoT设备平台-项目空间数据维护
        Summary: IoT设备平台-项目空间数据维护
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicProjectspaceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.projectspace.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_projectspace_ex_async(
        self,
        request: bot_models.OperateIotbasicProjectspaceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicProjectspaceResponse:
        """
        Description: IoT设备平台-项目空间数据维护
        Summary: IoT设备平台-项目空间数据维护
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicProjectspaceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.projectspace.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_rent_merchant(
        self,
        request: bot_models.PushRentMerchantRequest,
    ) -> bot_models.PushRentMerchantResponse:
        """
        Description: 租房saas-企业信息同步(个人房东)
        Summary: 租房saas-企业信息同步(个人房东)
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_rent_merchant_ex(request, headers, runtime)

    async def push_rent_merchant_async(
        self,
        request: bot_models.PushRentMerchantRequest,
    ) -> bot_models.PushRentMerchantResponse:
        """
        Description: 租房saas-企业信息同步(个人房东)
        Summary: 租房saas-企业信息同步(个人房东)
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_rent_merchant_ex_async(request, headers, runtime)

    def push_rent_merchant_ex(
        self,
        request: bot_models.PushRentMerchantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushRentMerchantResponse:
        """
        Description: 租房saas-企业信息同步(个人房东)
        Summary: 租房saas-企业信息同步(个人房东)
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushRentMerchantResponse(),
            self.do_request('1.0', 'blockchain.bot.rent.merchant.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_rent_merchant_ex_async(
        self,
        request: bot_models.PushRentMerchantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushRentMerchantResponse:
        """
        Description: 租房saas-企业信息同步(个人房东)
        Summary: 租房saas-企业信息同步(个人房东)
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushRentMerchantResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.rent.merchant.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_rent_bill(
        self,
        request: bot_models.PushRentBillRequest,
    ) -> bot_models.PushRentBillResponse:
        """
        Description: 租房saas-业主账单信息同步
        Summary: 租房saas-业主账单信息同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_rent_bill_ex(request, headers, runtime)

    async def push_rent_bill_async(
        self,
        request: bot_models.PushRentBillRequest,
    ) -> bot_models.PushRentBillResponse:
        """
        Description: 租房saas-业主账单信息同步
        Summary: 租房saas-业主账单信息同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_rent_bill_ex_async(request, headers, runtime)

    def push_rent_bill_ex(
        self,
        request: bot_models.PushRentBillRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushRentBillResponse:
        """
        Description: 租房saas-业主账单信息同步
        Summary: 租房saas-业主账单信息同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushRentBillResponse(),
            self.do_request('1.0', 'blockchain.bot.rent.bill.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_rent_bill_ex_async(
        self,
        request: bot_models.PushRentBillRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushRentBillResponse:
        """
        Description: 租房saas-业主账单信息同步
        Summary: 租房saas-业主账单信息同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushRentBillResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.rent.bill.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_rent_renter(
        self,
        request: bot_models.PushRentRenterRequest,
    ) -> bot_models.PushRentRenterResponse:
        """
        Description: 租房saas-租客入住信息同步
        Summary: 租房saas-租客入住信息同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_rent_renter_ex(request, headers, runtime)

    async def push_rent_renter_async(
        self,
        request: bot_models.PushRentRenterRequest,
    ) -> bot_models.PushRentRenterResponse:
        """
        Description: 租房saas-租客入住信息同步
        Summary: 租房saas-租客入住信息同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_rent_renter_ex_async(request, headers, runtime)

    def push_rent_renter_ex(
        self,
        request: bot_models.PushRentRenterRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushRentRenterResponse:
        """
        Description: 租房saas-租客入住信息同步
        Summary: 租房saas-租客入住信息同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushRentRenterResponse(),
            self.do_request('1.0', 'blockchain.bot.rent.renter.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_rent_renter_ex_async(
        self,
        request: bot_models.PushRentRenterRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushRentRenterResponse:
        """
        Description: 租房saas-租客入住信息同步
        Summary: 租房saas-租客入住信息同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushRentRenterResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.rent.renter.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def sync_rent_rentpayment(
        self,
        request: bot_models.SyncRentRentpaymentRequest,
    ) -> bot_models.SyncRentRentpaymentResponse:
        """
        Description: 租房saas-租金缴纳支付状态通知
        Summary: 租房saas-租金缴纳支付状态通知
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.sync_rent_rentpayment_ex(request, headers, runtime)

    async def sync_rent_rentpayment_async(
        self,
        request: bot_models.SyncRentRentpaymentRequest,
    ) -> bot_models.SyncRentRentpaymentResponse:
        """
        Description: 租房saas-租金缴纳支付状态通知
        Summary: 租房saas-租金缴纳支付状态通知
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.sync_rent_rentpayment_ex_async(request, headers, runtime)

    def sync_rent_rentpayment_ex(
        self,
        request: bot_models.SyncRentRentpaymentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncRentRentpaymentResponse:
        """
        Description: 租房saas-租金缴纳支付状态通知
        Summary: 租房saas-租金缴纳支付状态通知
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncRentRentpaymentResponse(),
            self.do_request('1.0', 'blockchain.bot.rent.rentpayment.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def sync_rent_rentpayment_ex_async(
        self,
        request: bot_models.SyncRentRentpaymentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncRentRentpaymentResponse:
        """
        Description: 租房saas-租金缴纳支付状态通知
        Summary: 租房saas-租金缴纳支付状态通知
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncRentRentpaymentResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.rent.rentpayment.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_rent_house(
        self,
        request: bot_models.PushRentHouseRequest,
    ) -> bot_models.PushRentHouseResponse:
        """
        Description: 租房saas-房源信息同步
        Summary: 租房saas-房源信息同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_rent_house_ex(request, headers, runtime)

    async def push_rent_house_async(
        self,
        request: bot_models.PushRentHouseRequest,
    ) -> bot_models.PushRentHouseResponse:
        """
        Description: 租房saas-房源信息同步
        Summary: 租房saas-房源信息同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_rent_house_ex_async(request, headers, runtime)

    def push_rent_house_ex(
        self,
        request: bot_models.PushRentHouseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushRentHouseResponse:
        """
        Description: 租房saas-房源信息同步
        Summary: 租房saas-房源信息同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushRentHouseResponse(),
            self.do_request('1.0', 'blockchain.bot.rent.house.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_rent_house_ex_async(
        self,
        request: bot_models.PushRentHouseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushRentHouseResponse:
        """
        Description: 租房saas-房源信息同步
        Summary: 租房saas-房源信息同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushRentHouseResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.rent.house.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def sync_iotbasic_devicegenerate(
        self,
        request: bot_models.SyncIotbasicDevicegenerateRequest,
    ) -> bot_models.SyncIotbasicDevicegenerateResponse:
        """
        Description: IoT设备平台-生成设备认证密钥
        Summary: IoT设备平台-生成设备认证密钥
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.sync_iotbasic_devicegenerate_ex(request, headers, runtime)

    async def sync_iotbasic_devicegenerate_async(
        self,
        request: bot_models.SyncIotbasicDevicegenerateRequest,
    ) -> bot_models.SyncIotbasicDevicegenerateResponse:
        """
        Description: IoT设备平台-生成设备认证密钥
        Summary: IoT设备平台-生成设备认证密钥
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.sync_iotbasic_devicegenerate_ex_async(request, headers, runtime)

    def sync_iotbasic_devicegenerate_ex(
        self,
        request: bot_models.SyncIotbasicDevicegenerateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncIotbasicDevicegenerateResponse:
        """
        Description: IoT设备平台-生成设备认证密钥
        Summary: IoT设备平台-生成设备认证密钥
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncIotbasicDevicegenerateResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.devicegenerate.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def sync_iotbasic_devicegenerate_ex_async(
        self,
        request: bot_models.SyncIotbasicDevicegenerateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncIotbasicDevicegenerateResponse:
        """
        Description: IoT设备平台-生成设备认证密钥
        Summary: IoT设备平台-生成设备认证密钥
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncIotbasicDevicegenerateResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.devicegenerate.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_batchcollect(
        self,
        request: bot_models.OperateIotbasicBatchcollectRequest,
    ) -> bot_models.OperateIotbasicBatchcollectResponse:
        """
        Description: IoT设备平台-批量数据上链
        Summary: IoT设备平台-批量数据上链
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_batchcollect_ex(request, headers, runtime)

    async def operate_iotbasic_batchcollect_async(
        self,
        request: bot_models.OperateIotbasicBatchcollectRequest,
    ) -> bot_models.OperateIotbasicBatchcollectResponse:
        """
        Description: IoT设备平台-批量数据上链
        Summary: IoT设备平台-批量数据上链
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_batchcollect_ex_async(request, headers, runtime)

    def operate_iotbasic_batchcollect_ex(
        self,
        request: bot_models.OperateIotbasicBatchcollectRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicBatchcollectResponse:
        """
        Description: IoT设备平台-批量数据上链
        Summary: IoT设备平台-批量数据上链
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicBatchcollectResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.batchcollect.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_batchcollect_ex_async(
        self,
        request: bot_models.OperateIotbasicBatchcollectRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicBatchcollectResponse:
        """
        Description: IoT设备平台-批量数据上链
        Summary: IoT设备平台-批量数据上链
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicBatchcollectResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.batchcollect.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_iotbasic_deviceorder(
        self,
        request: bot_models.ImportIotbasicDeviceorderRequest,
    ) -> bot_models.ImportIotbasicDeviceorderResponse:
        """
        Description: IoT设备平台-设备订单导入
        Summary: IoT设备平台-设备订单导入
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_iotbasic_deviceorder_ex(request, headers, runtime)

    async def import_iotbasic_deviceorder_async(
        self,
        request: bot_models.ImportIotbasicDeviceorderRequest,
    ) -> bot_models.ImportIotbasicDeviceorderResponse:
        """
        Description: IoT设备平台-设备订单导入
        Summary: IoT设备平台-设备订单导入
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_iotbasic_deviceorder_ex_async(request, headers, runtime)

    def import_iotbasic_deviceorder_ex(
        self,
        request: bot_models.ImportIotbasicDeviceorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportIotbasicDeviceorderResponse:
        """
        Description: IoT设备平台-设备订单导入
        Summary: IoT设备平台-设备订单导入
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportIotbasicDeviceorderResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.deviceorder.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_iotbasic_deviceorder_ex_async(
        self,
        request: bot_models.ImportIotbasicDeviceorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportIotbasicDeviceorderResponse:
        """
        Description: IoT设备平台-设备订单导入
        Summary: IoT设备平台-设备订单导入
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportIotbasicDeviceorderResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.deviceorder.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_iotbasic_deviceorderbatch(
        self,
        request: bot_models.ImportIotbasicDeviceorderbatchRequest,
    ) -> bot_models.ImportIotbasicDeviceorderbatchResponse:
        """
        Description: IoT设备平台-订单批量同步
        Summary: IoT设备平台-订单批量同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_iotbasic_deviceorderbatch_ex(request, headers, runtime)

    async def import_iotbasic_deviceorderbatch_async(
        self,
        request: bot_models.ImportIotbasicDeviceorderbatchRequest,
    ) -> bot_models.ImportIotbasicDeviceorderbatchResponse:
        """
        Description: IoT设备平台-订单批量同步
        Summary: IoT设备平台-订单批量同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_iotbasic_deviceorderbatch_ex_async(request, headers, runtime)

    def import_iotbasic_deviceorderbatch_ex(
        self,
        request: bot_models.ImportIotbasicDeviceorderbatchRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportIotbasicDeviceorderbatchResponse:
        """
        Description: IoT设备平台-订单批量同步
        Summary: IoT设备平台-订单批量同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportIotbasicDeviceorderbatchResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.deviceorderbatch.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_iotbasic_deviceorderbatch_ex_async(
        self,
        request: bot_models.ImportIotbasicDeviceorderbatchRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportIotbasicDeviceorderbatchResponse:
        """
        Description: IoT设备平台-订单批量同步
        Summary: IoT设备平台-订单批量同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportIotbasicDeviceorderbatchResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.deviceorderbatch.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def delete_iotbasic_device(
        self,
        request: bot_models.DeleteIotbasicDeviceRequest,
    ) -> bot_models.DeleteIotbasicDeviceResponse:
        """
        Description: IoT设备平台-删除设备信息
        Summary: IoT设备平台-删除设备信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.delete_iotbasic_device_ex(request, headers, runtime)

    async def delete_iotbasic_device_async(
        self,
        request: bot_models.DeleteIotbasicDeviceRequest,
    ) -> bot_models.DeleteIotbasicDeviceResponse:
        """
        Description: IoT设备平台-删除设备信息
        Summary: IoT设备平台-删除设备信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.delete_iotbasic_device_ex_async(request, headers, runtime)

    def delete_iotbasic_device_ex(
        self,
        request: bot_models.DeleteIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotbasicDeviceResponse:
        """
        Description: IoT设备平台-删除设备信息
        Summary: IoT设备平台-删除设备信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotbasicDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.device.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def delete_iotbasic_device_ex_async(
        self,
        request: bot_models.DeleteIotbasicDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotbasicDeviceResponse:
        """
        Description: IoT设备平台-删除设备信息
        Summary: IoT设备平台-删除设备信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotbasicDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.device.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_devicecontrol(
        self,
        request: bot_models.OperateIotbasicDevicecontrolRequest,
    ) -> bot_models.OperateIotbasicDevicecontrolResponse:
        """
        Description: IoT设备平台-设备远程管控
        Summary: IoT设备平台-设备远程管控
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_devicecontrol_ex(request, headers, runtime)

    async def operate_iotbasic_devicecontrol_async(
        self,
        request: bot_models.OperateIotbasicDevicecontrolRequest,
    ) -> bot_models.OperateIotbasicDevicecontrolResponse:
        """
        Description: IoT设备平台-设备远程管控
        Summary: IoT设备平台-设备远程管控
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_devicecontrol_ex_async(request, headers, runtime)

    def operate_iotbasic_devicecontrol_ex(
        self,
        request: bot_models.OperateIotbasicDevicecontrolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicDevicecontrolResponse:
        """
        Description: IoT设备平台-设备远程管控
        Summary: IoT设备平台-设备远程管控
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicDevicecontrolResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.devicecontrol.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_devicecontrol_ex_async(
        self,
        request: bot_models.OperateIotbasicDevicecontrolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicDevicecontrolResponse:
        """
        Description: IoT设备平台-设备远程管控
        Summary: IoT设备平台-设备远程管控
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicDevicecontrolResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.devicecontrol.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_device_registerresult(
        self,
        request: bot_models.QueryDeviceRegisterresultRequest,
    ) -> bot_models.QueryDeviceRegisterresultResponse:
        """
        Description: IoT设备平台-设备注册结果查询
        Summary: IoT设备平台-设备注册结果查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_device_registerresult_ex(request, headers, runtime)

    async def query_device_registerresult_async(
        self,
        request: bot_models.QueryDeviceRegisterresultRequest,
    ) -> bot_models.QueryDeviceRegisterresultResponse:
        """
        Description: IoT设备平台-设备注册结果查询
        Summary: IoT设备平台-设备注册结果查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_device_registerresult_ex_async(request, headers, runtime)

    def query_device_registerresult_ex(
        self,
        request: bot_models.QueryDeviceRegisterresultRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceRegisterresultResponse:
        """
        Description: IoT设备平台-设备注册结果查询
        Summary: IoT设备平台-设备注册结果查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceRegisterresultResponse(),
            self.do_request('1.0', 'blockchain.bot.device.registerresult.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_device_registerresult_ex_async(
        self,
        request: bot_models.QueryDeviceRegisterresultRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceRegisterresultResponse:
        """
        Description: IoT设备平台-设备注册结果查询
        Summary: IoT设备平台-设备注册结果查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceRegisterresultResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.registerresult.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_device_status(
        self,
        request: bot_models.QueryDeviceStatusRequest,
    ) -> bot_models.QueryDeviceStatusResponse:
        """
        Description: IoT设备平台-设备状态查询
        Summary: IoT设备平台-设备状态查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_device_status_ex(request, headers, runtime)

    async def query_device_status_async(
        self,
        request: bot_models.QueryDeviceStatusRequest,
    ) -> bot_models.QueryDeviceStatusResponse:
        """
        Description: IoT设备平台-设备状态查询
        Summary: IoT设备平台-设备状态查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_device_status_ex_async(request, headers, runtime)

    def query_device_status_ex(
        self,
        request: bot_models.QueryDeviceStatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceStatusResponse:
        """
        Description: IoT设备平台-设备状态查询
        Summary: IoT设备平台-设备状态查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceStatusResponse(),
            self.do_request('1.0', 'blockchain.bot.device.status.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_device_status_ex_async(
        self,
        request: bot_models.QueryDeviceStatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceStatusResponse:
        """
        Description: IoT设备平台-设备状态查询
        Summary: IoT设备平台-设备状态查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceStatusResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.status.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_iotbasic_openapi(
        self,
        request: bot_models.OperateIotbasicOpenapiRequest,
    ) -> bot_models.OperateIotbasicOpenapiResponse:
        """
        Description: IoT设备平台-openApi操作
        Summary: IoT设备平台-openApi操作
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_iotbasic_openapi_ex(request, headers, runtime)

    async def operate_iotbasic_openapi_async(
        self,
        request: bot_models.OperateIotbasicOpenapiRequest,
    ) -> bot_models.OperateIotbasicOpenapiResponse:
        """
        Description: IoT设备平台-openApi操作
        Summary: IoT设备平台-openApi操作
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_iotbasic_openapi_ex_async(request, headers, runtime)

    def operate_iotbasic_openapi_ex(
        self,
        request: bot_models.OperateIotbasicOpenapiRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicOpenapiResponse:
        """
        Description: IoT设备平台-openApi操作
        Summary: IoT设备平台-openApi操作
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicOpenapiResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.openapi.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_iotbasic_openapi_ex_async(
        self,
        request: bot_models.OperateIotbasicOpenapiRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateIotbasicOpenapiResponse:
        """
        Description: IoT设备平台-openApi操作
        Summary: IoT设备平台-openApi操作
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateIotbasicOpenapiResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.openapi.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotbasic_devicecollect(
        self,
        request: bot_models.QueryIotbasicDevicecollectRequest,
    ) -> bot_models.QueryIotbasicDevicecollectResponse:
        """
        Description: 上链数据分页查询
        Summary: 上链数据分页查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotbasic_devicecollect_ex(request, headers, runtime)

    async def query_iotbasic_devicecollect_async(
        self,
        request: bot_models.QueryIotbasicDevicecollectRequest,
    ) -> bot_models.QueryIotbasicDevicecollectResponse:
        """
        Description: 上链数据分页查询
        Summary: 上链数据分页查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotbasic_devicecollect_ex_async(request, headers, runtime)

    def query_iotbasic_devicecollect_ex(
        self,
        request: bot_models.QueryIotbasicDevicecollectRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotbasicDevicecollectResponse:
        """
        Description: 上链数据分页查询
        Summary: 上链数据分页查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotbasicDevicecollectResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.devicecollect.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotbasic_devicecollect_ex_async(
        self,
        request: bot_models.QueryIotbasicDevicecollectRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotbasicDevicecollectResponse:
        """
        Description: 上链数据分页查询
        Summary: 上链数据分页查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotbasicDevicecollectResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.devicecollect.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotbasic_deviceorder(
        self,
        request: bot_models.QueryIotbasicDeviceorderRequest,
    ) -> bot_models.QueryIotbasicDeviceorderResponse:
        """
        Description: 订单上链数据分页查询
        Summary: 订单上链数据分页查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotbasic_deviceorder_ex(request, headers, runtime)

    async def query_iotbasic_deviceorder_async(
        self,
        request: bot_models.QueryIotbasicDeviceorderRequest,
    ) -> bot_models.QueryIotbasicDeviceorderResponse:
        """
        Description: 订单上链数据分页查询
        Summary: 订单上链数据分页查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotbasic_deviceorder_ex_async(request, headers, runtime)

    def query_iotbasic_deviceorder_ex(
        self,
        request: bot_models.QueryIotbasicDeviceorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotbasicDeviceorderResponse:
        """
        Description: 订单上链数据分页查询
        Summary: 订单上链数据分页查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotbasicDeviceorderResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.deviceorder.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotbasic_deviceorder_ex_async(
        self,
        request: bot_models.QueryIotbasicDeviceorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotbasicDeviceorderResponse:
        """
        Description: 订单上链数据分页查询
        Summary: 订单上链数据分页查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotbasicDeviceorderResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.deviceorder.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_iotbasic_meterdata(
        self,
        request: bot_models.PushIotbasicMeterdataRequest,
    ) -> bot_models.PushIotbasicMeterdataResponse:
        """
        Description: IoT设备平台-订单数据推送中台
        Summary: IoT设备平台-订单数据推送中台
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_iotbasic_meterdata_ex(request, headers, runtime)

    async def push_iotbasic_meterdata_async(
        self,
        request: bot_models.PushIotbasicMeterdataRequest,
    ) -> bot_models.PushIotbasicMeterdataResponse:
        """
        Description: IoT设备平台-订单数据推送中台
        Summary: IoT设备平台-订单数据推送中台
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_iotbasic_meterdata_ex_async(request, headers, runtime)

    def push_iotbasic_meterdata_ex(
        self,
        request: bot_models.PushIotbasicMeterdataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushIotbasicMeterdataResponse:
        """
        Description: IoT设备平台-订单数据推送中台
        Summary: IoT设备平台-订单数据推送中台
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushIotbasicMeterdataResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.meterdata.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_iotbasic_meterdata_ex_async(
        self,
        request: bot_models.PushIotbasicMeterdataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushIotbasicMeterdataResponse:
        """
        Description: IoT设备平台-订单数据推送中台
        Summary: IoT设备平台-订单数据推送中台
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushIotbasicMeterdataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.meterdata.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def save_iotbasic_customer(
        self,
        request: bot_models.SaveIotbasicCustomerRequest,
    ) -> bot_models.SaveIotbasicCustomerResponse:
        """
        Description: IoT设备平台-客户新增
        Summary: IoT设备平台-中台签约客户同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.save_iotbasic_customer_ex(request, headers, runtime)

    async def save_iotbasic_customer_async(
        self,
        request: bot_models.SaveIotbasicCustomerRequest,
    ) -> bot_models.SaveIotbasicCustomerResponse:
        """
        Description: IoT设备平台-客户新增
        Summary: IoT设备平台-中台签约客户同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.save_iotbasic_customer_ex_async(request, headers, runtime)

    def save_iotbasic_customer_ex(
        self,
        request: bot_models.SaveIotbasicCustomerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SaveIotbasicCustomerResponse:
        """
        Description: IoT设备平台-客户新增
        Summary: IoT设备平台-中台签约客户同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SaveIotbasicCustomerResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.customer.save', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def save_iotbasic_customer_ex_async(
        self,
        request: bot_models.SaveIotbasicCustomerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SaveIotbasicCustomerResponse:
        """
        Description: IoT设备平台-客户新增
        Summary: IoT设备平台-中台签约客户同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SaveIotbasicCustomerResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.customer.save', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def notify_thirddevice_message(
        self,
        request: bot_models.NotifyThirddeviceMessageRequest,
    ) -> bot_models.NotifyThirddeviceMessageResponse:
        """
        Description: IoT设备平台-设备消息同步
        Summary: IoT设备平台-设备消息同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.notify_thirddevice_message_ex(request, headers, runtime)

    async def notify_thirddevice_message_async(
        self,
        request: bot_models.NotifyThirddeviceMessageRequest,
    ) -> bot_models.NotifyThirddeviceMessageResponse:
        """
        Description: IoT设备平台-设备消息同步
        Summary: IoT设备平台-设备消息同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.notify_thirddevice_message_ex_async(request, headers, runtime)

    def notify_thirddevice_message_ex(
        self,
        request: bot_models.NotifyThirddeviceMessageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.NotifyThirddeviceMessageResponse:
        """
        Description: IoT设备平台-设备消息同步
        Summary: IoT设备平台-设备消息同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.NotifyThirddeviceMessageResponse(),
            self.do_request('1.0', 'blockchain.bot.thirddevice.message.notify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def notify_thirddevice_message_ex_async(
        self,
        request: bot_models.NotifyThirddeviceMessageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.NotifyThirddeviceMessageResponse:
        """
        Description: IoT设备平台-设备消息同步
        Summary: IoT设备平台-设备消息同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.NotifyThirddeviceMessageResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thirddevice.message.notify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def register_iotbasic_corpjoin(
        self,
        request: bot_models.RegisterIotbasicCorpjoinRequest,
    ) -> bot_models.RegisterIotbasicCorpjoinResponse:
        """
        Description: Iotbasic-厂商入驻
        Summary: Iotbasic-厂商入驻
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.register_iotbasic_corpjoin_ex(request, headers, runtime)

    async def register_iotbasic_corpjoin_async(
        self,
        request: bot_models.RegisterIotbasicCorpjoinRequest,
    ) -> bot_models.RegisterIotbasicCorpjoinResponse:
        """
        Description: Iotbasic-厂商入驻
        Summary: Iotbasic-厂商入驻
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.register_iotbasic_corpjoin_ex_async(request, headers, runtime)

    def register_iotbasic_corpjoin_ex(
        self,
        request: bot_models.RegisterIotbasicCorpjoinRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RegisterIotbasicCorpjoinResponse:
        """
        Description: Iotbasic-厂商入驻
        Summary: Iotbasic-厂商入驻
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RegisterIotbasicCorpjoinResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.corpjoin.register', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def register_iotbasic_corpjoin_ex_async(
        self,
        request: bot_models.RegisterIotbasicCorpjoinRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RegisterIotbasicCorpjoinResponse:
        """
        Description: Iotbasic-厂商入驻
        Summary: Iotbasic-厂商入驻
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RegisterIotbasicCorpjoinResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.corpjoin.register', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_txtransaction_device(
        self,
        request: bot_models.QueryTxtransactionDeviceRequest,
    ) -> bot_models.QueryTxtransactionDeviceResponse:
        """
        Description: IoT设备平台-查询设备链上资产详情
        Summary: IoT设备平台-查询设备链上资产详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_txtransaction_device_ex(request, headers, runtime)

    async def query_txtransaction_device_async(
        self,
        request: bot_models.QueryTxtransactionDeviceRequest,
    ) -> bot_models.QueryTxtransactionDeviceResponse:
        """
        Description: IoT设备平台-查询设备链上资产详情
        Summary: IoT设备平台-查询设备链上资产详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_txtransaction_device_ex_async(request, headers, runtime)

    def query_txtransaction_device_ex(
        self,
        request: bot_models.QueryTxtransactionDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTxtransactionDeviceResponse:
        """
        Description: IoT设备平台-查询设备链上资产详情
        Summary: IoT设备平台-查询设备链上资产详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTxtransactionDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.txtransaction.device.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_txtransaction_device_ex_async(
        self,
        request: bot_models.QueryTxtransactionDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTxtransactionDeviceResponse:
        """
        Description: IoT设备平台-查询设备链上资产详情
        Summary: IoT设备平台-查询设备链上资产详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTxtransactionDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.txtransaction.device.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_txtransaction_chaindata(
        self,
        request: bot_models.QueryTxtransactionChaindataRequest,
    ) -> bot_models.QueryTxtransactionChaindataResponse:
        """
        Description: IoT设备平台-查询业务数据链上资产详情
        Summary: IoT设备平台-查询业务数据链上资产详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_txtransaction_chaindata_ex(request, headers, runtime)

    async def query_txtransaction_chaindata_async(
        self,
        request: bot_models.QueryTxtransactionChaindataRequest,
    ) -> bot_models.QueryTxtransactionChaindataResponse:
        """
        Description: IoT设备平台-查询业务数据链上资产详情
        Summary: IoT设备平台-查询业务数据链上资产详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_txtransaction_chaindata_ex_async(request, headers, runtime)

    def query_txtransaction_chaindata_ex(
        self,
        request: bot_models.QueryTxtransactionChaindataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTxtransactionChaindataResponse:
        """
        Description: IoT设备平台-查询业务数据链上资产详情
        Summary: IoT设备平台-查询业务数据链上资产详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTxtransactionChaindataResponse(),
            self.do_request('1.0', 'blockchain.bot.txtransaction.chaindata.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_txtransaction_chaindata_ex_async(
        self,
        request: bot_models.QueryTxtransactionChaindataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTxtransactionChaindataResponse:
        """
        Description: IoT设备平台-查询业务数据链上资产详情
        Summary: IoT设备平台-查询业务数据链上资产详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTxtransactionChaindataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.txtransaction.chaindata.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def init_iotbasic_devicekey(
        self,
        request: bot_models.InitIotbasicDevicekeyRequest,
    ) -> bot_models.InitIotbasicDevicekeyResponse:
        """
        Description: IoT设备平台-生成云上认证设备认证密钥
        Summary: IoT设备平台-生成云上认证设备认证密钥
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.init_iotbasic_devicekey_ex(request, headers, runtime)

    async def init_iotbasic_devicekey_async(
        self,
        request: bot_models.InitIotbasicDevicekeyRequest,
    ) -> bot_models.InitIotbasicDevicekeyResponse:
        """
        Description: IoT设备平台-生成云上认证设备认证密钥
        Summary: IoT设备平台-生成云上认证设备认证密钥
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.init_iotbasic_devicekey_ex_async(request, headers, runtime)

    def init_iotbasic_devicekey_ex(
        self,
        request: bot_models.InitIotbasicDevicekeyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.InitIotbasicDevicekeyResponse:
        """
        Description: IoT设备平台-生成云上认证设备认证密钥
        Summary: IoT设备平台-生成云上认证设备认证密钥
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.InitIotbasicDevicekeyResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.devicekey.init', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def init_iotbasic_devicekey_ex_async(
        self,
        request: bot_models.InitIotbasicDevicekeyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.InitIotbasicDevicekeyResponse:
        """
        Description: IoT设备平台-生成云上认证设备认证密钥
        Summary: IoT设备平台-生成云上认证设备认证密钥
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.InitIotbasicDevicekeyResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.devicekey.init', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def set_device_property(
        self,
        request: bot_models.SetDevicePropertyRequest,
    ) -> bot_models.SetDevicePropertyResponse:
        """
        Description: IoT设备平台-设置设备属性
        Summary: IoT设备平台-设置设备属性
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.set_device_property_ex(request, headers, runtime)

    async def set_device_property_async(
        self,
        request: bot_models.SetDevicePropertyRequest,
    ) -> bot_models.SetDevicePropertyResponse:
        """
        Description: IoT设备平台-设置设备属性
        Summary: IoT设备平台-设置设备属性
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.set_device_property_ex_async(request, headers, runtime)

    def set_device_property_ex(
        self,
        request: bot_models.SetDevicePropertyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SetDevicePropertyResponse:
        """
        Description: IoT设备平台-设置设备属性
        Summary: IoT设备平台-设置设备属性
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SetDevicePropertyResponse(),
            self.do_request('1.0', 'blockchain.bot.device.property.set', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def set_device_property_ex_async(
        self,
        request: bot_models.SetDevicePropertyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SetDevicePropertyResponse:
        """
        Description: IoT设备平台-设置设备属性
        Summary: IoT设备平台-设置设备属性
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SetDevicePropertyResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.property.set', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def set_devicelist_property(
        self,
        request: bot_models.SetDevicelistPropertyRequest,
    ) -> bot_models.SetDevicelistPropertyResponse:
        """
        Description: IoT设备平台-批量设置设备属性
        Summary: IoT设备平台-批量设置设备属性
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.set_devicelist_property_ex(request, headers, runtime)

    async def set_devicelist_property_async(
        self,
        request: bot_models.SetDevicelistPropertyRequest,
    ) -> bot_models.SetDevicelistPropertyResponse:
        """
        Description: IoT设备平台-批量设置设备属性
        Summary: IoT设备平台-批量设置设备属性
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.set_devicelist_property_ex_async(request, headers, runtime)

    def set_devicelist_property_ex(
        self,
        request: bot_models.SetDevicelistPropertyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SetDevicelistPropertyResponse:
        """
        Description: IoT设备平台-批量设置设备属性
        Summary: IoT设备平台-批量设置设备属性
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SetDevicelistPropertyResponse(),
            self.do_request('1.0', 'blockchain.bot.devicelist.property.set', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def set_devicelist_property_ex_async(
        self,
        request: bot_models.SetDevicelistPropertyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SetDevicelistPropertyResponse:
        """
        Description: IoT设备平台-批量设置设备属性
        Summary: IoT设备平台-批量设置设备属性
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SetDevicelistPropertyResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.devicelist.property.set', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotbasic_categorylist(
        self,
        request: bot_models.QueryIotbasicCategorylistRequest,
    ) -> bot_models.QueryIotbasicCategorylistResponse:
        """
        Description: iotbasic-查询品类列表
        Summary: iotbasic-查询品类列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotbasic_categorylist_ex(request, headers, runtime)

    async def query_iotbasic_categorylist_async(
        self,
        request: bot_models.QueryIotbasicCategorylistRequest,
    ) -> bot_models.QueryIotbasicCategorylistResponse:
        """
        Description: iotbasic-查询品类列表
        Summary: iotbasic-查询品类列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotbasic_categorylist_ex_async(request, headers, runtime)

    def query_iotbasic_categorylist_ex(
        self,
        request: bot_models.QueryIotbasicCategorylistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotbasicCategorylistResponse:
        """
        Description: iotbasic-查询品类列表
        Summary: iotbasic-查询品类列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotbasicCategorylistResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.categorylist.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotbasic_categorylist_ex_async(
        self,
        request: bot_models.QueryIotbasicCategorylistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotbasicCategorylistResponse:
        """
        Description: iotbasic-查询品类列表
        Summary: iotbasic-查询品类列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotbasicCategorylistResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.categorylist.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotbasic_projectspacelist(
        self,
        request: bot_models.QueryIotbasicProjectspacelistRequest,
    ) -> bot_models.QueryIotbasicProjectspacelistResponse:
        """
        Description: iotbasic-查询项目空间列表
        Summary: iotbasic-查询项目空间列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotbasic_projectspacelist_ex(request, headers, runtime)

    async def query_iotbasic_projectspacelist_async(
        self,
        request: bot_models.QueryIotbasicProjectspacelistRequest,
    ) -> bot_models.QueryIotbasicProjectspacelistResponse:
        """
        Description: iotbasic-查询项目空间列表
        Summary: iotbasic-查询项目空间列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotbasic_projectspacelist_ex_async(request, headers, runtime)

    def query_iotbasic_projectspacelist_ex(
        self,
        request: bot_models.QueryIotbasicProjectspacelistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotbasicProjectspacelistResponse:
        """
        Description: iotbasic-查询项目空间列表
        Summary: iotbasic-查询项目空间列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotbasicProjectspacelistResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.projectspacelist.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotbasic_projectspacelist_ex_async(
        self,
        request: bot_models.QueryIotbasicProjectspacelistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotbasicProjectspacelistResponse:
        """
        Description: iotbasic-查询项目空间列表
        Summary: iotbasic-查询项目空间列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotbasicProjectspacelistResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.projectspacelist.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def register_devicecorp_customer(
        self,
        request: bot_models.RegisterDevicecorpCustomerRequest,
    ) -> bot_models.RegisterDevicecorpCustomerResponse:
        """
        Description: iotbasic-设备厂商入驻
        Summary: iotbasic-设备厂商入驻
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.register_devicecorp_customer_ex(request, headers, runtime)

    async def register_devicecorp_customer_async(
        self,
        request: bot_models.RegisterDevicecorpCustomerRequest,
    ) -> bot_models.RegisterDevicecorpCustomerResponse:
        """
        Description: iotbasic-设备厂商入驻
        Summary: iotbasic-设备厂商入驻
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.register_devicecorp_customer_ex_async(request, headers, runtime)

    def register_devicecorp_customer_ex(
        self,
        request: bot_models.RegisterDevicecorpCustomerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RegisterDevicecorpCustomerResponse:
        """
        Description: iotbasic-设备厂商入驻
        Summary: iotbasic-设备厂商入驻
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RegisterDevicecorpCustomerResponse(),
            self.do_request('1.0', 'blockchain.bot.devicecorp.customer.register', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def register_devicecorp_customer_ex_async(
        self,
        request: bot_models.RegisterDevicecorpCustomerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RegisterDevicecorpCustomerResponse:
        """
        Description: iotbasic-设备厂商入驻
        Summary: iotbasic-设备厂商入驻
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RegisterDevicecorpCustomerResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.devicecorp.customer.register', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_devicecorp_productinfo(
        self,
        request: bot_models.GetDevicecorpProductinfoRequest,
    ) -> bot_models.GetDevicecorpProductinfoResponse:
        """
        Description: iotbasic-设备厂商产品查询
        Summary: iotbasic-设备厂商产品查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_devicecorp_productinfo_ex(request, headers, runtime)

    async def get_devicecorp_productinfo_async(
        self,
        request: bot_models.GetDevicecorpProductinfoRequest,
    ) -> bot_models.GetDevicecorpProductinfoResponse:
        """
        Description: iotbasic-设备厂商产品查询
        Summary: iotbasic-设备厂商产品查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_devicecorp_productinfo_ex_async(request, headers, runtime)

    def get_devicecorp_productinfo_ex(
        self,
        request: bot_models.GetDevicecorpProductinfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDevicecorpProductinfoResponse:
        """
        Description: iotbasic-设备厂商产品查询
        Summary: iotbasic-设备厂商产品查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDevicecorpProductinfoResponse(),
            self.do_request('1.0', 'blockchain.bot.devicecorp.productinfo.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_devicecorp_productinfo_ex_async(
        self,
        request: bot_models.GetDevicecorpProductinfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDevicecorpProductinfoResponse:
        """
        Description: iotbasic-设备厂商产品查询
        Summary: iotbasic-设备厂商产品查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDevicecorpProductinfoResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.devicecorp.productinfo.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def add_devicecorp_deviceattributes(
        self,
        request: bot_models.AddDevicecorpDeviceattributesRequest,
    ) -> bot_models.AddDevicecorpDeviceattributesResponse:
        """
        Description: iotbasic-添加设备厂商设备属性
        Summary: iotbasic-添加设备厂商设备属性
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.add_devicecorp_deviceattributes_ex(request, headers, runtime)

    async def add_devicecorp_deviceattributes_async(
        self,
        request: bot_models.AddDevicecorpDeviceattributesRequest,
    ) -> bot_models.AddDevicecorpDeviceattributesResponse:
        """
        Description: iotbasic-添加设备厂商设备属性
        Summary: iotbasic-添加设备厂商设备属性
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.add_devicecorp_deviceattributes_ex_async(request, headers, runtime)

    def add_devicecorp_deviceattributes_ex(
        self,
        request: bot_models.AddDevicecorpDeviceattributesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddDevicecorpDeviceattributesResponse:
        """
        Description: iotbasic-添加设备厂商设备属性
        Summary: iotbasic-添加设备厂商设备属性
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddDevicecorpDeviceattributesResponse(),
            self.do_request('1.0', 'blockchain.bot.devicecorp.deviceattributes.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def add_devicecorp_deviceattributes_ex_async(
        self,
        request: bot_models.AddDevicecorpDeviceattributesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddDevicecorpDeviceattributesResponse:
        """
        Description: iotbasic-添加设备厂商设备属性
        Summary: iotbasic-添加设备厂商设备属性
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddDevicecorpDeviceattributesResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.devicecorp.deviceattributes.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_device_thingservice(
        self,
        request: bot_models.ExecDeviceThingserviceRequest,
    ) -> bot_models.ExecDeviceThingserviceResponse:
        """
        Description: iotbasic-指定设备上调用指定服务
        Summary: iotbasic-指定设备上调用指定服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_device_thingservice_ex(request, headers, runtime)

    async def exec_device_thingservice_async(
        self,
        request: bot_models.ExecDeviceThingserviceRequest,
    ) -> bot_models.ExecDeviceThingserviceResponse:
        """
        Description: iotbasic-指定设备上调用指定服务
        Summary: iotbasic-指定设备上调用指定服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_device_thingservice_ex_async(request, headers, runtime)

    def exec_device_thingservice_ex(
        self,
        request: bot_models.ExecDeviceThingserviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecDeviceThingserviceResponse:
        """
        Description: iotbasic-指定设备上调用指定服务
        Summary: iotbasic-指定设备上调用指定服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecDeviceThingserviceResponse(),
            self.do_request('1.0', 'blockchain.bot.device.thingservice.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_device_thingservice_ex_async(
        self,
        request: bot_models.ExecDeviceThingserviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecDeviceThingserviceResponse:
        """
        Description: iotbasic-指定设备上调用指定服务
        Summary: iotbasic-指定设备上调用指定服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecDeviceThingserviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.thingservice.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_device_thingmodel(
        self,
        request: bot_models.QueryDeviceThingmodelRequest,
    ) -> bot_models.QueryDeviceThingmodelResponse:
        """
        Description: iotbasic-查看产品物模型功能定义
        Summary: iotbasic-查看产品物模型功能定义
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_device_thingmodel_ex(request, headers, runtime)

    async def query_device_thingmodel_async(
        self,
        request: bot_models.QueryDeviceThingmodelRequest,
    ) -> bot_models.QueryDeviceThingmodelResponse:
        """
        Description: iotbasic-查看产品物模型功能定义
        Summary: iotbasic-查看产品物模型功能定义
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_device_thingmodel_ex_async(request, headers, runtime)

    def query_device_thingmodel_ex(
        self,
        request: bot_models.QueryDeviceThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceThingmodelResponse:
        """
        Description: iotbasic-查看产品物模型功能定义
        Summary: iotbasic-查看产品物模型功能定义
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceThingmodelResponse(),
            self.do_request('1.0', 'blockchain.bot.device.thingmodel.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_device_thingmodel_ex_async(
        self,
        request: bot_models.QueryDeviceThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceThingmodelResponse:
        """
        Description: iotbasic-查看产品物模型功能定义
        Summary: iotbasic-查看产品物模型功能定义
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceThingmodelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.thingmodel.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_device_modeldata(
        self,
        request: bot_models.QueryDeviceModeldataRequest,
    ) -> bot_models.QueryDeviceModeldataResponse:
        """
        Description: iotbasic-查询设备物模型数据
        Summary: iotbasic-查询设备物模型数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_device_modeldata_ex(request, headers, runtime)

    async def query_device_modeldata_async(
        self,
        request: bot_models.QueryDeviceModeldataRequest,
    ) -> bot_models.QueryDeviceModeldataResponse:
        """
        Description: iotbasic-查询设备物模型数据
        Summary: iotbasic-查询设备物模型数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_device_modeldata_ex_async(request, headers, runtime)

    def query_device_modeldata_ex(
        self,
        request: bot_models.QueryDeviceModeldataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceModeldataResponse:
        """
        Description: iotbasic-查询设备物模型数据
        Summary: iotbasic-查询设备物模型数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceModeldataResponse(),
            self.do_request('1.0', 'blockchain.bot.device.modeldata.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_device_modeldata_ex_async(
        self,
        request: bot_models.QueryDeviceModeldataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceModeldataResponse:
        """
        Description: iotbasic-查询设备物模型数据
        Summary: iotbasic-查询设备物模型数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceModeldataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.modeldata.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_devicecorp_device(
        self,
        request: bot_models.CreateDevicecorpDeviceRequest,
    ) -> bot_models.CreateDevicecorpDeviceResponse:
        """
        Description: iotbasic-设备厂商注册设备
        Summary: iotbasic-设备厂商注册设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_devicecorp_device_ex(request, headers, runtime)

    async def create_devicecorp_device_async(
        self,
        request: bot_models.CreateDevicecorpDeviceRequest,
    ) -> bot_models.CreateDevicecorpDeviceResponse:
        """
        Description: iotbasic-设备厂商注册设备
        Summary: iotbasic-设备厂商注册设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_devicecorp_device_ex_async(request, headers, runtime)

    def create_devicecorp_device_ex(
        self,
        request: bot_models.CreateDevicecorpDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDevicecorpDeviceResponse:
        """
        Description: iotbasic-设备厂商注册设备
        Summary: iotbasic-设备厂商注册设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDevicecorpDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.devicecorp.device.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_devicecorp_device_ex_async(
        self,
        request: bot_models.CreateDevicecorpDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDevicecorpDeviceResponse:
        """
        Description: iotbasic-设备厂商注册设备
        Summary: iotbasic-设备厂商注册设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDevicecorpDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.devicecorp.device.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def batchcreate_devicecorp_device(
        self,
        request: bot_models.BatchcreateDevicecorpDeviceRequest,
    ) -> bot_models.BatchcreateDevicecorpDeviceResponse:
        """
        Description: iotbasic-设备厂商批量注册设备
        Summary: iotbasic-设备厂商批量注册设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.batchcreate_devicecorp_device_ex(request, headers, runtime)

    async def batchcreate_devicecorp_device_async(
        self,
        request: bot_models.BatchcreateDevicecorpDeviceRequest,
    ) -> bot_models.BatchcreateDevicecorpDeviceResponse:
        """
        Description: iotbasic-设备厂商批量注册设备
        Summary: iotbasic-设备厂商批量注册设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.batchcreate_devicecorp_device_ex_async(request, headers, runtime)

    def batchcreate_devicecorp_device_ex(
        self,
        request: bot_models.BatchcreateDevicecorpDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.BatchcreateDevicecorpDeviceResponse:
        """
        Description: iotbasic-设备厂商批量注册设备
        Summary: iotbasic-设备厂商批量注册设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.BatchcreateDevicecorpDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.devicecorp.device.batchcreate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def batchcreate_devicecorp_device_ex_async(
        self,
        request: bot_models.BatchcreateDevicecorpDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.BatchcreateDevicecorpDeviceResponse:
        """
        Description: iotbasic-设备厂商批量注册设备
        Summary: iotbasic-设备厂商批量注册设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.BatchcreateDevicecorpDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.devicecorp.device.batchcreate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_devicecorp_customerregisterresult(
        self,
        request: bot_models.QueryDevicecorpCustomerregisterresultRequest,
    ) -> bot_models.QueryDevicecorpCustomerregisterresultResponse:
        """
        Description: iotbasic-查询设备厂商企业注册结果
        Summary: 查询设备厂商企业注册结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_devicecorp_customerregisterresult_ex(request, headers, runtime)

    async def query_devicecorp_customerregisterresult_async(
        self,
        request: bot_models.QueryDevicecorpCustomerregisterresultRequest,
    ) -> bot_models.QueryDevicecorpCustomerregisterresultResponse:
        """
        Description: iotbasic-查询设备厂商企业注册结果
        Summary: 查询设备厂商企业注册结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_devicecorp_customerregisterresult_ex_async(request, headers, runtime)

    def query_devicecorp_customerregisterresult_ex(
        self,
        request: bot_models.QueryDevicecorpCustomerregisterresultRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDevicecorpCustomerregisterresultResponse:
        """
        Description: iotbasic-查询设备厂商企业注册结果
        Summary: 查询设备厂商企业注册结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDevicecorpCustomerregisterresultResponse(),
            self.do_request('1.0', 'blockchain.bot.devicecorp.customerregisterresult.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_devicecorp_customerregisterresult_ex_async(
        self,
        request: bot_models.QueryDevicecorpCustomerregisterresultRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDevicecorpCustomerregisterresultResponse:
        """
        Description: iotbasic-查询设备厂商企业注册结果
        Summary: 查询设备厂商企业注册结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDevicecorpCustomerregisterresultResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.devicecorp.customerregisterresult.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def operate_devicecorp_devicecontrol(
        self,
        request: bot_models.OperateDevicecorpDevicecontrolRequest,
    ) -> bot_models.OperateDevicecorpDevicecontrolResponse:
        """
        Description: iotbasic-管控设备厂商设备
        Summary: iotbasic-管控设备厂商设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.operate_devicecorp_devicecontrol_ex(request, headers, runtime)

    async def operate_devicecorp_devicecontrol_async(
        self,
        request: bot_models.OperateDevicecorpDevicecontrolRequest,
    ) -> bot_models.OperateDevicecorpDevicecontrolResponse:
        """
        Description: iotbasic-管控设备厂商设备
        Summary: iotbasic-管控设备厂商设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.operate_devicecorp_devicecontrol_ex_async(request, headers, runtime)

    def operate_devicecorp_devicecontrol_ex(
        self,
        request: bot_models.OperateDevicecorpDevicecontrolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateDevicecorpDevicecontrolResponse:
        """
        Description: iotbasic-管控设备厂商设备
        Summary: iotbasic-管控设备厂商设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateDevicecorpDevicecontrolResponse(),
            self.do_request('1.0', 'blockchain.bot.devicecorp.devicecontrol.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def operate_devicecorp_devicecontrol_ex_async(
        self,
        request: bot_models.OperateDevicecorpDevicecontrolRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OperateDevicecorpDevicecontrolResponse:
        """
        Description: iotbasic-管控设备厂商设备
        Summary: iotbasic-管控设备厂商设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OperateDevicecorpDevicecontrolResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.devicecorp.devicecontrol.operate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_devicecorp_thingmodel(
        self,
        request: bot_models.CreateDevicecorpThingmodelRequest,
    ) -> bot_models.CreateDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商创建物模型
        Summary: iotbasic-设备厂商创建物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_devicecorp_thingmodel_ex(request, headers, runtime)

    async def create_devicecorp_thingmodel_async(
        self,
        request: bot_models.CreateDevicecorpThingmodelRequest,
    ) -> bot_models.CreateDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商创建物模型
        Summary: iotbasic-设备厂商创建物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_devicecorp_thingmodel_ex_async(request, headers, runtime)

    def create_devicecorp_thingmodel_ex(
        self,
        request: bot_models.CreateDevicecorpThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商创建物模型
        Summary: iotbasic-设备厂商创建物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDevicecorpThingmodelResponse(),
            self.do_request('1.0', 'blockchain.bot.devicecorp.thingmodel.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_devicecorp_thingmodel_ex_async(
        self,
        request: bot_models.CreateDevicecorpThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商创建物模型
        Summary: iotbasic-设备厂商创建物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDevicecorpThingmodelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.devicecorp.thingmodel.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_devicecorp_thingmodel(
        self,
        request: bot_models.UpdateDevicecorpThingmodelRequest,
    ) -> bot_models.UpdateDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商修改物模型
        Summary: iotbasic-设备厂商修改物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_devicecorp_thingmodel_ex(request, headers, runtime)

    async def update_devicecorp_thingmodel_async(
        self,
        request: bot_models.UpdateDevicecorpThingmodelRequest,
    ) -> bot_models.UpdateDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商修改物模型
        Summary: iotbasic-设备厂商修改物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_devicecorp_thingmodel_ex_async(request, headers, runtime)

    def update_devicecorp_thingmodel_ex(
        self,
        request: bot_models.UpdateDevicecorpThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商修改物模型
        Summary: iotbasic-设备厂商修改物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateDevicecorpThingmodelResponse(),
            self.do_request('1.0', 'blockchain.bot.devicecorp.thingmodel.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_devicecorp_thingmodel_ex_async(
        self,
        request: bot_models.UpdateDevicecorpThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商修改物模型
        Summary: iotbasic-设备厂商修改物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateDevicecorpThingmodelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.devicecorp.thingmodel.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def delete_devicecorp_thingmodel(
        self,
        request: bot_models.DeleteDevicecorpThingmodelRequest,
    ) -> bot_models.DeleteDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商删除物模型
        Summary: iotbasic-设备厂商删除物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.delete_devicecorp_thingmodel_ex(request, headers, runtime)

    async def delete_devicecorp_thingmodel_async(
        self,
        request: bot_models.DeleteDevicecorpThingmodelRequest,
    ) -> bot_models.DeleteDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商删除物模型
        Summary: iotbasic-设备厂商删除物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.delete_devicecorp_thingmodel_ex_async(request, headers, runtime)

    def delete_devicecorp_thingmodel_ex(
        self,
        request: bot_models.DeleteDevicecorpThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商删除物模型
        Summary: iotbasic-设备厂商删除物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteDevicecorpThingmodelResponse(),
            self.do_request('1.0', 'blockchain.bot.devicecorp.thingmodel.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def delete_devicecorp_thingmodel_ex_async(
        self,
        request: bot_models.DeleteDevicecorpThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商删除物模型
        Summary: iotbasic-设备厂商删除物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteDevicecorpThingmodelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.devicecorp.thingmodel.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def publish_devicecorp_thingmodel(
        self,
        request: bot_models.PublishDevicecorpThingmodelRequest,
    ) -> bot_models.PublishDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商发布物模型
        Summary: iotbasic-设备厂商发布物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.publish_devicecorp_thingmodel_ex(request, headers, runtime)

    async def publish_devicecorp_thingmodel_async(
        self,
        request: bot_models.PublishDevicecorpThingmodelRequest,
    ) -> bot_models.PublishDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商发布物模型
        Summary: iotbasic-设备厂商发布物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.publish_devicecorp_thingmodel_ex_async(request, headers, runtime)

    def publish_devicecorp_thingmodel_ex(
        self,
        request: bot_models.PublishDevicecorpThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PublishDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商发布物模型
        Summary: iotbasic-设备厂商发布物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PublishDevicecorpThingmodelResponse(),
            self.do_request('1.0', 'blockchain.bot.devicecorp.thingmodel.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def publish_devicecorp_thingmodel_ex_async(
        self,
        request: bot_models.PublishDevicecorpThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PublishDevicecorpThingmodelResponse:
        """
        Description: iotbasic-设备厂商发布物模型
        Summary: iotbasic-设备厂商发布物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PublishDevicecorpThingmodelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.devicecorp.thingmodel.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_digitalkey_withholdsign(
        self,
        request: bot_models.CreateDigitalkeyWithholdsignRequest,
    ) -> bot_models.CreateDigitalkeyWithholdsignResponse:
        """
        Description: 代扣签约链接获取
        Summary: 代扣签约链接获取
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_digitalkey_withholdsign_ex(request, headers, runtime)

    async def create_digitalkey_withholdsign_async(
        self,
        request: bot_models.CreateDigitalkeyWithholdsignRequest,
    ) -> bot_models.CreateDigitalkeyWithholdsignResponse:
        """
        Description: 代扣签约链接获取
        Summary: 代扣签约链接获取
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_digitalkey_withholdsign_ex_async(request, headers, runtime)

    def create_digitalkey_withholdsign_ex(
        self,
        request: bot_models.CreateDigitalkeyWithholdsignRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDigitalkeyWithholdsignResponse:
        """
        Description: 代扣签约链接获取
        Summary: 代扣签约链接获取
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDigitalkeyWithholdsignResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.withholdsign.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_digitalkey_withholdsign_ex_async(
        self,
        request: bot_models.CreateDigitalkeyWithholdsignRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDigitalkeyWithholdsignResponse:
        """
        Description: 代扣签约链接获取
        Summary: 代扣签约链接获取
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDigitalkeyWithholdsignResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.withholdsign.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def unbind_digitalkey_withholdsign(
        self,
        request: bot_models.UnbindDigitalkeyWithholdsignRequest,
    ) -> bot_models.UnbindDigitalkeyWithholdsignResponse:
        """
        Description: 代扣签约解除
        Summary: 代扣签约解除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.unbind_digitalkey_withholdsign_ex(request, headers, runtime)

    async def unbind_digitalkey_withholdsign_async(
        self,
        request: bot_models.UnbindDigitalkeyWithholdsignRequest,
    ) -> bot_models.UnbindDigitalkeyWithholdsignResponse:
        """
        Description: 代扣签约解除
        Summary: 代扣签约解除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.unbind_digitalkey_withholdsign_ex_async(request, headers, runtime)

    def unbind_digitalkey_withholdsign_ex(
        self,
        request: bot_models.UnbindDigitalkeyWithholdsignRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UnbindDigitalkeyWithholdsignResponse:
        """
        Description: 代扣签约解除
        Summary: 代扣签约解除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UnbindDigitalkeyWithholdsignResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.withholdsign.unbind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def unbind_digitalkey_withholdsign_ex_async(
        self,
        request: bot_models.UnbindDigitalkeyWithholdsignRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UnbindDigitalkeyWithholdsignResponse:
        """
        Description: 代扣签约解除
        Summary: 代扣签约解除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UnbindDigitalkeyWithholdsignResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.withholdsign.unbind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pay_digitalkey_withhold(
        self,
        request: bot_models.PayDigitalkeyWithholdRequest,
    ) -> bot_models.PayDigitalkeyWithholdResponse:
        """
        Description: 网约车代扣支付
        Summary: 网约车代扣支付
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pay_digitalkey_withhold_ex(request, headers, runtime)

    async def pay_digitalkey_withhold_async(
        self,
        request: bot_models.PayDigitalkeyWithholdRequest,
    ) -> bot_models.PayDigitalkeyWithholdResponse:
        """
        Description: 网约车代扣支付
        Summary: 网约车代扣支付
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pay_digitalkey_withhold_ex_async(request, headers, runtime)

    def pay_digitalkey_withhold_ex(
        self,
        request: bot_models.PayDigitalkeyWithholdRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PayDigitalkeyWithholdResponse:
        """
        Description: 网约车代扣支付
        Summary: 网约车代扣支付
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PayDigitalkeyWithholdResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.withhold.pay', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pay_digitalkey_withhold_ex_async(
        self,
        request: bot_models.PayDigitalkeyWithholdRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PayDigitalkeyWithholdResponse:
        """
        Description: 网约车代扣支付
        Summary: 网约车代扣支付
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PayDigitalkeyWithholdResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.withhold.pay', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def refuse_digitalkey_withholdpay(
        self,
        request: bot_models.RefuseDigitalkeyWithholdpayRequest,
    ) -> bot_models.RefuseDigitalkeyWithholdpayResponse:
        """
        Description: 代扣支付交易退款
        Summary: 代扣支付交易退款
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.refuse_digitalkey_withholdpay_ex(request, headers, runtime)

    async def refuse_digitalkey_withholdpay_async(
        self,
        request: bot_models.RefuseDigitalkeyWithholdpayRequest,
    ) -> bot_models.RefuseDigitalkeyWithholdpayResponse:
        """
        Description: 代扣支付交易退款
        Summary: 代扣支付交易退款
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.refuse_digitalkey_withholdpay_ex_async(request, headers, runtime)

    def refuse_digitalkey_withholdpay_ex(
        self,
        request: bot_models.RefuseDigitalkeyWithholdpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RefuseDigitalkeyWithholdpayResponse:
        """
        Description: 代扣支付交易退款
        Summary: 代扣支付交易退款
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RefuseDigitalkeyWithholdpayResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.withholdpay.refuse', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def refuse_digitalkey_withholdpay_ex_async(
        self,
        request: bot_models.RefuseDigitalkeyWithholdpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RefuseDigitalkeyWithholdpayResponse:
        """
        Description: 代扣支付交易退款
        Summary: 代扣支付交易退款
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RefuseDigitalkeyWithholdpayResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.withholdpay.refuse', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_digitalkey_withholdsign(
        self,
        request: bot_models.QueryDigitalkeyWithholdsignRequest,
    ) -> bot_models.QueryDigitalkeyWithholdsignResponse:
        """
        Description: 代扣协议查询
        Summary: 代扣协议查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_digitalkey_withholdsign_ex(request, headers, runtime)

    async def query_digitalkey_withholdsign_async(
        self,
        request: bot_models.QueryDigitalkeyWithholdsignRequest,
    ) -> bot_models.QueryDigitalkeyWithholdsignResponse:
        """
        Description: 代扣协议查询
        Summary: 代扣协议查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_digitalkey_withholdsign_ex_async(request, headers, runtime)

    def query_digitalkey_withholdsign_ex(
        self,
        request: bot_models.QueryDigitalkeyWithholdsignRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDigitalkeyWithholdsignResponse:
        """
        Description: 代扣协议查询
        Summary: 代扣协议查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDigitalkeyWithholdsignResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.withholdsign.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_digitalkey_withholdsign_ex_async(
        self,
        request: bot_models.QueryDigitalkeyWithholdsignRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDigitalkeyWithholdsignResponse:
        """
        Description: 代扣协议查询
        Summary: 代扣协议查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDigitalkeyWithholdsignResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.withholdsign.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def cancel_digitalkey_withholdpay(
        self,
        request: bot_models.CancelDigitalkeyWithholdpayRequest,
    ) -> bot_models.CancelDigitalkeyWithholdpayResponse:
        """
        Description: 代扣支付撤销
        Summary: 代扣支付撤销
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.cancel_digitalkey_withholdpay_ex(request, headers, runtime)

    async def cancel_digitalkey_withholdpay_async(
        self,
        request: bot_models.CancelDigitalkeyWithholdpayRequest,
    ) -> bot_models.CancelDigitalkeyWithholdpayResponse:
        """
        Description: 代扣支付撤销
        Summary: 代扣支付撤销
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.cancel_digitalkey_withholdpay_ex_async(request, headers, runtime)

    def cancel_digitalkey_withholdpay_ex(
        self,
        request: bot_models.CancelDigitalkeyWithholdpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CancelDigitalkeyWithholdpayResponse:
        """
        Description: 代扣支付撤销
        Summary: 代扣支付撤销
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CancelDigitalkeyWithholdpayResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.withholdpay.cancel', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def cancel_digitalkey_withholdpay_ex_async(
        self,
        request: bot_models.CancelDigitalkeyWithholdpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CancelDigitalkeyWithholdpayResponse:
        """
        Description: 代扣支付撤销
        Summary: 代扣支付撤销
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CancelDigitalkeyWithholdpayResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.withholdpay.cancel', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def notify_digitalkey_withholdpre(
        self,
        request: bot_models.NotifyDigitalkeyWithholdpreRequest,
    ) -> bot_models.NotifyDigitalkeyWithholdpreResponse:
        """
        Description: 代扣扣款前预通知
        Summary: 代扣扣款前预通知
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.notify_digitalkey_withholdpre_ex(request, headers, runtime)

    async def notify_digitalkey_withholdpre_async(
        self,
        request: bot_models.NotifyDigitalkeyWithholdpreRequest,
    ) -> bot_models.NotifyDigitalkeyWithholdpreResponse:
        """
        Description: 代扣扣款前预通知
        Summary: 代扣扣款前预通知
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.notify_digitalkey_withholdpre_ex_async(request, headers, runtime)

    def notify_digitalkey_withholdpre_ex(
        self,
        request: bot_models.NotifyDigitalkeyWithholdpreRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.NotifyDigitalkeyWithholdpreResponse:
        """
        Description: 代扣扣款前预通知
        Summary: 代扣扣款前预通知
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.NotifyDigitalkeyWithholdpreResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.withholdpre.notify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def notify_digitalkey_withholdpre_ex_async(
        self,
        request: bot_models.NotifyDigitalkeyWithholdpreRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.NotifyDigitalkeyWithholdpreResponse:
        """
        Description: 代扣扣款前预通知
        Summary: 代扣扣款前预通知
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.NotifyDigitalkeyWithholdpreResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.withholdpre.notify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_category_industryscenelist(
        self,
        request: bot_models.QueryCategoryIndustryscenelistRequest,
    ) -> bot_models.QueryCategoryIndustryscenelistResponse:
        """
        Description: iotbasic-查询品类行业，场景列表
        Summary: iotbasic-查询品类行业，场景列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_category_industryscenelist_ex(request, headers, runtime)

    async def query_category_industryscenelist_async(
        self,
        request: bot_models.QueryCategoryIndustryscenelistRequest,
    ) -> bot_models.QueryCategoryIndustryscenelistResponse:
        """
        Description: iotbasic-查询品类行业，场景列表
        Summary: iotbasic-查询品类行业，场景列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_category_industryscenelist_ex_async(request, headers, runtime)

    def query_category_industryscenelist_ex(
        self,
        request: bot_models.QueryCategoryIndustryscenelistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryCategoryIndustryscenelistResponse:
        """
        Description: iotbasic-查询品类行业，场景列表
        Summary: iotbasic-查询品类行业，场景列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryCategoryIndustryscenelistResponse(),
            self.do_request('1.0', 'blockchain.bot.category.industryscenelist.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_category_industryscenelist_ex_async(
        self,
        request: bot_models.QueryCategoryIndustryscenelistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryCategoryIndustryscenelistResponse:
        """
        Description: iotbasic-查询品类行业，场景列表
        Summary: iotbasic-查询品类行业，场景列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryCategoryIndustryscenelistResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.category.industryscenelist.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_category_custom(
        self,
        request: bot_models.CreateCategoryCustomRequest,
    ) -> bot_models.CreateCategoryCustomResponse:
        """
        Description: iotbasic-创建自定义品类
        Summary: iotbasic-创建自定义品类
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_category_custom_ex(request, headers, runtime)

    async def create_category_custom_async(
        self,
        request: bot_models.CreateCategoryCustomRequest,
    ) -> bot_models.CreateCategoryCustomResponse:
        """
        Description: iotbasic-创建自定义品类
        Summary: iotbasic-创建自定义品类
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_category_custom_ex_async(request, headers, runtime)

    def create_category_custom_ex(
        self,
        request: bot_models.CreateCategoryCustomRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateCategoryCustomResponse:
        """
        Description: iotbasic-创建自定义品类
        Summary: iotbasic-创建自定义品类
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateCategoryCustomResponse(),
            self.do_request('1.0', 'blockchain.bot.category.custom.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_category_custom_ex_async(
        self,
        request: bot_models.CreateCategoryCustomRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateCategoryCustomResponse:
        """
        Description: iotbasic-创建自定义品类
        Summary: iotbasic-创建自定义品类
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateCategoryCustomResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.category.custom.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_device_model(
        self,
        request: bot_models.CreateDeviceModelRequest,
    ) -> bot_models.CreateDeviceModelResponse:
        """
        Description: iotbasic-设备模型创建
        Summary: iotbasic-设备模型创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_device_model_ex(request, headers, runtime)

    async def create_device_model_async(
        self,
        request: bot_models.CreateDeviceModelRequest,
    ) -> bot_models.CreateDeviceModelResponse:
        """
        Description: iotbasic-设备模型创建
        Summary: iotbasic-设备模型创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_device_model_ex_async(request, headers, runtime)

    def create_device_model_ex(
        self,
        request: bot_models.CreateDeviceModelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDeviceModelResponse:
        """
        Description: iotbasic-设备模型创建
        Summary: iotbasic-设备模型创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDeviceModelResponse(),
            self.do_request('1.0', 'blockchain.bot.device.model.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_device_model_ex_async(
        self,
        request: bot_models.CreateDeviceModelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDeviceModelResponse:
        """
        Description: iotbasic-设备模型创建
        Summary: iotbasic-设备模型创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDeviceModelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.model.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_iotbasic_product(
        self,
        request: bot_models.CreateIotbasicProductRequest,
    ) -> bot_models.CreateIotbasicProductResponse:
        """
        Description: iotbasic-创建iot产品
        Summary: iotbasic-创建iot产品
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_iotbasic_product_ex(request, headers, runtime)

    async def create_iotbasic_product_async(
        self,
        request: bot_models.CreateIotbasicProductRequest,
    ) -> bot_models.CreateIotbasicProductResponse:
        """
        Description: iotbasic-创建iot产品
        Summary: iotbasic-创建iot产品
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_iotbasic_product_ex_async(request, headers, runtime)

    def create_iotbasic_product_ex(
        self,
        request: bot_models.CreateIotbasicProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotbasicProductResponse:
        """
        Description: iotbasic-创建iot产品
        Summary: iotbasic-创建iot产品
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotbasicProductResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.product.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_iotbasic_product_ex_async(
        self,
        request: bot_models.CreateIotbasicProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotbasicProductResponse:
        """
        Description: iotbasic-创建iot产品
        Summary: iotbasic-创建iot产品
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotbasicProductResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.product.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_digitalkey_withholdpay(
        self,
        request: bot_models.QueryDigitalkeyWithholdpayRequest,
    ) -> bot_models.QueryDigitalkeyWithholdpayResponse:
        """
        Description: 代扣支付订单查询
        Summary: 代扣支付订单查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_digitalkey_withholdpay_ex(request, headers, runtime)

    async def query_digitalkey_withholdpay_async(
        self,
        request: bot_models.QueryDigitalkeyWithholdpayRequest,
    ) -> bot_models.QueryDigitalkeyWithholdpayResponse:
        """
        Description: 代扣支付订单查询
        Summary: 代扣支付订单查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_digitalkey_withholdpay_ex_async(request, headers, runtime)

    def query_digitalkey_withholdpay_ex(
        self,
        request: bot_models.QueryDigitalkeyWithholdpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDigitalkeyWithholdpayResponse:
        """
        Description: 代扣支付订单查询
        Summary: 代扣支付订单查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDigitalkeyWithholdpayResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.withholdpay.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_digitalkey_withholdpay_ex_async(
        self,
        request: bot_models.QueryDigitalkeyWithholdpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDigitalkeyWithholdpayResponse:
        """
        Description: 代扣支付订单查询
        Summary: 代扣支付订单查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDigitalkeyWithholdpayResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.withholdpay.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_digitalkey_tradepay(
        self,
        request: bot_models.QueryDigitalkeyTradepayRequest,
    ) -> bot_models.QueryDigitalkeyTradepayResponse:
        """
        Description: 代扣支付查询
        Summary: 代扣支付查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_digitalkey_tradepay_ex(request, headers, runtime)

    async def query_digitalkey_tradepay_async(
        self,
        request: bot_models.QueryDigitalkeyTradepayRequest,
    ) -> bot_models.QueryDigitalkeyTradepayResponse:
        """
        Description: 代扣支付查询
        Summary: 代扣支付查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_digitalkey_tradepay_ex_async(request, headers, runtime)

    def query_digitalkey_tradepay_ex(
        self,
        request: bot_models.QueryDigitalkeyTradepayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDigitalkeyTradepayResponse:
        """
        Description: 代扣支付查询
        Summary: 代扣支付查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDigitalkeyTradepayResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.tradepay.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_digitalkey_tradepay_ex_async(
        self,
        request: bot_models.QueryDigitalkeyTradepayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDigitalkeyTradepayResponse:
        """
        Description: 代扣支付查询
        Summary: 代扣支付查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDigitalkeyTradepayResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.tradepay.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_digitalkey_deviceinfo(
        self,
        request: bot_models.GetDigitalkeyDeviceinfoRequest,
    ) -> bot_models.GetDigitalkeyDeviceinfoResponse:
        """
        Description: iotbasic-查询数控设备信息
        Summary: iotbasic-查询数控设备信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_digitalkey_deviceinfo_ex(request, headers, runtime)

    async def get_digitalkey_deviceinfo_async(
        self,
        request: bot_models.GetDigitalkeyDeviceinfoRequest,
    ) -> bot_models.GetDigitalkeyDeviceinfoResponse:
        """
        Description: iotbasic-查询数控设备信息
        Summary: iotbasic-查询数控设备信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_digitalkey_deviceinfo_ex_async(request, headers, runtime)

    def get_digitalkey_deviceinfo_ex(
        self,
        request: bot_models.GetDigitalkeyDeviceinfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDigitalkeyDeviceinfoResponse:
        """
        Description: iotbasic-查询数控设备信息
        Summary: iotbasic-查询数控设备信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDigitalkeyDeviceinfoResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.deviceinfo.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_digitalkey_deviceinfo_ex_async(
        self,
        request: bot_models.GetDigitalkeyDeviceinfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDigitalkeyDeviceinfoResponse:
        """
        Description: iotbasic-查询数控设备信息
        Summary: iotbasic-查询数控设备信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDigitalkeyDeviceinfoResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.deviceinfo.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_iotlink_appmanager(
        self,
        request: bot_models.CreateIotlinkAppmanagerRequest,
    ) -> bot_models.CreateIotlinkAppmanagerResponse:
        """
        Description: iotbasic-新增应用
        Summary: iotbasic-新增应用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_iotlink_appmanager_ex(request, headers, runtime)

    async def create_iotlink_appmanager_async(
        self,
        request: bot_models.CreateIotlinkAppmanagerRequest,
    ) -> bot_models.CreateIotlinkAppmanagerResponse:
        """
        Description: iotbasic-新增应用
        Summary: iotbasic-新增应用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_iotlink_appmanager_ex_async(request, headers, runtime)

    def create_iotlink_appmanager_ex(
        self,
        request: bot_models.CreateIotlinkAppmanagerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotlinkAppmanagerResponse:
        """
        Description: iotbasic-新增应用
        Summary: iotbasic-新增应用
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = bot_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='blockchain.bot.iotlink.appmanager.create',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                create_iotlink_appmanager_response = bot_models.CreateIotlinkAppmanagerResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return create_iotlink_appmanager_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotlinkAppmanagerResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.appmanager.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_iotlink_appmanager_ex_async(
        self,
        request: bot_models.CreateIotlinkAppmanagerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotlinkAppmanagerResponse:
        """
        Description: iotbasic-新增应用
        Summary: iotbasic-新增应用
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = bot_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='blockchain.bot.iotlink.appmanager.create',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                create_iotlink_appmanager_response = bot_models.CreateIotlinkAppmanagerResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return create_iotlink_appmanager_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotlinkAppmanagerResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.appmanager.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotlink_otamodule(
        self,
        request: bot_models.ListIotlinkOtamoduleRequest,
    ) -> bot_models.ListIotlinkOtamoduleResponse:
        """
        Description: iotbasic-获取应用模块列表
        Summary: iotbasic-获取应用模块列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotlink_otamodule_ex(request, headers, runtime)

    async def list_iotlink_otamodule_async(
        self,
        request: bot_models.ListIotlinkOtamoduleRequest,
    ) -> bot_models.ListIotlinkOtamoduleResponse:
        """
        Description: iotbasic-获取应用模块列表
        Summary: iotbasic-获取应用模块列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotlink_otamodule_ex_async(request, headers, runtime)

    def list_iotlink_otamodule_ex(
        self,
        request: bot_models.ListIotlinkOtamoduleRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotlinkOtamoduleResponse:
        """
        Description: iotbasic-获取应用模块列表
        Summary: iotbasic-获取应用模块列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotlinkOtamoduleResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.otamodule.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotlink_otamodule_ex_async(
        self,
        request: bot_models.ListIotlinkOtamoduleRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotlinkOtamoduleResponse:
        """
        Description: iotbasic-获取应用模块列表
        Summary: iotbasic-获取应用模块列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotlinkOtamoduleResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.otamodule.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_iotlink_appmanager(
        self,
        request: bot_models.PagequeryIotlinkAppmanagerRequest,
    ) -> bot_models.PagequeryIotlinkAppmanagerResponse:
        """
        Description: iotbasic-分页查询应用列表
        Summary: iotbasic-分页查询应用列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_iotlink_appmanager_ex(request, headers, runtime)

    async def pagequery_iotlink_appmanager_async(
        self,
        request: bot_models.PagequeryIotlinkAppmanagerRequest,
    ) -> bot_models.PagequeryIotlinkAppmanagerResponse:
        """
        Description: iotbasic-分页查询应用列表
        Summary: iotbasic-分页查询应用列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_iotlink_appmanager_ex_async(request, headers, runtime)

    def pagequery_iotlink_appmanager_ex(
        self,
        request: bot_models.PagequeryIotlinkAppmanagerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryIotlinkAppmanagerResponse:
        """
        Description: iotbasic-分页查询应用列表
        Summary: iotbasic-分页查询应用列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryIotlinkAppmanagerResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.appmanager.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_iotlink_appmanager_ex_async(
        self,
        request: bot_models.PagequeryIotlinkAppmanagerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryIotlinkAppmanagerResponse:
        """
        Description: iotbasic-分页查询应用列表
        Summary: iotbasic-分页查询应用列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryIotlinkAppmanagerResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.appmanager.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_iotlink_appmanagerfileurl(
        self,
        request: bot_models.GetIotlinkAppmanagerfileurlRequest,
    ) -> bot_models.GetIotlinkAppmanagerfileurlResponse:
        """
        Description: iotbasic-获取应用下载地址
        Summary: iotbasic-获取应用下载地址
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_iotlink_appmanagerfileurl_ex(request, headers, runtime)

    async def get_iotlink_appmanagerfileurl_async(
        self,
        request: bot_models.GetIotlinkAppmanagerfileurlRequest,
    ) -> bot_models.GetIotlinkAppmanagerfileurlResponse:
        """
        Description: iotbasic-获取应用下载地址
        Summary: iotbasic-获取应用下载地址
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_iotlink_appmanagerfileurl_ex_async(request, headers, runtime)

    def get_iotlink_appmanagerfileurl_ex(
        self,
        request: bot_models.GetIotlinkAppmanagerfileurlRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetIotlinkAppmanagerfileurlResponse:
        """
        Description: iotbasic-获取应用下载地址
        Summary: iotbasic-获取应用下载地址
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetIotlinkAppmanagerfileurlResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.appmanagerfileurl.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_iotlink_appmanagerfileurl_ex_async(
        self,
        request: bot_models.GetIotlinkAppmanagerfileurlRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetIotlinkAppmanagerfileurlResponse:
        """
        Description: iotbasic-获取应用下载地址
        Summary: iotbasic-获取应用下载地址
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetIotlinkAppmanagerfileurlResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.appmanagerfileurl.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_iotlink_appreleaseorder(
        self,
        request: bot_models.PagequeryIotlinkAppreleaseorderRequest,
    ) -> bot_models.PagequeryIotlinkAppreleaseorderResponse:
        """
        Description: iotbasic-分页查询发布批次列表
        Summary: iotbasic-分页查询发布批次列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_iotlink_appreleaseorder_ex(request, headers, runtime)

    async def pagequery_iotlink_appreleaseorder_async(
        self,
        request: bot_models.PagequeryIotlinkAppreleaseorderRequest,
    ) -> bot_models.PagequeryIotlinkAppreleaseorderResponse:
        """
        Description: iotbasic-分页查询发布批次列表
        Summary: iotbasic-分页查询发布批次列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_iotlink_appreleaseorder_ex_async(request, headers, runtime)

    def pagequery_iotlink_appreleaseorder_ex(
        self,
        request: bot_models.PagequeryIotlinkAppreleaseorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryIotlinkAppreleaseorderResponse:
        """
        Description: iotbasic-分页查询发布批次列表
        Summary: iotbasic-分页查询发布批次列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryIotlinkAppreleaseorderResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.appreleaseorder.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_iotlink_appreleaseorder_ex_async(
        self,
        request: bot_models.PagequeryIotlinkAppreleaseorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryIotlinkAppreleaseorderResponse:
        """
        Description: iotbasic-分页查询发布批次列表
        Summary: iotbasic-分页查询发布批次列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryIotlinkAppreleaseorderResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.appreleaseorder.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_iotlink_appreleasedevice(
        self,
        request: bot_models.PagequeryIotlinkAppreleasedeviceRequest,
    ) -> bot_models.PagequeryIotlinkAppreleasedeviceResponse:
        """
        Description: iotbasic-分页查询设备升级列表
        Summary: iotbasic-分页查询设备升级列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_iotlink_appreleasedevice_ex(request, headers, runtime)

    async def pagequery_iotlink_appreleasedevice_async(
        self,
        request: bot_models.PagequeryIotlinkAppreleasedeviceRequest,
    ) -> bot_models.PagequeryIotlinkAppreleasedeviceResponse:
        """
        Description: iotbasic-分页查询设备升级列表
        Summary: iotbasic-分页查询设备升级列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_iotlink_appreleasedevice_ex_async(request, headers, runtime)

    def pagequery_iotlink_appreleasedevice_ex(
        self,
        request: bot_models.PagequeryIotlinkAppreleasedeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryIotlinkAppreleasedeviceResponse:
        """
        Description: iotbasic-分页查询设备升级列表
        Summary: iotbasic-分页查询设备升级列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryIotlinkAppreleasedeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.appreleasedevice.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_iotlink_appreleasedevice_ex_async(
        self,
        request: bot_models.PagequeryIotlinkAppreleasedeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryIotlinkAppreleasedeviceResponse:
        """
        Description: iotbasic-分页查询设备升级列表
        Summary: iotbasic-分页查询设备升级列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryIotlinkAppreleasedeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.appreleasedevice.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def publish_iotlink_appreleaseorder(
        self,
        request: bot_models.PublishIotlinkAppreleaseorderRequest,
    ) -> bot_models.PublishIotlinkAppreleaseorderResponse:
        """
        Description: iotbasic-发布工单
        Summary: iotbasic-发布工单
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.publish_iotlink_appreleaseorder_ex(request, headers, runtime)

    async def publish_iotlink_appreleaseorder_async(
        self,
        request: bot_models.PublishIotlinkAppreleaseorderRequest,
    ) -> bot_models.PublishIotlinkAppreleaseorderResponse:
        """
        Description: iotbasic-发布工单
        Summary: iotbasic-发布工单
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.publish_iotlink_appreleaseorder_ex_async(request, headers, runtime)

    def publish_iotlink_appreleaseorder_ex(
        self,
        request: bot_models.PublishIotlinkAppreleaseorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PublishIotlinkAppreleaseorderResponse:
        """
        Description: iotbasic-发布工单
        Summary: iotbasic-发布工单
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PublishIotlinkAppreleaseorderResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.appreleaseorder.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def publish_iotlink_appreleaseorder_ex_async(
        self,
        request: bot_models.PublishIotlinkAppreleaseorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PublishIotlinkAppreleaseorderResponse:
        """
        Description: iotbasic-发布工单
        Summary: iotbasic-发布工单
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PublishIotlinkAppreleaseorderResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.appreleaseorder.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def cancel_iotlink_appreleaseorder(
        self,
        request: bot_models.CancelIotlinkAppreleaseorderRequest,
    ) -> bot_models.CancelIotlinkAppreleaseorderResponse:
        """
        Description: iotbasic-取消工单发布
        Summary: iotbasic-取消工单发布
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.cancel_iotlink_appreleaseorder_ex(request, headers, runtime)

    async def cancel_iotlink_appreleaseorder_async(
        self,
        request: bot_models.CancelIotlinkAppreleaseorderRequest,
    ) -> bot_models.CancelIotlinkAppreleaseorderResponse:
        """
        Description: iotbasic-取消工单发布
        Summary: iotbasic-取消工单发布
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.cancel_iotlink_appreleaseorder_ex_async(request, headers, runtime)

    def cancel_iotlink_appreleaseorder_ex(
        self,
        request: bot_models.CancelIotlinkAppreleaseorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CancelIotlinkAppreleaseorderResponse:
        """
        Description: iotbasic-取消工单发布
        Summary: iotbasic-取消工单发布
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CancelIotlinkAppreleaseorderResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.appreleaseorder.cancel', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def cancel_iotlink_appreleaseorder_ex_async(
        self,
        request: bot_models.CancelIotlinkAppreleaseorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CancelIotlinkAppreleaseorderResponse:
        """
        Description: iotbasic-取消工单发布
        Summary: iotbasic-取消工单发布
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CancelIotlinkAppreleaseorderResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.appreleaseorder.cancel', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def cancel_iotlink_appreleasedevice(
        self,
        request: bot_models.CancelIotlinkAppreleasedeviceRequest,
    ) -> bot_models.CancelIotlinkAppreleasedeviceResponse:
        """
        Description: iotbasic-取消设备升级
        Summary: iotbasic-取消设备升级
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.cancel_iotlink_appreleasedevice_ex(request, headers, runtime)

    async def cancel_iotlink_appreleasedevice_async(
        self,
        request: bot_models.CancelIotlinkAppreleasedeviceRequest,
    ) -> bot_models.CancelIotlinkAppreleasedeviceResponse:
        """
        Description: iotbasic-取消设备升级
        Summary: iotbasic-取消设备升级
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.cancel_iotlink_appreleasedevice_ex_async(request, headers, runtime)

    def cancel_iotlink_appreleasedevice_ex(
        self,
        request: bot_models.CancelIotlinkAppreleasedeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CancelIotlinkAppreleasedeviceResponse:
        """
        Description: iotbasic-取消设备升级
        Summary: iotbasic-取消设备升级
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CancelIotlinkAppreleasedeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.appreleasedevice.cancel', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def cancel_iotlink_appreleasedevice_ex_async(
        self,
        request: bot_models.CancelIotlinkAppreleasedeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CancelIotlinkAppreleasedeviceResponse:
        """
        Description: iotbasic-取消设备升级
        Summary: iotbasic-取消设备升级
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CancelIotlinkAppreleasedeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.appreleasedevice.cancel', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def retry_iotlink_appreleasedevice(
        self,
        request: bot_models.RetryIotlinkAppreleasedeviceRequest,
    ) -> bot_models.RetryIotlinkAppreleasedeviceResponse:
        """
        Description: iotbasic-重试设备升级
        Summary: iotbasic-重试设备升级
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.retry_iotlink_appreleasedevice_ex(request, headers, runtime)

    async def retry_iotlink_appreleasedevice_async(
        self,
        request: bot_models.RetryIotlinkAppreleasedeviceRequest,
    ) -> bot_models.RetryIotlinkAppreleasedeviceResponse:
        """
        Description: iotbasic-重试设备升级
        Summary: iotbasic-重试设备升级
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.retry_iotlink_appreleasedevice_ex_async(request, headers, runtime)

    def retry_iotlink_appreleasedevice_ex(
        self,
        request: bot_models.RetryIotlinkAppreleasedeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RetryIotlinkAppreleasedeviceResponse:
        """
        Description: iotbasic-重试设备升级
        Summary: iotbasic-重试设备升级
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RetryIotlinkAppreleasedeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.appreleasedevice.retry', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def retry_iotlink_appreleasedevice_ex_async(
        self,
        request: bot_models.RetryIotlinkAppreleasedeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RetryIotlinkAppreleasedeviceResponse:
        """
        Description: iotbasic-重试设备升级
        Summary: iotbasic-重试设备升级
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RetryIotlinkAppreleasedeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.appreleasedevice.retry', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_iotlink_otamodule(
        self,
        request: bot_models.CreateIotlinkOtamoduleRequest,
    ) -> bot_models.CreateIotlinkOtamoduleResponse:
        """
        Description: iotbasic-创建应用类型
        Summary: iotbasic-创建应用类型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_iotlink_otamodule_ex(request, headers, runtime)

    async def create_iotlink_otamodule_async(
        self,
        request: bot_models.CreateIotlinkOtamoduleRequest,
    ) -> bot_models.CreateIotlinkOtamoduleResponse:
        """
        Description: iotbasic-创建应用类型
        Summary: iotbasic-创建应用类型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_iotlink_otamodule_ex_async(request, headers, runtime)

    def create_iotlink_otamodule_ex(
        self,
        request: bot_models.CreateIotlinkOtamoduleRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotlinkOtamoduleResponse:
        """
        Description: iotbasic-创建应用类型
        Summary: iotbasic-创建应用类型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotlinkOtamoduleResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.otamodule.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_iotlink_otamodule_ex_async(
        self,
        request: bot_models.CreateIotlinkOtamoduleRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotlinkOtamoduleResponse:
        """
        Description: iotbasic-创建应用类型
        Summary: iotbasic-创建应用类型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotlinkOtamoduleResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.otamodule.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_iotlink_otamodule(
        self,
        request: bot_models.UpdateIotlinkOtamoduleRequest,
    ) -> bot_models.UpdateIotlinkOtamoduleResponse:
        """
        Description: iotbasic-修改应用类型
        Summary: iotbasic-修改应用类型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_iotlink_otamodule_ex(request, headers, runtime)

    async def update_iotlink_otamodule_async(
        self,
        request: bot_models.UpdateIotlinkOtamoduleRequest,
    ) -> bot_models.UpdateIotlinkOtamoduleResponse:
        """
        Description: iotbasic-修改应用类型
        Summary: iotbasic-修改应用类型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_iotlink_otamodule_ex_async(request, headers, runtime)

    def update_iotlink_otamodule_ex(
        self,
        request: bot_models.UpdateIotlinkOtamoduleRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotlinkOtamoduleResponse:
        """
        Description: iotbasic-修改应用类型
        Summary: iotbasic-修改应用类型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotlinkOtamoduleResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.otamodule.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_iotlink_otamodule_ex_async(
        self,
        request: bot_models.UpdateIotlinkOtamoduleRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotlinkOtamoduleResponse:
        """
        Description: iotbasic-修改应用类型
        Summary: iotbasic-修改应用类型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotlinkOtamoduleResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.otamodule.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def delete_iotlink_otamodule(
        self,
        request: bot_models.DeleteIotlinkOtamoduleRequest,
    ) -> bot_models.DeleteIotlinkOtamoduleResponse:
        """
        Description: iotbasic-删除应用类型
        Summary: iotbasic-删除应用类型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.delete_iotlink_otamodule_ex(request, headers, runtime)

    async def delete_iotlink_otamodule_async(
        self,
        request: bot_models.DeleteIotlinkOtamoduleRequest,
    ) -> bot_models.DeleteIotlinkOtamoduleResponse:
        """
        Description: iotbasic-删除应用类型
        Summary: iotbasic-删除应用类型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.delete_iotlink_otamodule_ex_async(request, headers, runtime)

    def delete_iotlink_otamodule_ex(
        self,
        request: bot_models.DeleteIotlinkOtamoduleRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotlinkOtamoduleResponse:
        """
        Description: iotbasic-删除应用类型
        Summary: iotbasic-删除应用类型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotlinkOtamoduleResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.otamodule.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def delete_iotlink_otamodule_ex_async(
        self,
        request: bot_models.DeleteIotlinkOtamoduleRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotlinkOtamoduleResponse:
        """
        Description: iotbasic-删除应用类型
        Summary: iotbasic-删除应用类型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotlinkOtamoduleResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.otamodule.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_iotlink_thingmodeltsl(
        self,
        request: bot_models.ImportIotlinkThingmodeltslRequest,
    ) -> bot_models.ImportIotlinkThingmodeltslResponse:
        """
        Description: iotbasic-设备厂商导入物模型
        Summary: iotbasic-设备厂商导入物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_iotlink_thingmodeltsl_ex(request, headers, runtime)

    async def import_iotlink_thingmodeltsl_async(
        self,
        request: bot_models.ImportIotlinkThingmodeltslRequest,
    ) -> bot_models.ImportIotlinkThingmodeltslResponse:
        """
        Description: iotbasic-设备厂商导入物模型
        Summary: iotbasic-设备厂商导入物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_iotlink_thingmodeltsl_ex_async(request, headers, runtime)

    def import_iotlink_thingmodeltsl_ex(
        self,
        request: bot_models.ImportIotlinkThingmodeltslRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportIotlinkThingmodeltslResponse:
        """
        Description: iotbasic-设备厂商导入物模型
        Summary: iotbasic-设备厂商导入物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportIotlinkThingmodeltslResponse(),
            self.do_request('1.0', 'blockchain.bot.iotlink.thingmodeltsl.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_iotlink_thingmodeltsl_ex_async(
        self,
        request: bot_models.ImportIotlinkThingmodeltslRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportIotlinkThingmodeltslResponse:
        """
        Description: iotbasic-设备厂商导入物模型
        Summary: iotbasic-设备厂商导入物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportIotlinkThingmodeltslResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotlink.thingmodeltsl.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def reset_iotbasic_deviceseckey(
        self,
        request: bot_models.ResetIotbasicDeviceseckeyRequest,
    ) -> bot_models.ResetIotbasicDeviceseckeyResponse:
        """
        Description: iotbasic-重置设备认证秘钥
        Summary: iotbasic-重置设备认证秘钥
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.reset_iotbasic_deviceseckey_ex(request, headers, runtime)

    async def reset_iotbasic_deviceseckey_async(
        self,
        request: bot_models.ResetIotbasicDeviceseckeyRequest,
    ) -> bot_models.ResetIotbasicDeviceseckeyResponse:
        """
        Description: iotbasic-重置设备认证秘钥
        Summary: iotbasic-重置设备认证秘钥
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.reset_iotbasic_deviceseckey_ex_async(request, headers, runtime)

    def reset_iotbasic_deviceseckey_ex(
        self,
        request: bot_models.ResetIotbasicDeviceseckeyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ResetIotbasicDeviceseckeyResponse:
        """
        Description: iotbasic-重置设备认证秘钥
        Summary: iotbasic-重置设备认证秘钥
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ResetIotbasicDeviceseckeyResponse(),
            self.do_request('1.0', 'blockchain.bot.iotbasic.deviceseckey.reset', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def reset_iotbasic_deviceseckey_ex_async(
        self,
        request: bot_models.ResetIotbasicDeviceseckeyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ResetIotbasicDeviceseckeyResponse:
        """
        Description: iotbasic-重置设备认证秘钥
        Summary: iotbasic-重置设备认证秘钥
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ResetIotbasicDeviceseckeyResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotbasic.deviceseckey.reset', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_digitalkey_preauthpay(
        self,
        request: bot_models.CreateDigitalkeyPreauthpayRequest,
    ) -> bot_models.CreateDigitalkeyPreauthpayResponse:
        """
        Description: 预授权支付订单创建
        Summary: 预授权支付订单创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_digitalkey_preauthpay_ex(request, headers, runtime)

    async def create_digitalkey_preauthpay_async(
        self,
        request: bot_models.CreateDigitalkeyPreauthpayRequest,
    ) -> bot_models.CreateDigitalkeyPreauthpayResponse:
        """
        Description: 预授权支付订单创建
        Summary: 预授权支付订单创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_digitalkey_preauthpay_ex_async(request, headers, runtime)

    def create_digitalkey_preauthpay_ex(
        self,
        request: bot_models.CreateDigitalkeyPreauthpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDigitalkeyPreauthpayResponse:
        """
        Description: 预授权支付订单创建
        Summary: 预授权支付订单创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDigitalkeyPreauthpayResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.preauthpay.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_digitalkey_preauthpay_ex_async(
        self,
        request: bot_models.CreateDigitalkeyPreauthpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDigitalkeyPreauthpayResponse:
        """
        Description: 预授权支付订单创建
        Summary: 预授权支付订单创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDigitalkeyPreauthpayResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.preauthpay.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def cancel_digitalkey_preauthpay(
        self,
        request: bot_models.CancelDigitalkeyPreauthpayRequest,
    ) -> bot_models.CancelDigitalkeyPreauthpayResponse:
        """
        Description: 预授权资金撤销
        Summary: 预授权资金撤销
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.cancel_digitalkey_preauthpay_ex(request, headers, runtime)

    async def cancel_digitalkey_preauthpay_async(
        self,
        request: bot_models.CancelDigitalkeyPreauthpayRequest,
    ) -> bot_models.CancelDigitalkeyPreauthpayResponse:
        """
        Description: 预授权资金撤销
        Summary: 预授权资金撤销
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.cancel_digitalkey_preauthpay_ex_async(request, headers, runtime)

    def cancel_digitalkey_preauthpay_ex(
        self,
        request: bot_models.CancelDigitalkeyPreauthpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CancelDigitalkeyPreauthpayResponse:
        """
        Description: 预授权资金撤销
        Summary: 预授权资金撤销
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CancelDigitalkeyPreauthpayResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.preauthpay.cancel', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def cancel_digitalkey_preauthpay_ex_async(
        self,
        request: bot_models.CancelDigitalkeyPreauthpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CancelDigitalkeyPreauthpayResponse:
        """
        Description: 预授权资金撤销
        Summary: 预授权资金撤销
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CancelDigitalkeyPreauthpayResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.preauthpay.cancel', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def unfreeze_digitalkey_preauthpay(
        self,
        request: bot_models.UnfreezeDigitalkeyPreauthpayRequest,
    ) -> bot_models.UnfreezeDigitalkeyPreauthpayResponse:
        """
        Description: 预授权资金解冻
        Summary: 预授权资金解冻
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.unfreeze_digitalkey_preauthpay_ex(request, headers, runtime)

    async def unfreeze_digitalkey_preauthpay_async(
        self,
        request: bot_models.UnfreezeDigitalkeyPreauthpayRequest,
    ) -> bot_models.UnfreezeDigitalkeyPreauthpayResponse:
        """
        Description: 预授权资金解冻
        Summary: 预授权资金解冻
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.unfreeze_digitalkey_preauthpay_ex_async(request, headers, runtime)

    def unfreeze_digitalkey_preauthpay_ex(
        self,
        request: bot_models.UnfreezeDigitalkeyPreauthpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UnfreezeDigitalkeyPreauthpayResponse:
        """
        Description: 预授权资金解冻
        Summary: 预授权资金解冻
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UnfreezeDigitalkeyPreauthpayResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.preauthpay.unfreeze', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def unfreeze_digitalkey_preauthpay_ex_async(
        self,
        request: bot_models.UnfreezeDigitalkeyPreauthpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UnfreezeDigitalkeyPreauthpayResponse:
        """
        Description: 预授权资金解冻
        Summary: 预授权资金解冻
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UnfreezeDigitalkeyPreauthpayResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.preauthpay.unfreeze', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_digitalkey_preauthpay(
        self,
        request: bot_models.QueryDigitalkeyPreauthpayRequest,
    ) -> bot_models.QueryDigitalkeyPreauthpayResponse:
        """
        Description: 预授权支付订单查询
        Summary: 预授权支付订单查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_digitalkey_preauthpay_ex(request, headers, runtime)

    async def query_digitalkey_preauthpay_async(
        self,
        request: bot_models.QueryDigitalkeyPreauthpayRequest,
    ) -> bot_models.QueryDigitalkeyPreauthpayResponse:
        """
        Description: 预授权支付订单查询
        Summary: 预授权支付订单查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_digitalkey_preauthpay_ex_async(request, headers, runtime)

    def query_digitalkey_preauthpay_ex(
        self,
        request: bot_models.QueryDigitalkeyPreauthpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDigitalkeyPreauthpayResponse:
        """
        Description: 预授权支付订单查询
        Summary: 预授权支付订单查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDigitalkeyPreauthpayResponse(),
            self.do_request('1.0', 'blockchain.bot.digitalkey.preauthpay.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_digitalkey_preauthpay_ex_async(
        self,
        request: bot_models.QueryDigitalkeyPreauthpayRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDigitalkeyPreauthpayResponse:
        """
        Description: 预授权支付订单查询
        Summary: 预授权支付订单查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDigitalkeyPreauthpayResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.digitalkey.preauthpay.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_device_customerthingservice(
        self,
        request: bot_models.ExecDeviceCustomerthingserviceRequest,
    ) -> bot_models.ExecDeviceCustomerthingserviceResponse:
        """
        Description: iotbasic-客户指定设备调用服务
        Summary: iotbasic-客户指定设备调用服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_device_customerthingservice_ex(request, headers, runtime)

    async def exec_device_customerthingservice_async(
        self,
        request: bot_models.ExecDeviceCustomerthingserviceRequest,
    ) -> bot_models.ExecDeviceCustomerthingserviceResponse:
        """
        Description: iotbasic-客户指定设备调用服务
        Summary: iotbasic-客户指定设备调用服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_device_customerthingservice_ex_async(request, headers, runtime)

    def exec_device_customerthingservice_ex(
        self,
        request: bot_models.ExecDeviceCustomerthingserviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecDeviceCustomerthingserviceResponse:
        """
        Description: iotbasic-客户指定设备调用服务
        Summary: iotbasic-客户指定设备调用服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecDeviceCustomerthingserviceResponse(),
            self.do_request('1.0', 'blockchain.bot.device.customerthingservice.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_device_customerthingservice_ex_async(
        self,
        request: bot_models.ExecDeviceCustomerthingserviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecDeviceCustomerthingserviceResponse:
        """
        Description: iotbasic-客户指定设备调用服务
        Summary: iotbasic-客户指定设备调用服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecDeviceCustomerthingserviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.customerthingservice.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_device_usertopic(
        self,
        request: bot_models.ExecDeviceUsertopicRequest,
    ) -> bot_models.ExecDeviceUsertopicResponse:
        """
        Description: 在指定设备上对自定义topic 远程下发消息
        Summary: 自定义topic远程调用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_device_usertopic_ex(request, headers, runtime)

    async def exec_device_usertopic_async(
        self,
        request: bot_models.ExecDeviceUsertopicRequest,
    ) -> bot_models.ExecDeviceUsertopicResponse:
        """
        Description: 在指定设备上对自定义topic 远程下发消息
        Summary: 自定义topic远程调用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_device_usertopic_ex_async(request, headers, runtime)

    def exec_device_usertopic_ex(
        self,
        request: bot_models.ExecDeviceUsertopicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecDeviceUsertopicResponse:
        """
        Description: 在指定设备上对自定义topic 远程下发消息
        Summary: 自定义topic远程调用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecDeviceUsertopicResponse(),
            self.do_request('1.0', 'blockchain.bot.device.usertopic.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_device_usertopic_ex_async(
        self,
        request: bot_models.ExecDeviceUsertopicRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecDeviceUsertopicResponse:
        """
        Description: 在指定设备上对自定义topic 远程下发消息
        Summary: 自定义topic远程调用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecDeviceUsertopicResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.usertopic.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_device_message(
        self,
        request: bot_models.PushDeviceMessageRequest,
    ) -> bot_models.PushDeviceMessageResponse:
        """
        Description: 主动往设备下发消息，提供给数科上游业务系统使用
        Summary: 主动往设备下发消息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_device_message_ex(request, headers, runtime)

    async def push_device_message_async(
        self,
        request: bot_models.PushDeviceMessageRequest,
    ) -> bot_models.PushDeviceMessageResponse:
        """
        Description: 主动往设备下发消息，提供给数科上游业务系统使用
        Summary: 主动往设备下发消息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_device_message_ex_async(request, headers, runtime)

    def push_device_message_ex(
        self,
        request: bot_models.PushDeviceMessageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushDeviceMessageResponse:
        """
        Description: 主动往设备下发消息，提供给数科上游业务系统使用
        Summary: 主动往设备下发消息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushDeviceMessageResponse(),
            self.do_request('1.0', 'blockchain.bot.device.message.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_device_message_ex_async(
        self,
        request: bot_models.PushDeviceMessageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushDeviceMessageResponse:
        """
        Description: 主动往设备下发消息，提供给数科上游业务系统使用
        Summary: 主动往设备下发消息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushDeviceMessageResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.message.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def sync_fourwheeler_carevent(
        self,
        request: bot_models.SyncFourwheelerCareventRequest,
    ) -> bot_models.SyncFourwheelerCareventResponse:
        """
        Description: iotbasic-四轮车安全驾驶事件同步
        Summary: iotbasic-四轮车安全驾驶事件同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.sync_fourwheeler_carevent_ex(request, headers, runtime)

    async def sync_fourwheeler_carevent_async(
        self,
        request: bot_models.SyncFourwheelerCareventRequest,
    ) -> bot_models.SyncFourwheelerCareventResponse:
        """
        Description: iotbasic-四轮车安全驾驶事件同步
        Summary: iotbasic-四轮车安全驾驶事件同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.sync_fourwheeler_carevent_ex_async(request, headers, runtime)

    def sync_fourwheeler_carevent_ex(
        self,
        request: bot_models.SyncFourwheelerCareventRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncFourwheelerCareventResponse:
        """
        Description: iotbasic-四轮车安全驾驶事件同步
        Summary: iotbasic-四轮车安全驾驶事件同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncFourwheelerCareventResponse(),
            self.do_request('1.0', 'blockchain.bot.fourwheeler.carevent.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def sync_fourwheeler_carevent_ex_async(
        self,
        request: bot_models.SyncFourwheelerCareventRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncFourwheelerCareventResponse:
        """
        Description: iotbasic-四轮车安全驾驶事件同步
        Summary: iotbasic-四轮车安全驾驶事件同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncFourwheelerCareventResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.fourwheeler.carevent.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_realtimedata(
        self,
        request: bot_models.QueryElectrocarRealtimedataRequest,
    ) -> bot_models.QueryElectrocarRealtimedataResponse:
        """
        Description: 通过指定字段查询车辆最新的信息
        Summary: 二轮车车辆状态实时查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_realtimedata_ex(request, headers, runtime)

    async def query_electrocar_realtimedata_async(
        self,
        request: bot_models.QueryElectrocarRealtimedataRequest,
    ) -> bot_models.QueryElectrocarRealtimedataResponse:
        """
        Description: 通过指定字段查询车辆最新的信息
        Summary: 二轮车车辆状态实时查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_realtimedata_ex_async(request, headers, runtime)

    def query_electrocar_realtimedata_ex(
        self,
        request: bot_models.QueryElectrocarRealtimedataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarRealtimedataResponse:
        """
        Description: 通过指定字段查询车辆最新的信息
        Summary: 二轮车车辆状态实时查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarRealtimedataResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.realtimedata.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_realtimedata_ex_async(
        self,
        request: bot_models.QueryElectrocarRealtimedataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarRealtimedataResponse:
        """
        Description: 通过指定字段查询车辆最新的信息
        Summary: 二轮车车辆状态实时查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarRealtimedataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.realtimedata.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_travel(
        self,
        request: bot_models.QueryElectrocarTravelRequest,
    ) -> bot_models.QueryElectrocarTravelResponse:
        """
        Description: 查询一段时间范围的所有行程记录及明细
        Summary: 二轮车行程记录查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_travel_ex(request, headers, runtime)

    async def query_electrocar_travel_async(
        self,
        request: bot_models.QueryElectrocarTravelRequest,
    ) -> bot_models.QueryElectrocarTravelResponse:
        """
        Description: 查询一段时间范围的所有行程记录及明细
        Summary: 二轮车行程记录查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_travel_ex_async(request, headers, runtime)

    def query_electrocar_travel_ex(
        self,
        request: bot_models.QueryElectrocarTravelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarTravelResponse:
        """
        Description: 查询一段时间范围的所有行程记录及明细
        Summary: 二轮车行程记录查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarTravelResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.travel.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_travel_ex_async(
        self,
        request: bot_models.QueryElectrocarTravelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarTravelResponse:
        """
        Description: 查询一段时间范围的所有行程记录及明细
        Summary: 二轮车行程记录查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarTravelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.travel.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def register_carkeyscorp_customer(
        self,
        request: bot_models.RegisterCarkeyscorpCustomerRequest,
    ) -> bot_models.RegisterCarkeyscorpCustomerResponse:
        """
        Description: 厂商注册接口
        Summary: 车钥匙厂商注册
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.register_carkeyscorp_customer_ex(request, headers, runtime)

    async def register_carkeyscorp_customer_async(
        self,
        request: bot_models.RegisterCarkeyscorpCustomerRequest,
    ) -> bot_models.RegisterCarkeyscorpCustomerResponse:
        """
        Description: 厂商注册接口
        Summary: 车钥匙厂商注册
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.register_carkeyscorp_customer_ex_async(request, headers, runtime)

    def register_carkeyscorp_customer_ex(
        self,
        request: bot_models.RegisterCarkeyscorpCustomerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RegisterCarkeyscorpCustomerResponse:
        """
        Description: 厂商注册接口
        Summary: 车钥匙厂商注册
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RegisterCarkeyscorpCustomerResponse(),
            self.do_request('1.0', 'blockchain.bot.carkeyscorp.customer.register', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def register_carkeyscorp_customer_ex_async(
        self,
        request: bot_models.RegisterCarkeyscorpCustomerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RegisterCarkeyscorpCustomerResponse:
        """
        Description: 厂商注册接口
        Summary: 车钥匙厂商注册
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RegisterCarkeyscorpCustomerResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.carkeyscorp.customer.register', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_electrocar_applycarkeycertificate(
        self,
        request: bot_models.CreateElectrocarApplycarkeycertificateRequest,
    ) -> bot_models.CreateElectrocarApplycarkeycertificateResponse:
        """
        Description: 申请凭证
        Summary: 申请凭证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_electrocar_applycarkeycertificate_ex(request, headers, runtime)

    async def create_electrocar_applycarkeycertificate_async(
        self,
        request: bot_models.CreateElectrocarApplycarkeycertificateRequest,
    ) -> bot_models.CreateElectrocarApplycarkeycertificateResponse:
        """
        Description: 申请凭证
        Summary: 申请凭证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_electrocar_applycarkeycertificate_ex_async(request, headers, runtime)

    def create_electrocar_applycarkeycertificate_ex(
        self,
        request: bot_models.CreateElectrocarApplycarkeycertificateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateElectrocarApplycarkeycertificateResponse:
        """
        Description: 申请凭证
        Summary: 申请凭证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateElectrocarApplycarkeycertificateResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.applycarkeycertificate.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_electrocar_applycarkeycertificate_ex_async(
        self,
        request: bot_models.CreateElectrocarApplycarkeycertificateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateElectrocarApplycarkeycertificateResponse:
        """
        Description: 申请凭证
        Summary: 申请凭证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateElectrocarApplycarkeycertificateResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.applycarkeycertificate.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_device_audio(
        self,
        request: bot_models.PushDeviceAudioRequest,
    ) -> bot_models.PushDeviceAudioResponse:
        """
        Description: 二轮车设备下发音频
        Summary: 二轮车设备下发音频
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_device_audio_ex(request, headers, runtime)

    async def push_device_audio_async(
        self,
        request: bot_models.PushDeviceAudioRequest,
    ) -> bot_models.PushDeviceAudioResponse:
        """
        Description: 二轮车设备下发音频
        Summary: 二轮车设备下发音频
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_device_audio_ex_async(request, headers, runtime)

    def push_device_audio_ex(
        self,
        request: bot_models.PushDeviceAudioRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushDeviceAudioResponse:
        """
        Description: 二轮车设备下发音频
        Summary: 二轮车设备下发音频
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushDeviceAudioResponse(),
            self.do_request('1.0', 'blockchain.bot.device.audio.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_device_audio_ex_async(
        self,
        request: bot_models.PushDeviceAudioRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushDeviceAudioResponse:
        """
        Description: 二轮车设备下发音频
        Summary: 二轮车设备下发音频
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushDeviceAudioResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.audio.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_tripstatistics(
        self,
        request: bot_models.QueryElectrocarTripstatisticsRequest,
    ) -> bot_models.QueryElectrocarTripstatisticsResponse:
        """
        Description: iotx二轮车行程统计接口
        Summary: iotx二轮车行程统计接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_tripstatistics_ex(request, headers, runtime)

    async def query_electrocar_tripstatistics_async(
        self,
        request: bot_models.QueryElectrocarTripstatisticsRequest,
    ) -> bot_models.QueryElectrocarTripstatisticsResponse:
        """
        Description: iotx二轮车行程统计接口
        Summary: iotx二轮车行程统计接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_tripstatistics_ex_async(request, headers, runtime)

    def query_electrocar_tripstatistics_ex(
        self,
        request: bot_models.QueryElectrocarTripstatisticsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarTripstatisticsResponse:
        """
        Description: iotx二轮车行程统计接口
        Summary: iotx二轮车行程统计接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarTripstatisticsResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.tripstatistics.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_tripstatistics_ex_async(
        self,
        request: bot_models.QueryElectrocarTripstatisticsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarTripstatisticsResponse:
        """
        Description: iotx二轮车行程统计接口
        Summary: iotx二轮车行程统计接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarTripstatisticsResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.tripstatistics.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_triplist(
        self,
        request: bot_models.QueryElectrocarTriplistRequest,
    ) -> bot_models.QueryElectrocarTriplistResponse:
        """
        Description: iotx二轮车行程列表接口
        Summary: iotx二轮车行程列表接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_triplist_ex(request, headers, runtime)

    async def query_electrocar_triplist_async(
        self,
        request: bot_models.QueryElectrocarTriplistRequest,
    ) -> bot_models.QueryElectrocarTriplistResponse:
        """
        Description: iotx二轮车行程列表接口
        Summary: iotx二轮车行程列表接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_triplist_ex_async(request, headers, runtime)

    def query_electrocar_triplist_ex(
        self,
        request: bot_models.QueryElectrocarTriplistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarTriplistResponse:
        """
        Description: iotx二轮车行程列表接口
        Summary: iotx二轮车行程列表接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarTriplistResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.triplist.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_triplist_ex_async(
        self,
        request: bot_models.QueryElectrocarTriplistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarTriplistResponse:
        """
        Description: iotx二轮车行程列表接口
        Summary: iotx二轮车行程列表接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarTriplistResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.triplist.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_trippoints(
        self,
        request: bot_models.QueryElectrocarTrippointsRequest,
    ) -> bot_models.QueryElectrocarTrippointsResponse:
        """
        Description: iotx二轮车行程定位
        Summary: iotx二轮车行程定位
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_trippoints_ex(request, headers, runtime)

    async def query_electrocar_trippoints_async(
        self,
        request: bot_models.QueryElectrocarTrippointsRequest,
    ) -> bot_models.QueryElectrocarTrippointsResponse:
        """
        Description: iotx二轮车行程定位
        Summary: iotx二轮车行程定位
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_trippoints_ex_async(request, headers, runtime)

    def query_electrocar_trippoints_ex(
        self,
        request: bot_models.QueryElectrocarTrippointsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarTrippointsResponse:
        """
        Description: iotx二轮车行程定位
        Summary: iotx二轮车行程定位
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarTrippointsResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.trippoints.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_trippoints_ex_async(
        self,
        request: bot_models.QueryElectrocarTrippointsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarTrippointsResponse:
        """
        Description: iotx二轮车行程定位
        Summary: iotx二轮车行程定位
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarTrippointsResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.trippoints.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_triplast(
        self,
        request: bot_models.QueryElectrocarTriplastRequest,
    ) -> bot_models.QueryElectrocarTriplastResponse:
        """
        Description: iotx二轮车最近一段行程查询接口
        Summary: iotx二轮车最近一段行程查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_triplast_ex(request, headers, runtime)

    async def query_electrocar_triplast_async(
        self,
        request: bot_models.QueryElectrocarTriplastRequest,
    ) -> bot_models.QueryElectrocarTriplastResponse:
        """
        Description: iotx二轮车最近一段行程查询接口
        Summary: iotx二轮车最近一段行程查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_triplast_ex_async(request, headers, runtime)

    def query_electrocar_triplast_ex(
        self,
        request: bot_models.QueryElectrocarTriplastRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarTriplastResponse:
        """
        Description: iotx二轮车最近一段行程查询接口
        Summary: iotx二轮车最近一段行程查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarTriplastResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.triplast.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_triplast_ex_async(
        self,
        request: bot_models.QueryElectrocarTriplastRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarTriplastResponse:
        """
        Description: iotx二轮车最近一段行程查询接口
        Summary: iotx二轮车最近一段行程查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarTriplastResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.triplast.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def register_electrocar_device(
        self,
        request: bot_models.RegisterElectrocarDeviceRequest,
    ) -> bot_models.RegisterElectrocarDeviceResponse:
        """
        Description: iotx二轮车设备注册
        Summary: iotx二轮车设备注册
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.register_electrocar_device_ex(request, headers, runtime)

    async def register_electrocar_device_async(
        self,
        request: bot_models.RegisterElectrocarDeviceRequest,
    ) -> bot_models.RegisterElectrocarDeviceResponse:
        """
        Description: iotx二轮车设备注册
        Summary: iotx二轮车设备注册
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.register_electrocar_device_ex_async(request, headers, runtime)

    def register_electrocar_device_ex(
        self,
        request: bot_models.RegisterElectrocarDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RegisterElectrocarDeviceResponse:
        """
        Description: iotx二轮车设备注册
        Summary: iotx二轮车设备注册
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RegisterElectrocarDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.device.register', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def register_electrocar_device_ex_async(
        self,
        request: bot_models.RegisterElectrocarDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.RegisterElectrocarDeviceResponse:
        """
        Description: iotx二轮车设备注册
        Summary: iotx二轮车设备注册
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.RegisterElectrocarDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.device.register', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_devicehistoryproperties(
        self,
        request: bot_models.QueryElectrocarDevicehistorypropertiesRequest,
    ) -> bot_models.QueryElectrocarDevicehistorypropertiesResponse:
        """
        Description: iotx二轮车设备属性
        Summary: iotx二轮车设备属性
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_devicehistoryproperties_ex(request, headers, runtime)

    async def query_electrocar_devicehistoryproperties_async(
        self,
        request: bot_models.QueryElectrocarDevicehistorypropertiesRequest,
    ) -> bot_models.QueryElectrocarDevicehistorypropertiesResponse:
        """
        Description: iotx二轮车设备属性
        Summary: iotx二轮车设备属性
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_devicehistoryproperties_ex_async(request, headers, runtime)

    def query_electrocar_devicehistoryproperties_ex(
        self,
        request: bot_models.QueryElectrocarDevicehistorypropertiesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarDevicehistorypropertiesResponse:
        """
        Description: iotx二轮车设备属性
        Summary: iotx二轮车设备属性
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarDevicehistorypropertiesResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.devicehistoryproperties.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_devicehistoryproperties_ex_async(
        self,
        request: bot_models.QueryElectrocarDevicehistorypropertiesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarDevicehistorypropertiesResponse:
        """
        Description: iotx二轮车设备属性
        Summary: iotx二轮车设备属性
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarDevicehistorypropertiesResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.devicehistoryproperties.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_deviceinfos(
        self,
        request: bot_models.QueryElectrocarDeviceinfosRequest,
    ) -> bot_models.QueryElectrocarDeviceinfosResponse:
        """
        Description: iotx二轮车设备信息
        Summary: iotx二轮车设备信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_deviceinfos_ex(request, headers, runtime)

    async def query_electrocar_deviceinfos_async(
        self,
        request: bot_models.QueryElectrocarDeviceinfosRequest,
    ) -> bot_models.QueryElectrocarDeviceinfosResponse:
        """
        Description: iotx二轮车设备信息
        Summary: iotx二轮车设备信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_deviceinfos_ex_async(request, headers, runtime)

    def query_electrocar_deviceinfos_ex(
        self,
        request: bot_models.QueryElectrocarDeviceinfosRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarDeviceinfosResponse:
        """
        Description: iotx二轮车设备信息
        Summary: iotx二轮车设备信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarDeviceinfosResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.deviceinfos.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_deviceinfos_ex_async(
        self,
        request: bot_models.QueryElectrocarDeviceinfosRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarDeviceinfosResponse:
        """
        Description: iotx二轮车设备信息
        Summary: iotx二轮车设备信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarDeviceinfosResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.deviceinfos.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_electrocar_batchpub(
        self,
        request: bot_models.ExecElectrocarBatchpubRequest,
    ) -> bot_models.ExecElectrocarBatchpubResponse:
        """
        Description: 二轮车批量控车接口
        Summary: 二轮车批量控车接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_electrocar_batchpub_ex(request, headers, runtime)

    async def exec_electrocar_batchpub_async(
        self,
        request: bot_models.ExecElectrocarBatchpubRequest,
    ) -> bot_models.ExecElectrocarBatchpubResponse:
        """
        Description: 二轮车批量控车接口
        Summary: 二轮车批量控车接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_electrocar_batchpub_ex_async(request, headers, runtime)

    def exec_electrocar_batchpub_ex(
        self,
        request: bot_models.ExecElectrocarBatchpubRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecElectrocarBatchpubResponse:
        """
        Description: 二轮车批量控车接口
        Summary: 二轮车批量控车接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecElectrocarBatchpubResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.batchpub.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_electrocar_batchpub_ex_async(
        self,
        request: bot_models.ExecElectrocarBatchpubRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecElectrocarBatchpubResponse:
        """
        Description: 二轮车批量控车接口
        Summary: 二轮车批量控车接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecElectrocarBatchpubResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.batchpub.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_batchpubjobs(
        self,
        request: bot_models.QueryElectrocarBatchpubjobsRequest,
    ) -> bot_models.QueryElectrocarBatchpubjobsResponse:
        """
        Description: 批量定时控车-批次查询
        Summary: 批量定时控车-批次查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_batchpubjobs_ex(request, headers, runtime)

    async def query_electrocar_batchpubjobs_async(
        self,
        request: bot_models.QueryElectrocarBatchpubjobsRequest,
    ) -> bot_models.QueryElectrocarBatchpubjobsResponse:
        """
        Description: 批量定时控车-批次查询
        Summary: 批量定时控车-批次查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_batchpubjobs_ex_async(request, headers, runtime)

    def query_electrocar_batchpubjobs_ex(
        self,
        request: bot_models.QueryElectrocarBatchpubjobsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarBatchpubjobsResponse:
        """
        Description: 批量定时控车-批次查询
        Summary: 批量定时控车-批次查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarBatchpubjobsResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.batchpubjobs.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_batchpubjobs_ex_async(
        self,
        request: bot_models.QueryElectrocarBatchpubjobsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarBatchpubjobsResponse:
        """
        Description: 批量定时控车-批次查询
        Summary: 批量定时控车-批次查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarBatchpubjobsResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.batchpubjobs.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_batchpubtasks(
        self,
        request: bot_models.QueryElectrocarBatchpubtasksRequest,
    ) -> bot_models.QueryElectrocarBatchpubtasksResponse:
        """
        Description: 批量定时控车任务查询
        Summary: 批量定时控车任务查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_batchpubtasks_ex(request, headers, runtime)

    async def query_electrocar_batchpubtasks_async(
        self,
        request: bot_models.QueryElectrocarBatchpubtasksRequest,
    ) -> bot_models.QueryElectrocarBatchpubtasksResponse:
        """
        Description: 批量定时控车任务查询
        Summary: 批量定时控车任务查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_batchpubtasks_ex_async(request, headers, runtime)

    def query_electrocar_batchpubtasks_ex(
        self,
        request: bot_models.QueryElectrocarBatchpubtasksRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarBatchpubtasksResponse:
        """
        Description: 批量定时控车任务查询
        Summary: 批量定时控车任务查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarBatchpubtasksResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.batchpubtasks.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_batchpubtasks_ex_async(
        self,
        request: bot_models.QueryElectrocarBatchpubtasksRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarBatchpubtasksResponse:
        """
        Description: 批量定时控车任务查询
        Summary: 批量定时控车任务查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarBatchpubtasksResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.batchpubtasks.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_deviceinfospage(
        self,
        request: bot_models.QueryElectrocarDeviceinfospageRequest,
    ) -> bot_models.QueryElectrocarDeviceinfospageResponse:
        """
        Description: 设备信息分页
        Summary: 设备信息分页
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_deviceinfospage_ex(request, headers, runtime)

    async def query_electrocar_deviceinfospage_async(
        self,
        request: bot_models.QueryElectrocarDeviceinfospageRequest,
    ) -> bot_models.QueryElectrocarDeviceinfospageResponse:
        """
        Description: 设备信息分页
        Summary: 设备信息分页
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_deviceinfospage_ex_async(request, headers, runtime)

    def query_electrocar_deviceinfospage_ex(
        self,
        request: bot_models.QueryElectrocarDeviceinfospageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarDeviceinfospageResponse:
        """
        Description: 设备信息分页
        Summary: 设备信息分页
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarDeviceinfospageResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.deviceinfospage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_deviceinfospage_ex_async(
        self,
        request: bot_models.QueryElectrocarDeviceinfospageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarDeviceinfospageResponse:
        """
        Description: 设备信息分页
        Summary: 设备信息分页
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarDeviceinfospageResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.deviceinfospage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_otaupgradecheck(
        self,
        request: bot_models.QueryElectrocarOtaupgradecheckRequest,
    ) -> bot_models.QueryElectrocarOtaupgradecheckResponse:
        """
        Description: OTA上报版本并查询升级状态
        Summary: OTA上报版本并查询升级状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_otaupgradecheck_ex(request, headers, runtime)

    async def query_electrocar_otaupgradecheck_async(
        self,
        request: bot_models.QueryElectrocarOtaupgradecheckRequest,
    ) -> bot_models.QueryElectrocarOtaupgradecheckResponse:
        """
        Description: OTA上报版本并查询升级状态
        Summary: OTA上报版本并查询升级状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_otaupgradecheck_ex_async(request, headers, runtime)

    def query_electrocar_otaupgradecheck_ex(
        self,
        request: bot_models.QueryElectrocarOtaupgradecheckRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtaupgradecheckResponse:
        """
        Description: OTA上报版本并查询升级状态
        Summary: OTA上报版本并查询升级状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtaupgradecheckResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otaupgradecheck.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_otaupgradecheck_ex_async(
        self,
        request: bot_models.QueryElectrocarOtaupgradecheckRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtaupgradecheckResponse:
        """
        Description: OTA上报版本并查询升级状态
        Summary: OTA上报版本并查询升级状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtaupgradecheckResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otaupgradecheck.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_electrocar_otataskcancel(
        self,
        request: bot_models.ExecElectrocarOtataskcancelRequest,
    ) -> bot_models.ExecElectrocarOtataskcancelResponse:
        """
        Description: 取消OTA任务
        Summary: 取消OTA任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_electrocar_otataskcancel_ex(request, headers, runtime)

    async def exec_electrocar_otataskcancel_async(
        self,
        request: bot_models.ExecElectrocarOtataskcancelRequest,
    ) -> bot_models.ExecElectrocarOtataskcancelResponse:
        """
        Description: 取消OTA任务
        Summary: 取消OTA任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_electrocar_otataskcancel_ex_async(request, headers, runtime)

    def exec_electrocar_otataskcancel_ex(
        self,
        request: bot_models.ExecElectrocarOtataskcancelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecElectrocarOtataskcancelResponse:
        """
        Description: 取消OTA任务
        Summary: 取消OTA任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecElectrocarOtataskcancelResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otataskcancel.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_electrocar_otataskcancel_ex_async(
        self,
        request: bot_models.ExecElectrocarOtataskcancelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecElectrocarOtataskcancelResponse:
        """
        Description: 取消OTA任务
        Summary: 取消OTA任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecElectrocarOtataskcancelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otataskcancel.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_electrocar_otataskretry(
        self,
        request: bot_models.ExecElectrocarOtataskretryRequest,
    ) -> bot_models.ExecElectrocarOtataskretryResponse:
        """
        Description: 重试OTA任务
        Summary: 重试OTA任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_electrocar_otataskretry_ex(request, headers, runtime)

    async def exec_electrocar_otataskretry_async(
        self,
        request: bot_models.ExecElectrocarOtataskretryRequest,
    ) -> bot_models.ExecElectrocarOtataskretryResponse:
        """
        Description: 重试OTA任务
        Summary: 重试OTA任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_electrocar_otataskretry_ex_async(request, headers, runtime)

    def exec_electrocar_otataskretry_ex(
        self,
        request: bot_models.ExecElectrocarOtataskretryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecElectrocarOtataskretryResponse:
        """
        Description: 重试OTA任务
        Summary: 重试OTA任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecElectrocarOtataskretryResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otataskretry.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_electrocar_otataskretry_ex_async(
        self,
        request: bot_models.ExecElectrocarOtataskretryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecElectrocarOtataskretryResponse:
        """
        Description: 重试OTA任务
        Summary: 重试OTA任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecElectrocarOtataskretryResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otataskretry.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_electrocar_otataskconfirm(
        self,
        request: bot_models.ExecElectrocarOtataskconfirmRequest,
    ) -> bot_models.ExecElectrocarOtataskconfirmResponse:
        """
        Description: 确认OTA升级任务
        Summary: 确认OTA升级任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_electrocar_otataskconfirm_ex(request, headers, runtime)

    async def exec_electrocar_otataskconfirm_async(
        self,
        request: bot_models.ExecElectrocarOtataskconfirmRequest,
    ) -> bot_models.ExecElectrocarOtataskconfirmResponse:
        """
        Description: 确认OTA升级任务
        Summary: 确认OTA升级任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_electrocar_otataskconfirm_ex_async(request, headers, runtime)

    def exec_electrocar_otataskconfirm_ex(
        self,
        request: bot_models.ExecElectrocarOtataskconfirmRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecElectrocarOtataskconfirmResponse:
        """
        Description: 确认OTA升级任务
        Summary: 确认OTA升级任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecElectrocarOtataskconfirmResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otataskconfirm.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_electrocar_otataskconfirm_ex_async(
        self,
        request: bot_models.ExecElectrocarOtataskconfirmRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecElectrocarOtataskconfirmResponse:
        """
        Description: 确认OTA升级任务
        Summary: 确认OTA升级任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecElectrocarOtataskconfirmResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otataskconfirm.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_electrocar_otataskpermanentcancel(
        self,
        request: bot_models.ExecElectrocarOtataskpermanentcancelRequest,
    ) -> bot_models.ExecElectrocarOtataskpermanentcancelResponse:
        """
        Description: 永久取消OTA任务
        Summary: 永久取消OTA任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_electrocar_otataskpermanentcancel_ex(request, headers, runtime)

    async def exec_electrocar_otataskpermanentcancel_async(
        self,
        request: bot_models.ExecElectrocarOtataskpermanentcancelRequest,
    ) -> bot_models.ExecElectrocarOtataskpermanentcancelResponse:
        """
        Description: 永久取消OTA任务
        Summary: 永久取消OTA任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_electrocar_otataskpermanentcancel_ex_async(request, headers, runtime)

    def exec_electrocar_otataskpermanentcancel_ex(
        self,
        request: bot_models.ExecElectrocarOtataskpermanentcancelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecElectrocarOtataskpermanentcancelResponse:
        """
        Description: 永久取消OTA任务
        Summary: 永久取消OTA任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecElectrocarOtataskpermanentcancelResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otataskpermanentcancel.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_electrocar_otataskpermanentcancel_ex_async(
        self,
        request: bot_models.ExecElectrocarOtataskpermanentcancelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecElectrocarOtataskpermanentcancelResponse:
        """
        Description: 永久取消OTA任务
        Summary: 永久取消OTA任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecElectrocarOtataskpermanentcancelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otataskpermanentcancel.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def publish_electrocar_moduleversion(
        self,
        request: bot_models.PublishElectrocarModuleversionRequest,
    ) -> bot_models.PublishElectrocarModuleversionResponse:
        """
        Description: OTA模块版本上报
        Summary: OTA模块版本上报
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.publish_electrocar_moduleversion_ex(request, headers, runtime)

    async def publish_electrocar_moduleversion_async(
        self,
        request: bot_models.PublishElectrocarModuleversionRequest,
    ) -> bot_models.PublishElectrocarModuleversionResponse:
        """
        Description: OTA模块版本上报
        Summary: OTA模块版本上报
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.publish_electrocar_moduleversion_ex_async(request, headers, runtime)

    def publish_electrocar_moduleversion_ex(
        self,
        request: bot_models.PublishElectrocarModuleversionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PublishElectrocarModuleversionResponse:
        """
        Description: OTA模块版本上报
        Summary: OTA模块版本上报
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PublishElectrocarModuleversionResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.moduleversion.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def publish_electrocar_moduleversion_ex_async(
        self,
        request: bot_models.PublishElectrocarModuleversionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PublishElectrocarModuleversionResponse:
        """
        Description: OTA模块版本上报
        Summary: OTA模块版本上报
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PublishElectrocarModuleversionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.moduleversion.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_taskstatus(
        self,
        request: bot_models.QueryElectrocarTaskstatusRequest,
    ) -> bot_models.QueryElectrocarTaskstatusResponse:
        """
        Description: 查询OTA任务状态
        Summary: 查询OTA任务状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_taskstatus_ex(request, headers, runtime)

    async def query_electrocar_taskstatus_async(
        self,
        request: bot_models.QueryElectrocarTaskstatusRequest,
    ) -> bot_models.QueryElectrocarTaskstatusResponse:
        """
        Description: 查询OTA任务状态
        Summary: 查询OTA任务状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_taskstatus_ex_async(request, headers, runtime)

    def query_electrocar_taskstatus_ex(
        self,
        request: bot_models.QueryElectrocarTaskstatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarTaskstatusResponse:
        """
        Description: 查询OTA任务状态
        Summary: 查询OTA任务状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarTaskstatusResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.taskstatus.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_taskstatus_ex_async(
        self,
        request: bot_models.QueryElectrocarTaskstatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarTaskstatusResponse:
        """
        Description: 查询OTA任务状态
        Summary: 查询OTA任务状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarTaskstatusResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.taskstatus.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_productcustomerpage(
        self,
        request: bot_models.QueryElectrocarProductcustomerpageRequest,
    ) -> bot_models.QueryElectrocarProductcustomerpageResponse:
        """
        Description: 查询客户的产品分页列表
        Summary: 查询客户的产品分页列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_productcustomerpage_ex(request, headers, runtime)

    async def query_electrocar_productcustomerpage_async(
        self,
        request: bot_models.QueryElectrocarProductcustomerpageRequest,
    ) -> bot_models.QueryElectrocarProductcustomerpageResponse:
        """
        Description: 查询客户的产品分页列表
        Summary: 查询客户的产品分页列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_productcustomerpage_ex_async(request, headers, runtime)

    def query_electrocar_productcustomerpage_ex(
        self,
        request: bot_models.QueryElectrocarProductcustomerpageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarProductcustomerpageResponse:
        """
        Description: 查询客户的产品分页列表
        Summary: 查询客户的产品分页列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarProductcustomerpageResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.productcustomerpage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_productcustomerpage_ex_async(
        self,
        request: bot_models.QueryElectrocarProductcustomerpageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarProductcustomerpageResponse:
        """
        Description: 查询客户的产品分页列表
        Summary: 查询客户的产品分页列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarProductcustomerpageResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.productcustomerpage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_electrocar_otajob(
        self,
        request: bot_models.PushElectrocarOtajobRequest,
    ) -> bot_models.PushElectrocarOtajobResponse:
        """
        Description: 创建OTA升级任务
        Summary: 创建OTA升级任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_electrocar_otajob_ex(request, headers, runtime)

    async def push_electrocar_otajob_async(
        self,
        request: bot_models.PushElectrocarOtajobRequest,
    ) -> bot_models.PushElectrocarOtajobResponse:
        """
        Description: 创建OTA升级任务
        Summary: 创建OTA升级任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_electrocar_otajob_ex_async(request, headers, runtime)

    def push_electrocar_otajob_ex(
        self,
        request: bot_models.PushElectrocarOtajobRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushElectrocarOtajobResponse:
        """
        Description: 创建OTA升级任务
        Summary: 创建OTA升级任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushElectrocarOtajobResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otajob.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_electrocar_otajob_ex_async(
        self,
        request: bot_models.PushElectrocarOtajobRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushElectrocarOtajobResponse:
        """
        Description: 创建OTA升级任务
        Summary: 创建OTA升级任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushElectrocarOtajobResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otajob.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_otamodulepage(
        self,
        request: bot_models.QueryElectrocarOtamodulepageRequest,
    ) -> bot_models.QueryElectrocarOtamodulepageResponse:
        """
        Description: 查询OTA模块分页列表
        Summary: 查询OTA模块分页列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_otamodulepage_ex(request, headers, runtime)

    async def query_electrocar_otamodulepage_async(
        self,
        request: bot_models.QueryElectrocarOtamodulepageRequest,
    ) -> bot_models.QueryElectrocarOtamodulepageResponse:
        """
        Description: 查询OTA模块分页列表
        Summary: 查询OTA模块分页列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_otamodulepage_ex_async(request, headers, runtime)

    def query_electrocar_otamodulepage_ex(
        self,
        request: bot_models.QueryElectrocarOtamodulepageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtamodulepageResponse:
        """
        Description: 查询OTA模块分页列表
        Summary: 查询OTA模块分页列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtamodulepageResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otamodulepage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_otamodulepage_ex_async(
        self,
        request: bot_models.QueryElectrocarOtamodulepageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtamodulepageResponse:
        """
        Description: 查询OTA模块分页列表
        Summary: 查询OTA模块分页列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtamodulepageResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otamodulepage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_otafirmwarepage(
        self,
        request: bot_models.QueryElectrocarOtafirmwarepageRequest,
    ) -> bot_models.QueryElectrocarOtafirmwarepageResponse:
        """
        Description: 查询固件升级包分页列表
        Summary: 查询固件升级包分页列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_otafirmwarepage_ex(request, headers, runtime)

    async def query_electrocar_otafirmwarepage_async(
        self,
        request: bot_models.QueryElectrocarOtafirmwarepageRequest,
    ) -> bot_models.QueryElectrocarOtafirmwarepageResponse:
        """
        Description: 查询固件升级包分页列表
        Summary: 查询固件升级包分页列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_otafirmwarepage_ex_async(request, headers, runtime)

    def query_electrocar_otafirmwarepage_ex(
        self,
        request: bot_models.QueryElectrocarOtafirmwarepageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtafirmwarepageResponse:
        """
        Description: 查询固件升级包分页列表
        Summary: 查询固件升级包分页列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtafirmwarepageResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otafirmwarepage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_otafirmwarepage_ex_async(
        self,
        request: bot_models.QueryElectrocarOtafirmwarepageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtafirmwarepageResponse:
        """
        Description: 查询固件升级包分页列表
        Summary: 查询固件升级包分页列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtafirmwarepageResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otafirmwarepage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_otafirmwaredetail(
        self,
        request: bot_models.QueryElectrocarOtafirmwaredetailRequest,
    ) -> bot_models.QueryElectrocarOtafirmwaredetailResponse:
        """
        Description: 查询固件包详情
        Summary: 查询固件包详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_otafirmwaredetail_ex(request, headers, runtime)

    async def query_electrocar_otafirmwaredetail_async(
        self,
        request: bot_models.QueryElectrocarOtafirmwaredetailRequest,
    ) -> bot_models.QueryElectrocarOtafirmwaredetailResponse:
        """
        Description: 查询固件包详情
        Summary: 查询固件包详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_otafirmwaredetail_ex_async(request, headers, runtime)

    def query_electrocar_otafirmwaredetail_ex(
        self,
        request: bot_models.QueryElectrocarOtafirmwaredetailRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtafirmwaredetailResponse:
        """
        Description: 查询固件包详情
        Summary: 查询固件包详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtafirmwaredetailResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otafirmwaredetail.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_otafirmwaredetail_ex_async(
        self,
        request: bot_models.QueryElectrocarOtafirmwaredetailRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtafirmwaredetailResponse:
        """
        Description: 查询固件包详情
        Summary: 查询固件包详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtafirmwaredetailResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otafirmwaredetail.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_otajobpage(
        self,
        request: bot_models.QueryElectrocarOtajobpageRequest,
    ) -> bot_models.QueryElectrocarOtajobpageResponse:
        """
        Description: 查询OTA固件升级批次分页列表
        Summary: 查询OTA固件升级批次分页列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_otajobpage_ex(request, headers, runtime)

    async def query_electrocar_otajobpage_async(
        self,
        request: bot_models.QueryElectrocarOtajobpageRequest,
    ) -> bot_models.QueryElectrocarOtajobpageResponse:
        """
        Description: 查询OTA固件升级批次分页列表
        Summary: 查询OTA固件升级批次分页列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_otajobpage_ex_async(request, headers, runtime)

    def query_electrocar_otajobpage_ex(
        self,
        request: bot_models.QueryElectrocarOtajobpageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtajobpageResponse:
        """
        Description: 查询OTA固件升级批次分页列表
        Summary: 查询OTA固件升级批次分页列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtajobpageResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otajobpage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_otajobpage_ex_async(
        self,
        request: bot_models.QueryElectrocarOtajobpageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtajobpageResponse:
        """
        Description: 查询OTA固件升级批次分页列表
        Summary: 查询OTA固件升级批次分页列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtajobpageResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otajobpage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_otajobdetail(
        self,
        request: bot_models.QueryElectrocarOtajobdetailRequest,
    ) -> bot_models.QueryElectrocarOtajobdetailResponse:
        """
        Description: OTA升级批次详情查询
        Summary: OTA升级批次详情查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_otajobdetail_ex(request, headers, runtime)

    async def query_electrocar_otajobdetail_async(
        self,
        request: bot_models.QueryElectrocarOtajobdetailRequest,
    ) -> bot_models.QueryElectrocarOtajobdetailResponse:
        """
        Description: OTA升级批次详情查询
        Summary: OTA升级批次详情查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_otajobdetail_ex_async(request, headers, runtime)

    def query_electrocar_otajobdetail_ex(
        self,
        request: bot_models.QueryElectrocarOtajobdetailRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtajobdetailResponse:
        """
        Description: OTA升级批次详情查询
        Summary: OTA升级批次详情查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtajobdetailResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otajobdetail.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_otajobdetail_ex_async(
        self,
        request: bot_models.QueryElectrocarOtajobdetailRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtajobdetailResponse:
        """
        Description: OTA升级批次详情查询
        Summary: OTA升级批次详情查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtajobdetailResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otajobdetail.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_otataskpage(
        self,
        request: bot_models.QueryElectrocarOtataskpageRequest,
    ) -> bot_models.QueryElectrocarOtataskpageResponse:
        """
        Description: 查询OTA升级任务分页列表
        Summary: 查询OTA升级任务分页列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_otataskpage_ex(request, headers, runtime)

    async def query_electrocar_otataskpage_async(
        self,
        request: bot_models.QueryElectrocarOtataskpageRequest,
    ) -> bot_models.QueryElectrocarOtataskpageResponse:
        """
        Description: 查询OTA升级任务分页列表
        Summary: 查询OTA升级任务分页列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_otataskpage_ex_async(request, headers, runtime)

    def query_electrocar_otataskpage_ex(
        self,
        request: bot_models.QueryElectrocarOtataskpageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtataskpageResponse:
        """
        Description: 查询OTA升级任务分页列表
        Summary: 查询OTA升级任务分页列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtataskpageResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otataskpage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_otataskpage_ex_async(
        self,
        request: bot_models.QueryElectrocarOtataskpageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtataskpageResponse:
        """
        Description: 查询OTA升级任务分页列表
        Summary: 查询OTA升级任务分页列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtataskpageResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otataskpage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_devicepage(
        self,
        request: bot_models.QueryElectrocarDevicepageRequest,
    ) -> bot_models.QueryElectrocarDevicepageResponse:
        """
        Description: 统一物联设备分页列表查询
        Summary: 统一物联设备分页列表查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_devicepage_ex(request, headers, runtime)

    async def query_electrocar_devicepage_async(
        self,
        request: bot_models.QueryElectrocarDevicepageRequest,
    ) -> bot_models.QueryElectrocarDevicepageResponse:
        """
        Description: 统一物联设备分页列表查询
        Summary: 统一物联设备分页列表查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_devicepage_ex_async(request, headers, runtime)

    def query_electrocar_devicepage_ex(
        self,
        request: bot_models.QueryElectrocarDevicepageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarDevicepageResponse:
        """
        Description: 统一物联设备分页列表查询
        Summary: 统一物联设备分页列表查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarDevicepageResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.devicepage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_devicepage_ex_async(
        self,
        request: bot_models.QueryElectrocarDevicepageRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarDevicepageResponse:
        """
        Description: 统一物联设备分页列表查询
        Summary: 统一物联设备分页列表查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarDevicepageResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.devicepage.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_electrocar_otajobbymodule(
        self,
        request: bot_models.PushElectrocarOtajobbymoduleRequest,
    ) -> bot_models.PushElectrocarOtajobbymoduleResponse:
        """
        Description: 根据设备模块创建定向OTA批次
        Summary: 根据设备模块创建定向OTA批次
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_electrocar_otajobbymodule_ex(request, headers, runtime)

    async def push_electrocar_otajobbymodule_async(
        self,
        request: bot_models.PushElectrocarOtajobbymoduleRequest,
    ) -> bot_models.PushElectrocarOtajobbymoduleResponse:
        """
        Description: 根据设备模块创建定向OTA批次
        Summary: 根据设备模块创建定向OTA批次
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_electrocar_otajobbymodule_ex_async(request, headers, runtime)

    def push_electrocar_otajobbymodule_ex(
        self,
        request: bot_models.PushElectrocarOtajobbymoduleRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushElectrocarOtajobbymoduleResponse:
        """
        Description: 根据设备模块创建定向OTA批次
        Summary: 根据设备模块创建定向OTA批次
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushElectrocarOtajobbymoduleResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otajobbymodule.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_electrocar_otajobbymodule_ex_async(
        self,
        request: bot_models.PushElectrocarOtajobbymoduleRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushElectrocarOtajobbymoduleResponse:
        """
        Description: 根据设备模块创建定向OTA批次
        Summary: 根据设备模块创建定向OTA批次
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushElectrocarOtajobbymoduleResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otajobbymodule.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_moduleversiontree(
        self,
        request: bot_models.QueryElectrocarModuleversiontreeRequest,
    ) -> bot_models.QueryElectrocarModuleversiontreeResponse:
        """
        Description: 查询产品下所有模块及版本号
        Summary: 查询产品下所有模块及版本号
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_moduleversiontree_ex(request, headers, runtime)

    async def query_electrocar_moduleversiontree_async(
        self,
        request: bot_models.QueryElectrocarModuleversiontreeRequest,
    ) -> bot_models.QueryElectrocarModuleversiontreeResponse:
        """
        Description: 查询产品下所有模块及版本号
        Summary: 查询产品下所有模块及版本号
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_moduleversiontree_ex_async(request, headers, runtime)

    def query_electrocar_moduleversiontree_ex(
        self,
        request: bot_models.QueryElectrocarModuleversiontreeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarModuleversiontreeResponse:
        """
        Description: 查询产品下所有模块及版本号
        Summary: 查询产品下所有模块及版本号
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarModuleversiontreeResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.moduleversiontree.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_moduleversiontree_ex_async(
        self,
        request: bot_models.QueryElectrocarModuleversiontreeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarModuleversiontreeResponse:
        """
        Description: 查询产品下所有模块及版本号
        Summary: 查询产品下所有模块及版本号
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarModuleversiontreeResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.moduleversiontree.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_otacontinuouspushconfig(
        self,
        request: bot_models.QueryElectrocarOtacontinuouspushconfigRequest,
    ) -> bot_models.QueryElectrocarOtacontinuouspushconfigResponse:
        """
        Description: 查询指定租户的连续推送总设置及全部产品策略
        Summary: 查询指定租户的连续推送总设置及全部产品策略
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_otacontinuouspushconfig_ex(request, headers, runtime)

    async def query_electrocar_otacontinuouspushconfig_async(
        self,
        request: bot_models.QueryElectrocarOtacontinuouspushconfigRequest,
    ) -> bot_models.QueryElectrocarOtacontinuouspushconfigResponse:
        """
        Description: 查询指定租户的连续推送总设置及全部产品策略
        Summary: 查询指定租户的连续推送总设置及全部产品策略
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_otacontinuouspushconfig_ex_async(request, headers, runtime)

    def query_electrocar_otacontinuouspushconfig_ex(
        self,
        request: bot_models.QueryElectrocarOtacontinuouspushconfigRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtacontinuouspushconfigResponse:
        """
        Description: 查询指定租户的连续推送总设置及全部产品策略
        Summary: 查询指定租户的连续推送总设置及全部产品策略
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtacontinuouspushconfigResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otacontinuouspushconfig.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_otacontinuouspushconfig_ex_async(
        self,
        request: bot_models.QueryElectrocarOtacontinuouspushconfigRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtacontinuouspushconfigResponse:
        """
        Description: 查询指定租户的连续推送总设置及全部产品策略
        Summary: 查询指定租户的连续推送总设置及全部产品策略
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtacontinuouspushconfigResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otacontinuouspushconfig.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_electrocar_otacontinuouspushrulesenabled(
        self,
        request: bot_models.ExecElectrocarOtacontinuouspushrulesenabledRequest,
    ) -> bot_models.ExecElectrocarOtacontinuouspushrulesenabledResponse:
        """
        Description: 独立启用或停用一条 READY 规则。
        Summary: 独立启用或停用一条 READY 规则。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_electrocar_otacontinuouspushrulesenabled_ex(request, headers, runtime)

    async def exec_electrocar_otacontinuouspushrulesenabled_async(
        self,
        request: bot_models.ExecElectrocarOtacontinuouspushrulesenabledRequest,
    ) -> bot_models.ExecElectrocarOtacontinuouspushrulesenabledResponse:
        """
        Description: 独立启用或停用一条 READY 规则。
        Summary: 独立启用或停用一条 READY 规则。
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_electrocar_otacontinuouspushrulesenabled_ex_async(request, headers, runtime)

    def exec_electrocar_otacontinuouspushrulesenabled_ex(
        self,
        request: bot_models.ExecElectrocarOtacontinuouspushrulesenabledRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecElectrocarOtacontinuouspushrulesenabledResponse:
        """
        Description: 独立启用或停用一条 READY 规则。
        Summary: 独立启用或停用一条 READY 规则。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecElectrocarOtacontinuouspushrulesenabledResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otacontinuouspushrulesenabled.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_electrocar_otacontinuouspushrulesenabled_ex_async(
        self,
        request: bot_models.ExecElectrocarOtacontinuouspushrulesenabledRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecElectrocarOtacontinuouspushrulesenabledResponse:
        """
        Description: 独立启用或停用一条 READY 规则。
        Summary: 独立启用或停用一条 READY 规则。
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecElectrocarOtacontinuouspushrulesenabledResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otacontinuouspushrulesenabled.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_deviceotamoduleversion(
        self,
        request: bot_models.QueryElectrocarDeviceotamoduleversionRequest,
    ) -> bot_models.QueryElectrocarDeviceotamoduleversionResponse:
        """
        Description: 查询设备最新模块版本号
        Summary: 查询设备最新模块版本号
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_deviceotamoduleversion_ex(request, headers, runtime)

    async def query_electrocar_deviceotamoduleversion_async(
        self,
        request: bot_models.QueryElectrocarDeviceotamoduleversionRequest,
    ) -> bot_models.QueryElectrocarDeviceotamoduleversionResponse:
        """
        Description: 查询设备最新模块版本号
        Summary: 查询设备最新模块版本号
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_deviceotamoduleversion_ex_async(request, headers, runtime)

    def query_electrocar_deviceotamoduleversion_ex(
        self,
        request: bot_models.QueryElectrocarDeviceotamoduleversionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarDeviceotamoduleversionResponse:
        """
        Description: 查询设备最新模块版本号
        Summary: 查询设备最新模块版本号
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarDeviceotamoduleversionResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.deviceotamoduleversion.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_deviceotamoduleversion_ex_async(
        self,
        request: bot_models.QueryElectrocarDeviceotamoduleversionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarDeviceotamoduleversionResponse:
        """
        Description: 查询设备最新模块版本号
        Summary: 查询设备最新模块版本号
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarDeviceotamoduleversionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.deviceotamoduleversion.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def delete_electrocar_otacontinuouspushrules(
        self,
        request: bot_models.DeleteElectrocarOtacontinuouspushrulesRequest,
    ) -> bot_models.DeleteElectrocarOtacontinuouspushrulesResponse:
        """
        Description: 删除单条连续推送规则
        Summary: 删除单条连续推送规则
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.delete_electrocar_otacontinuouspushrules_ex(request, headers, runtime)

    async def delete_electrocar_otacontinuouspushrules_async(
        self,
        request: bot_models.DeleteElectrocarOtacontinuouspushrulesRequest,
    ) -> bot_models.DeleteElectrocarOtacontinuouspushrulesResponse:
        """
        Description: 删除单条连续推送规则
        Summary: 删除单条连续推送规则
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.delete_electrocar_otacontinuouspushrules_ex_async(request, headers, runtime)

    def delete_electrocar_otacontinuouspushrules_ex(
        self,
        request: bot_models.DeleteElectrocarOtacontinuouspushrulesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteElectrocarOtacontinuouspushrulesResponse:
        """
        Description: 删除单条连续推送规则
        Summary: 删除单条连续推送规则
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteElectrocarOtacontinuouspushrulesResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otacontinuouspushrules.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def delete_electrocar_otacontinuouspushrules_ex_async(
        self,
        request: bot_models.DeleteElectrocarOtacontinuouspushrulesRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteElectrocarOtacontinuouspushrulesResponse:
        """
        Description: 删除单条连续推送规则
        Summary: 删除单条连续推送规则
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteElectrocarOtacontinuouspushrulesResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otacontinuouspushrules.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_electrocar_otafirmwarelastest(
        self,
        request: bot_models.QueryElectrocarOtafirmwarelastestRequest,
    ) -> bot_models.QueryElectrocarOtafirmwarelastestResponse:
        """
        Description: 查询产品模块版本号最高的已发布固件包
        Summary: 查询产品模块版本号最高的已发布固件包
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_electrocar_otafirmwarelastest_ex(request, headers, runtime)

    async def query_electrocar_otafirmwarelastest_async(
        self,
        request: bot_models.QueryElectrocarOtafirmwarelastestRequest,
    ) -> bot_models.QueryElectrocarOtafirmwarelastestResponse:
        """
        Description: 查询产品模块版本号最高的已发布固件包
        Summary: 查询产品模块版本号最高的已发布固件包
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_electrocar_otafirmwarelastest_ex_async(request, headers, runtime)

    def query_electrocar_otafirmwarelastest_ex(
        self,
        request: bot_models.QueryElectrocarOtafirmwarelastestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtafirmwarelastestResponse:
        """
        Description: 查询产品模块版本号最高的已发布固件包
        Summary: 查询产品模块版本号最高的已发布固件包
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtafirmwarelastestResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.otafirmwarelastest.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_electrocar_otafirmwarelastest_ex_async(
        self,
        request: bot_models.QueryElectrocarOtafirmwarelastestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryElectrocarOtafirmwarelastestResponse:
        """
        Description: 查询产品模块版本号最高的已发布固件包
        Summary: 查询产品模块版本号最高的已发布固件包
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryElectrocarOtafirmwarelastestResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.otafirmwarelastest.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_electrocar_aipanelskin(
        self,
        request: bot_models.PushElectrocarAipanelskinRequest,
    ) -> bot_models.PushElectrocarAipanelskinResponse:
        """
        Description: AI仪表皮肤包下发
        Summary: AI仪表皮肤包下发
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_electrocar_aipanelskin_ex(request, headers, runtime)

    async def push_electrocar_aipanelskin_async(
        self,
        request: bot_models.PushElectrocarAipanelskinRequest,
    ) -> bot_models.PushElectrocarAipanelskinResponse:
        """
        Description: AI仪表皮肤包下发
        Summary: AI仪表皮肤包下发
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_electrocar_aipanelskin_ex_async(request, headers, runtime)

    def push_electrocar_aipanelskin_ex(
        self,
        request: bot_models.PushElectrocarAipanelskinRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushElectrocarAipanelskinResponse:
        """
        Description: AI仪表皮肤包下发
        Summary: AI仪表皮肤包下发
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushElectrocarAipanelskinResponse(),
            self.do_request('1.0', 'blockchain.bot.electrocar.aipanelskin.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_electrocar_aipanelskin_ex_async(
        self,
        request: bot_models.PushElectrocarAipanelskinRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushElectrocarAipanelskinResponse:
        """
        Description: AI仪表皮肤包下发
        Summary: AI仪表皮肤包下发
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushElectrocarAipanelskinResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.electrocar.aipanelskin.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotplatform_purchaseorder(
        self,
        request: bot_models.QueryIotplatformPurchaseorderRequest,
    ) -> bot_models.QueryIotplatformPurchaseorderResponse:
        """
        Description: 根据设备串号查询采购设备
        Summary: 根据设备串号查询采购设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotplatform_purchaseorder_ex(request, headers, runtime)

    async def query_iotplatform_purchaseorder_async(
        self,
        request: bot_models.QueryIotplatformPurchaseorderRequest,
    ) -> bot_models.QueryIotplatformPurchaseorderResponse:
        """
        Description: 根据设备串号查询采购设备
        Summary: 根据设备串号查询采购设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotplatform_purchaseorder_ex_async(request, headers, runtime)

    def query_iotplatform_purchaseorder_ex(
        self,
        request: bot_models.QueryIotplatformPurchaseorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotplatformPurchaseorderResponse:
        """
        Description: 根据设备串号查询采购设备
        Summary: 根据设备串号查询采购设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotplatformPurchaseorderResponse(),
            self.do_request('1.0', 'blockchain.bot.iotplatform.purchaseorder.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotplatform_purchaseorder_ex_async(
        self,
        request: bot_models.QueryIotplatformPurchaseorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotplatformPurchaseorderResponse:
        """
        Description: 根据设备串号查询采购设备
        Summary: 根据设备串号查询采购设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotplatformPurchaseorderResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotplatform.purchaseorder.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_iotplatform_meshid(
        self,
        request: bot_models.ImportIotplatformMeshidRequest,
    ) -> bot_models.ImportIotplatformMeshidResponse:
        """
        Description: 设备租赁业务中在PC设备出厂时进行MeshId及SN号的关联绑定
        Summary: 绑定MeshId及设备SN
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_iotplatform_meshid_ex(request, headers, runtime)

    async def import_iotplatform_meshid_async(
        self,
        request: bot_models.ImportIotplatformMeshidRequest,
    ) -> bot_models.ImportIotplatformMeshidResponse:
        """
        Description: 设备租赁业务中在PC设备出厂时进行MeshId及SN号的关联绑定
        Summary: 绑定MeshId及设备SN
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_iotplatform_meshid_ex_async(request, headers, runtime)

    def import_iotplatform_meshid_ex(
        self,
        request: bot_models.ImportIotplatformMeshidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportIotplatformMeshidResponse:
        """
        Description: 设备租赁业务中在PC设备出厂时进行MeshId及SN号的关联绑定
        Summary: 绑定MeshId及设备SN
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportIotplatformMeshidResponse(),
            self.do_request('1.0', 'blockchain.bot.iotplatform.meshid.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_iotplatform_meshid_ex_async(
        self,
        request: bot_models.ImportIotplatformMeshidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportIotplatformMeshidResponse:
        """
        Description: 设备租赁业务中在PC设备出厂时进行MeshId及SN号的关联绑定
        Summary: 绑定MeshId及设备SN
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportIotplatformMeshidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotplatform.meshid.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_purchaseorder_thirdparty(
        self,
        request: bot_models.ImportPurchaseorderThirdpartyRequest,
    ) -> bot_models.ImportPurchaseorderThirdpartyResponse:
        """
        Description: 与租赁宝对接采购订单导入的接口
        Summary: 与租赁宝对接采购订单导入的接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_purchaseorder_thirdparty_ex(request, headers, runtime)

    async def import_purchaseorder_thirdparty_async(
        self,
        request: bot_models.ImportPurchaseorderThirdpartyRequest,
    ) -> bot_models.ImportPurchaseorderThirdpartyResponse:
        """
        Description: 与租赁宝对接采购订单导入的接口
        Summary: 与租赁宝对接采购订单导入的接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_purchaseorder_thirdparty_ex_async(request, headers, runtime)

    def import_purchaseorder_thirdparty_ex(
        self,
        request: bot_models.ImportPurchaseorderThirdpartyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportPurchaseorderThirdpartyResponse:
        """
        Description: 与租赁宝对接采购订单导入的接口
        Summary: 与租赁宝对接采购订单导入的接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportPurchaseorderThirdpartyResponse(),
            self.do_request('1.0', 'blockchain.bot.purchaseorder.thirdparty.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_purchaseorder_thirdparty_ex_async(
        self,
        request: bot_models.ImportPurchaseorderThirdpartyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportPurchaseorderThirdpartyResponse:
        """
        Description: 与租赁宝对接采购订单导入的接口
        Summary: 与租赁宝对接采购订单导入的接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportPurchaseorderThirdpartyResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.purchaseorder.thirdparty.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def add_user_role(
        self,
        request: bot_models.AddUserRoleRequest,
    ) -> bot_models.AddUserRoleResponse:
        """
        Description: 采购平台新增供应商角色
        Summary: 采购平台新增供应商角色
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.add_user_role_ex(request, headers, runtime)

    async def add_user_role_async(
        self,
        request: bot_models.AddUserRoleRequest,
    ) -> bot_models.AddUserRoleResponse:
        """
        Description: 采购平台新增供应商角色
        Summary: 采购平台新增供应商角色
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.add_user_role_ex_async(request, headers, runtime)

    def add_user_role_ex(
        self,
        request: bot_models.AddUserRoleRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddUserRoleResponse:
        """
        Description: 采购平台新增供应商角色
        Summary: 采购平台新增供应商角色
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddUserRoleResponse(),
            self.do_request('1.0', 'blockchain.bot.user.role.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def add_user_role_ex_async(
        self,
        request: bot_models.AddUserRoleRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddUserRoleResponse:
        """
        Description: 采购平台新增供应商角色
        Summary: 采购平台新增供应商角色
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddUserRoleResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.user.role.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def add_goods_sku(
        self,
        request: bot_models.AddGoodsSkuRequest,
    ) -> bot_models.AddGoodsSkuResponse:
        """
        Description: 采购平台新增SKU
        Summary: 采购平台新增SKU
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.add_goods_sku_ex(request, headers, runtime)

    async def add_goods_sku_async(
        self,
        request: bot_models.AddGoodsSkuRequest,
    ) -> bot_models.AddGoodsSkuResponse:
        """
        Description: 采购平台新增SKU
        Summary: 采购平台新增SKU
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.add_goods_sku_ex_async(request, headers, runtime)

    def add_goods_sku_ex(
        self,
        request: bot_models.AddGoodsSkuRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddGoodsSkuResponse:
        """
        Description: 采购平台新增SKU
        Summary: 采购平台新增SKU
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddGoodsSkuResponse(),
            self.do_request('1.0', 'blockchain.bot.goods.sku.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def add_goods_sku_ex_async(
        self,
        request: bot_models.AddGoodsSkuRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddGoodsSkuResponse:
        """
        Description: 采购平台新增SKU
        Summary: 采购平台新增SKU
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddGoodsSkuResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.goods.sku.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_meterdata_order(
        self,
        request: bot_models.PushMeterdataOrderRequest,
    ) -> bot_models.PushMeterdataOrderResponse:
        """
        Description: Iotplatform-设备订单计费上传
        Summary: Iotplatform-设备订单计费上传
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_meterdata_order_ex(request, headers, runtime)

    async def push_meterdata_order_async(
        self,
        request: bot_models.PushMeterdataOrderRequest,
    ) -> bot_models.PushMeterdataOrderResponse:
        """
        Description: Iotplatform-设备订单计费上传
        Summary: Iotplatform-设备订单计费上传
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_meterdata_order_ex_async(request, headers, runtime)

    def push_meterdata_order_ex(
        self,
        request: bot_models.PushMeterdataOrderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushMeterdataOrderResponse:
        """
        Description: Iotplatform-设备订单计费上传
        Summary: Iotplatform-设备订单计费上传
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushMeterdataOrderResponse(),
            self.do_request('1.0', 'blockchain.bot.meterdata.order.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_meterdata_order_ex_async(
        self,
        request: bot_models.PushMeterdataOrderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushMeterdataOrderResponse:
        """
        Description: Iotplatform-设备订单计费上传
        Summary: Iotplatform-设备订单计费上传
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushMeterdataOrderResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.meterdata.order.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def open_iotplantform_product(
        self,
        request: bot_models.OpenIotplantformProductRequest,
    ) -> bot_models.OpenIotplantformProductResponse:
        """
        Description: 3c商品开通消息转发
        Summary: 3c商品开通消息转发
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.open_iotplantform_product_ex(request, headers, runtime)

    async def open_iotplantform_product_async(
        self,
        request: bot_models.OpenIotplantformProductRequest,
    ) -> bot_models.OpenIotplantformProductResponse:
        """
        Description: 3c商品开通消息转发
        Summary: 3c商品开通消息转发
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.open_iotplantform_product_ex_async(request, headers, runtime)

    def open_iotplantform_product_ex(
        self,
        request: bot_models.OpenIotplantformProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OpenIotplantformProductResponse:
        """
        Description: 3c商品开通消息转发
        Summary: 3c商品开通消息转发
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OpenIotplantformProductResponse(),
            self.do_request('1.0', 'blockchain.bot.iotplantform.product.open', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def open_iotplantform_product_ex_async(
        self,
        request: bot_models.OpenIotplantformProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OpenIotplantformProductResponse:
        """
        Description: 3c商品开通消息转发
        Summary: 3c商品开通消息转发
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OpenIotplantformProductResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotplantform.product.open', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def stop_iotplantform_product(
        self,
        request: bot_models.StopIotplantformProductRequest,
    ) -> bot_models.StopIotplantformProductResponse:
        """
        Description: 3c商品停止消息转发
        Summary: 3c商品停止消息转发
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.stop_iotplantform_product_ex(request, headers, runtime)

    async def stop_iotplantform_product_async(
        self,
        request: bot_models.StopIotplantformProductRequest,
    ) -> bot_models.StopIotplantformProductResponse:
        """
        Description: 3c商品停止消息转发
        Summary: 3c商品停止消息转发
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.stop_iotplantform_product_ex_async(request, headers, runtime)

    def stop_iotplantform_product_ex(
        self,
        request: bot_models.StopIotplantformProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StopIotplantformProductResponse:
        """
        Description: 3c商品停止消息转发
        Summary: 3c商品停止消息转发
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StopIotplantformProductResponse(),
            self.do_request('1.0', 'blockchain.bot.iotplantform.product.stop', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def stop_iotplantform_product_ex_async(
        self,
        request: bot_models.StopIotplantformProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StopIotplantformProductResponse:
        """
        Description: 3c商品停止消息转发
        Summary: 3c商品停止消息转发
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StopIotplantformProductResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotplantform.product.stop', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def resume_iotplantform_product(
        self,
        request: bot_models.ResumeIotplantformProductRequest,
    ) -> bot_models.ResumeIotplantformProductResponse:
        """
        Description: 3c商品恢复消息转发
        Summary: 3c商品恢复消息转发
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.resume_iotplantform_product_ex(request, headers, runtime)

    async def resume_iotplantform_product_async(
        self,
        request: bot_models.ResumeIotplantformProductRequest,
    ) -> bot_models.ResumeIotplantformProductResponse:
        """
        Description: 3c商品恢复消息转发
        Summary: 3c商品恢复消息转发
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.resume_iotplantform_product_ex_async(request, headers, runtime)

    def resume_iotplantform_product_ex(
        self,
        request: bot_models.ResumeIotplantformProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ResumeIotplantformProductResponse:
        """
        Description: 3c商品恢复消息转发
        Summary: 3c商品恢复消息转发
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ResumeIotplantformProductResponse(),
            self.do_request('1.0', 'blockchain.bot.iotplantform.product.resume', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def resume_iotplantform_product_ex_async(
        self,
        request: bot_models.ResumeIotplantformProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ResumeIotplantformProductResponse:
        """
        Description: 3c商品恢复消息转发
        Summary: 3c商品恢复消息转发
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ResumeIotplantformProductResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotplantform.product.resume', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_iotsuccess_product(
        self,
        request: bot_models.CreateIotsuccessProductRequest,
    ) -> bot_models.CreateIotsuccessProductResponse:
        """
        Description: P01 创建产品，一次性返回明文产品密钥
        Summary: P01 创建产品，一次性返回明文产品密钥
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_iotsuccess_product_ex(request, headers, runtime)

    async def create_iotsuccess_product_async(
        self,
        request: bot_models.CreateIotsuccessProductRequest,
    ) -> bot_models.CreateIotsuccessProductResponse:
        """
        Description: P01 创建产品，一次性返回明文产品密钥
        Summary: P01 创建产品，一次性返回明文产品密钥
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_iotsuccess_product_ex_async(request, headers, runtime)

    def create_iotsuccess_product_ex(
        self,
        request: bot_models.CreateIotsuccessProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotsuccessProductResponse:
        """
        Description: P01 创建产品，一次性返回明文产品密钥
        Summary: P01 创建产品，一次性返回明文产品密钥
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotsuccessProductResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_iotsuccess_product_ex_async(
        self,
        request: bot_models.CreateIotsuccessProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotsuccessProductResponse:
        """
        Description: P01 创建产品，一次性返回明文产品密钥
        Summary: P01 创建产品，一次性返回明文产品密钥
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotsuccessProductResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def detail_iotsuccess_product(
        self,
        request: bot_models.DetailIotsuccessProductRequest,
    ) -> bot_models.DetailIotsuccessProductResponse:
        """
        Description: P02 产品详情，不含产品密钥
        Summary: P02 产品详情，不含产品密钥
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.detail_iotsuccess_product_ex(request, headers, runtime)

    async def detail_iotsuccess_product_async(
        self,
        request: bot_models.DetailIotsuccessProductRequest,
    ) -> bot_models.DetailIotsuccessProductResponse:
        """
        Description: P02 产品详情，不含产品密钥
        Summary: P02 产品详情，不含产品密钥
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.detail_iotsuccess_product_ex_async(request, headers, runtime)

    def detail_iotsuccess_product_ex(
        self,
        request: bot_models.DetailIotsuccessProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DetailIotsuccessProductResponse:
        """
        Description: P02 产品详情，不含产品密钥
        Summary: P02 产品详情，不含产品密钥
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DetailIotsuccessProductResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.detail', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def detail_iotsuccess_product_ex_async(
        self,
        request: bot_models.DetailIotsuccessProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DetailIotsuccessProductResponse:
        """
        Description: P02 产品详情，不含产品密钥
        Summary: P02 产品详情，不含产品密钥
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DetailIotsuccessProductResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.detail', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_iotsuccess_product(
        self,
        request: bot_models.UpdateIotsuccessProductRequest,
    ) -> bot_models.UpdateIotsuccessProductResponse:
        """
        Description: P03 更新产品，至少一个可更新字段
        Summary: P03 更新产品，至少一个可更新字段
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_iotsuccess_product_ex(request, headers, runtime)

    async def update_iotsuccess_product_async(
        self,
        request: bot_models.UpdateIotsuccessProductRequest,
    ) -> bot_models.UpdateIotsuccessProductResponse:
        """
        Description: P03 更新产品，至少一个可更新字段
        Summary: P03 更新产品，至少一个可更新字段
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_iotsuccess_product_ex_async(request, headers, runtime)

    def update_iotsuccess_product_ex(
        self,
        request: bot_models.UpdateIotsuccessProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotsuccessProductResponse:
        """
        Description: P03 更新产品，至少一个可更新字段
        Summary: P03 更新产品，至少一个可更新字段
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotsuccessProductResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_iotsuccess_product_ex_async(
        self,
        request: bot_models.UpdateIotsuccessProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotsuccessProductResponse:
        """
        Description: P03 更新产品，至少一个可更新字段
        Summary: P03 更新产品，至少一个可更新字段
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotsuccessProductResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotsuccess_product(
        self,
        request: bot_models.ListIotsuccessProductRequest,
    ) -> bot_models.ListIotsuccessProductResponse:
        """
        Description: P04 当前租户产品列表
        Summary: P04 当前租户产品列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotsuccess_product_ex(request, headers, runtime)

    async def list_iotsuccess_product_async(
        self,
        request: bot_models.ListIotsuccessProductRequest,
    ) -> bot_models.ListIotsuccessProductResponse:
        """
        Description: P04 当前租户产品列表
        Summary: P04 当前租户产品列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotsuccess_product_ex_async(request, headers, runtime)

    def list_iotsuccess_product_ex(
        self,
        request: bot_models.ListIotsuccessProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductResponse:
        """
        Description: P04 当前租户产品列表
        Summary: P04 当前租户产品列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotsuccess_product_ex_async(
        self,
        request: bot_models.ListIotsuccessProductRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductResponse:
        """
        Description: P04 当前租户产品列表
        Summary: P04 当前租户产品列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotsuccess_product_category(
        self,
        request: bot_models.ListIotsuccessProductCategoryRequest,
    ) -> bot_models.ListIotsuccessProductCategoryResponse:
        """
        Description: P05 可选品类与服务形态、入网及激活组合
        Summary: P05 可选品类与服务形态、入网及激活组合
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotsuccess_product_category_ex(request, headers, runtime)

    async def list_iotsuccess_product_category_async(
        self,
        request: bot_models.ListIotsuccessProductCategoryRequest,
    ) -> bot_models.ListIotsuccessProductCategoryResponse:
        """
        Description: P05 可选品类与服务形态、入网及激活组合
        Summary: P05 可选品类与服务形态、入网及激活组合
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotsuccess_product_category_ex_async(request, headers, runtime)

    def list_iotsuccess_product_category_ex(
        self,
        request: bot_models.ListIotsuccessProductCategoryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductCategoryResponse:
        """
        Description: P05 可选品类与服务形态、入网及激活组合
        Summary: P05 可选品类与服务形态、入网及激活组合
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductCategoryResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.category.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotsuccess_product_category_ex_async(
        self,
        request: bot_models.ListIotsuccessProductCategoryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductCategoryResponse:
        """
        Description: P05 可选品类与服务形态、入网及激活组合
        Summary: P05 可选品类与服务形态、入网及激活组合
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductCategoryResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.category.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotsuccess_product_template_global(
        self,
        request: bot_models.ListIotsuccessProductTemplateGlobalRequest,
    ) -> bot_models.ListIotsuccessProductTemplateGlobalResponse:
        """
        Description: T01 只读全局模板基线
        Summary: T01 只读全局模板基线
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotsuccess_product_template_global_ex(request, headers, runtime)

    async def list_iotsuccess_product_template_global_async(
        self,
        request: bot_models.ListIotsuccessProductTemplateGlobalRequest,
    ) -> bot_models.ListIotsuccessProductTemplateGlobalResponse:
        """
        Description: T01 只读全局模板基线
        Summary: T01 只读全局模板基线
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotsuccess_product_template_global_ex_async(request, headers, runtime)

    def list_iotsuccess_product_template_global_ex(
        self,
        request: bot_models.ListIotsuccessProductTemplateGlobalRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductTemplateGlobalResponse:
        """
        Description: T01 只读全局模板基线
        Summary: T01 只读全局模板基线
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductTemplateGlobalResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.template.global.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotsuccess_product_template_global_ex_async(
        self,
        request: bot_models.ListIotsuccessProductTemplateGlobalRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductTemplateGlobalResponse:
        """
        Description: T01 只读全局模板基线
        Summary: T01 只读全局模板基线
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductTemplateGlobalResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.template.global.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_iotsuccess_product_template(
        self,
        request: bot_models.CreateIotsuccessProductTemplateRequest,
    ) -> bot_models.CreateIotsuccessProductTemplateResponse:
        """
        Description: T02 从零或全局模板创建产品模板
        Summary: T02 从零或全局模板创建产品模板
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_iotsuccess_product_template_ex(request, headers, runtime)

    async def create_iotsuccess_product_template_async(
        self,
        request: bot_models.CreateIotsuccessProductTemplateRequest,
    ) -> bot_models.CreateIotsuccessProductTemplateResponse:
        """
        Description: T02 从零或全局模板创建产品模板
        Summary: T02 从零或全局模板创建产品模板
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_iotsuccess_product_template_ex_async(request, headers, runtime)

    def create_iotsuccess_product_template_ex(
        self,
        request: bot_models.CreateIotsuccessProductTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotsuccessProductTemplateResponse:
        """
        Description: T02 从零或全局模板创建产品模板
        Summary: T02 从零或全局模板创建产品模板
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotsuccessProductTemplateResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.template.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_iotsuccess_product_template_ex_async(
        self,
        request: bot_models.CreateIotsuccessProductTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotsuccessProductTemplateResponse:
        """
        Description: T02 从零或全局模板创建产品模板
        Summary: T02 从零或全局模板创建产品模板
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotsuccessProductTemplateResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.template.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotsuccess_product_template(
        self,
        request: bot_models.ListIotsuccessProductTemplateRequest,
    ) -> bot_models.ListIotsuccessProductTemplateResponse:
        """
        Description: T03 产品模板列表与默认标记
        Summary: T03 产品模板列表与默认标记
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotsuccess_product_template_ex(request, headers, runtime)

    async def list_iotsuccess_product_template_async(
        self,
        request: bot_models.ListIotsuccessProductTemplateRequest,
    ) -> bot_models.ListIotsuccessProductTemplateResponse:
        """
        Description: T03 产品模板列表与默认标记
        Summary: T03 产品模板列表与默认标记
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotsuccess_product_template_ex_async(request, headers, runtime)

    def list_iotsuccess_product_template_ex(
        self,
        request: bot_models.ListIotsuccessProductTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductTemplateResponse:
        """
        Description: T03 产品模板列表与默认标记
        Summary: T03 产品模板列表与默认标记
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductTemplateResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.template.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotsuccess_product_template_ex_async(
        self,
        request: bot_models.ListIotsuccessProductTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductTemplateResponse:
        """
        Description: T03 产品模板列表与默认标记
        Summary: T03 产品模板列表与默认标记
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductTemplateResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.template.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def detail_iotsuccess_product_template(
        self,
        request: bot_models.DetailIotsuccessProductTemplateRequest,
    ) -> bot_models.DetailIotsuccessProductTemplateResponse:
        """
        Description: T04 模板全部配置
        Summary: T04 模板全部配置
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.detail_iotsuccess_product_template_ex(request, headers, runtime)

    async def detail_iotsuccess_product_template_async(
        self,
        request: bot_models.DetailIotsuccessProductTemplateRequest,
    ) -> bot_models.DetailIotsuccessProductTemplateResponse:
        """
        Description: T04 模板全部配置
        Summary: T04 模板全部配置
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.detail_iotsuccess_product_template_ex_async(request, headers, runtime)

    def detail_iotsuccess_product_template_ex(
        self,
        request: bot_models.DetailIotsuccessProductTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DetailIotsuccessProductTemplateResponse:
        """
        Description: T04 模板全部配置
        Summary: T04 模板全部配置
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DetailIotsuccessProductTemplateResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.template.detail', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def detail_iotsuccess_product_template_ex_async(
        self,
        request: bot_models.DetailIotsuccessProductTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DetailIotsuccessProductTemplateResponse:
        """
        Description: T04 模板全部配置
        Summary: T04 模板全部配置
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DetailIotsuccessProductTemplateResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.template.detail', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_iotsuccess_product_template(
        self,
        request: bot_models.UpdateIotsuccessProductTemplateRequest,
    ) -> bot_models.UpdateIotsuccessProductTemplateResponse:
        """
        Description: T05 更新模板语言、音色、角色、模型及语音参数
        Summary: T05 更新模板语言、音色、角色、模型及语音参数
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_iotsuccess_product_template_ex(request, headers, runtime)

    async def update_iotsuccess_product_template_async(
        self,
        request: bot_models.UpdateIotsuccessProductTemplateRequest,
    ) -> bot_models.UpdateIotsuccessProductTemplateResponse:
        """
        Description: T05 更新模板语言、音色、角色、模型及语音参数
        Summary: T05 更新模板语言、音色、角色、模型及语音参数
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_iotsuccess_product_template_ex_async(request, headers, runtime)

    def update_iotsuccess_product_template_ex(
        self,
        request: bot_models.UpdateIotsuccessProductTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotsuccessProductTemplateResponse:
        """
        Description: T05 更新模板语言、音色、角色、模型及语音参数
        Summary: T05 更新模板语言、音色、角色、模型及语音参数
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotsuccessProductTemplateResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.template.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_iotsuccess_product_template_ex_async(
        self,
        request: bot_models.UpdateIotsuccessProductTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotsuccessProductTemplateResponse:
        """
        Description: T05 更新模板语言、音色、角色、模型及语音参数
        Summary: T05 更新模板语言、音色、角色、模型及语音参数
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotsuccessProductTemplateResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.template.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def delete_iotsuccess_product_template(
        self,
        request: bot_models.DeleteIotsuccessProductTemplateRequest,
    ) -> bot_models.DeleteIotsuccessProductTemplateResponse:
        """
        Description: T06 默认模板需先切换，最后一个模板不可删
        Summary: T06 默认模板需先切换，最后一个模板不可删
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.delete_iotsuccess_product_template_ex(request, headers, runtime)

    async def delete_iotsuccess_product_template_async(
        self,
        request: bot_models.DeleteIotsuccessProductTemplateRequest,
    ) -> bot_models.DeleteIotsuccessProductTemplateResponse:
        """
        Description: T06 默认模板需先切换，最后一个模板不可删
        Summary: T06 默认模板需先切换，最后一个模板不可删
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.delete_iotsuccess_product_template_ex_async(request, headers, runtime)

    def delete_iotsuccess_product_template_ex(
        self,
        request: bot_models.DeleteIotsuccessProductTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotsuccessProductTemplateResponse:
        """
        Description: T06 默认模板需先切换，最后一个模板不可删
        Summary: T06 默认模板需先切换，最后一个模板不可删
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotsuccessProductTemplateResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.template.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def delete_iotsuccess_product_template_ex_async(
        self,
        request: bot_models.DeleteIotsuccessProductTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotsuccessProductTemplateResponse:
        """
        Description: T06 默认模板需先切换，最后一个模板不可删
        Summary: T06 默认模板需先切换，最后一个模板不可删
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotsuccessProductTemplateResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.template.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def default_iotsuccess_product_template(
        self,
        request: bot_models.DefaultIotsuccessProductTemplateRequest,
    ) -> bot_models.DefaultIotsuccessProductTemplateResponse:
        """
        Description: T07 设置唯一默认，只影响新激活设备
        Summary: T07 设置唯一默认，只影响新激活设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.default_iotsuccess_product_template_ex(request, headers, runtime)

    async def default_iotsuccess_product_template_async(
        self,
        request: bot_models.DefaultIotsuccessProductTemplateRequest,
    ) -> bot_models.DefaultIotsuccessProductTemplateResponse:
        """
        Description: T07 设置唯一默认，只影响新激活设备
        Summary: T07 设置唯一默认，只影响新激活设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.default_iotsuccess_product_template_ex_async(request, headers, runtime)

    def default_iotsuccess_product_template_ex(
        self,
        request: bot_models.DefaultIotsuccessProductTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DefaultIotsuccessProductTemplateResponse:
        """
        Description: T07 设置唯一默认，只影响新激活设备
        Summary: T07 设置唯一默认，只影响新激活设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DefaultIotsuccessProductTemplateResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.template.default', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def default_iotsuccess_product_template_ex_async(
        self,
        request: bot_models.DefaultIotsuccessProductTemplateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DefaultIotsuccessProductTemplateResponse:
        """
        Description: T07 设置唯一默认，只影响新激活设备
        Summary: T07 设置唯一默认，只影响新激活设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DefaultIotsuccessProductTemplateResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.template.default', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotsuccess_product_voice(
        self,
        request: bot_models.ListIotsuccessProductVoiceRequest,
    ) -> bot_models.ListIotsuccessProductVoiceResponse:
        """
        Description: T08 按语言筛选可选音色
        Summary: T08 按语言筛选可选音色
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotsuccess_product_voice_ex(request, headers, runtime)

    async def list_iotsuccess_product_voice_async(
        self,
        request: bot_models.ListIotsuccessProductVoiceRequest,
    ) -> bot_models.ListIotsuccessProductVoiceResponse:
        """
        Description: T08 按语言筛选可选音色
        Summary: T08 按语言筛选可选音色
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotsuccess_product_voice_ex_async(request, headers, runtime)

    def list_iotsuccess_product_voice_ex(
        self,
        request: bot_models.ListIotsuccessProductVoiceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductVoiceResponse:
        """
        Description: T08 按语言筛选可选音色
        Summary: T08 按语言筛选可选音色
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductVoiceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.voice.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotsuccess_product_voice_ex_async(
        self,
        request: bot_models.ListIotsuccessProductVoiceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductVoiceResponse:
        """
        Description: T08 按语言筛选可选音色
        Summary: T08 按语言筛选可选音色
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductVoiceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.voice.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotsuccess_product_model(
        self,
        request: bot_models.ListIotsuccessProductModelRequest,
    ) -> bot_models.ListIotsuccessProductModelResponse:
        """
        Description: T09 按产品授权和地区筛选模型
        Summary: T09 按产品授权和地区筛选模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotsuccess_product_model_ex(request, headers, runtime)

    async def list_iotsuccess_product_model_async(
        self,
        request: bot_models.ListIotsuccessProductModelRequest,
    ) -> bot_models.ListIotsuccessProductModelResponse:
        """
        Description: T09 按产品授权和地区筛选模型
        Summary: T09 按产品授权和地区筛选模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotsuccess_product_model_ex_async(request, headers, runtime)

    def list_iotsuccess_product_model_ex(
        self,
        request: bot_models.ListIotsuccessProductModelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductModelResponse:
        """
        Description: T09 按产品授权和地区筛选模型
        Summary: T09 按产品授权和地区筛选模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductModelResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.model.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotsuccess_product_model_ex_async(
        self,
        request: bot_models.ListIotsuccessProductModelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductModelResponse:
        """
        Description: T09 按产品授权和地区筛选模型
        Summary: T09 按产品授权和地区筛选模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductModelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.model.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotsuccess_product_plugin_store(
        self,
        request: bot_models.ListIotsuccessProductPluginStoreRequest,
    ) -> bot_models.ListIotsuccessProductPluginStoreResponse:
        """
        Description: G01 官方、本租户及显式授权插件目录
        Summary: G01 官方、本租户及显式授权插件目录
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotsuccess_product_plugin_store_ex(request, headers, runtime)

    async def list_iotsuccess_product_plugin_store_async(
        self,
        request: bot_models.ListIotsuccessProductPluginStoreRequest,
    ) -> bot_models.ListIotsuccessProductPluginStoreResponse:
        """
        Description: G01 官方、本租户及显式授权插件目录
        Summary: G01 官方、本租户及显式授权插件目录
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotsuccess_product_plugin_store_ex_async(request, headers, runtime)

    def list_iotsuccess_product_plugin_store_ex(
        self,
        request: bot_models.ListIotsuccessProductPluginStoreRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductPluginStoreResponse:
        """
        Description: G01 官方、本租户及显式授权插件目录
        Summary: G01 官方、本租户及显式授权插件目录
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductPluginStoreResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.plugin.store.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotsuccess_product_plugin_store_ex_async(
        self,
        request: bot_models.ListIotsuccessProductPluginStoreRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductPluginStoreResponse:
        """
        Description: G01 官方、本租户及显式授权插件目录
        Summary: G01 官方、本租户及显式授权插件目录
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductPluginStoreResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.plugin.store.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotsuccess_product_plugin_binding(
        self,
        request: bot_models.ListIotsuccessProductPluginBindingRequest,
    ) -> bot_models.ListIotsuccessProductPluginBindingResponse:
        """
        Description: G02 产品已绑定插件与生效状态
        Summary: G02 产品已绑定插件与生效状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotsuccess_product_plugin_binding_ex(request, headers, runtime)

    async def list_iotsuccess_product_plugin_binding_async(
        self,
        request: bot_models.ListIotsuccessProductPluginBindingRequest,
    ) -> bot_models.ListIotsuccessProductPluginBindingResponse:
        """
        Description: G02 产品已绑定插件与生效状态
        Summary: G02 产品已绑定插件与生效状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotsuccess_product_plugin_binding_ex_async(request, headers, runtime)

    def list_iotsuccess_product_plugin_binding_ex(
        self,
        request: bot_models.ListIotsuccessProductPluginBindingRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductPluginBindingResponse:
        """
        Description: G02 产品已绑定插件与生效状态
        Summary: G02 产品已绑定插件与生效状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductPluginBindingResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.plugin.binding.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotsuccess_product_plugin_binding_ex_async(
        self,
        request: bot_models.ListIotsuccessProductPluginBindingRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductPluginBindingResponse:
        """
        Description: G02 产品已绑定插件与生效状态
        Summary: G02 产品已绑定插件与生效状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductPluginBindingResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.plugin.binding.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def bind_iotsuccess_product_plugin(
        self,
        request: bot_models.BindIotsuccessProductPluginRequest,
    ) -> bot_models.BindIotsuccessProductPluginResponse:
        """
        Description: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
        Summary: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.bind_iotsuccess_product_plugin_ex(request, headers, runtime)

    async def bind_iotsuccess_product_plugin_async(
        self,
        request: bot_models.BindIotsuccessProductPluginRequest,
    ) -> bot_models.BindIotsuccessProductPluginResponse:
        """
        Description: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
        Summary: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.bind_iotsuccess_product_plugin_ex_async(request, headers, runtime)

    def bind_iotsuccess_product_plugin_ex(
        self,
        request: bot_models.BindIotsuccessProductPluginRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.BindIotsuccessProductPluginResponse:
        """
        Description: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
        Summary: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.BindIotsuccessProductPluginResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.plugin.bind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def bind_iotsuccess_product_plugin_ex_async(
        self,
        request: bot_models.BindIotsuccessProductPluginRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.BindIotsuccessProductPluginResponse:
        """
        Description: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
        Summary: G03 多选原子绑定，下次交互生效，KB句柄映射kbIds
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.BindIotsuccessProductPluginResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.plugin.bind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def unbind_iotsuccess_product_plugin(
        self,
        request: bot_models.UnbindIotsuccessProductPluginRequest,
    ) -> bot_models.UnbindIotsuccessProductPluginResponse:
        """
        Description: G04 高风险解绑，必须显式confirm=true
        Summary: G04 高风险解绑，必须显式confirm=true
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.unbind_iotsuccess_product_plugin_ex(request, headers, runtime)

    async def unbind_iotsuccess_product_plugin_async(
        self,
        request: bot_models.UnbindIotsuccessProductPluginRequest,
    ) -> bot_models.UnbindIotsuccessProductPluginResponse:
        """
        Description: G04 高风险解绑，必须显式confirm=true
        Summary: G04 高风险解绑，必须显式confirm=true
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.unbind_iotsuccess_product_plugin_ex_async(request, headers, runtime)

    def unbind_iotsuccess_product_plugin_ex(
        self,
        request: bot_models.UnbindIotsuccessProductPluginRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UnbindIotsuccessProductPluginResponse:
        """
        Description: G04 高风险解绑，必须显式confirm=true
        Summary: G04 高风险解绑，必须显式confirm=true
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UnbindIotsuccessProductPluginResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.plugin.unbind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def unbind_iotsuccess_product_plugin_ex_async(
        self,
        request: bot_models.UnbindIotsuccessProductPluginRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UnbindIotsuccessProductPluginResponse:
        """
        Description: G04 高风险解绑，必须显式confirm=true
        Summary: G04 高风险解绑，必须显式confirm=true
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UnbindIotsuccessProductPluginResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.plugin.unbind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def upload_iotsuccess_product_skill(
        self,
        request: bot_models.UploadIotsuccessProductSkillRequest,
    ) -> bot_models.UploadIotsuccessProductSkillResponse:
        """
        Description: G05 上传并解析Skill包，返回现有插件创建结果
        Summary: G05 上传并解析Skill包，返回现有插件创建结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.upload_iotsuccess_product_skill_ex(request, headers, runtime)

    async def upload_iotsuccess_product_skill_async(
        self,
        request: bot_models.UploadIotsuccessProductSkillRequest,
    ) -> bot_models.UploadIotsuccessProductSkillResponse:
        """
        Description: G05 上传并解析Skill包，返回现有插件创建结果
        Summary: G05 上传并解析Skill包，返回现有插件创建结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.upload_iotsuccess_product_skill_ex_async(request, headers, runtime)

    def upload_iotsuccess_product_skill_ex(
        self,
        request: bot_models.UploadIotsuccessProductSkillRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UploadIotsuccessProductSkillResponse:
        """
        Description: G05 上传并解析Skill包，返回现有插件创建结果
        Summary: G05 上传并解析Skill包，返回现有插件创建结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UploadIotsuccessProductSkillResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.skill.upload', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def upload_iotsuccess_product_skill_ex_async(
        self,
        request: bot_models.UploadIotsuccessProductSkillRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UploadIotsuccessProductSkillResponse:
        """
        Description: G05 上传并解析Skill包，返回现有插件创建结果
        Summary: G05 上传并解析Skill包，返回现有插件创建结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UploadIotsuccessProductSkillResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.skill.upload', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def status_iotsuccess_product_skill(
        self,
        request: bot_models.StatusIotsuccessProductSkillRequest,
    ) -> bot_models.StatusIotsuccessProductSkillResponse:
        """
        Description: G06 按pluginId查询已有Skill资产状态
        Summary: G06 按pluginId查询已有Skill资产状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.status_iotsuccess_product_skill_ex(request, headers, runtime)

    async def status_iotsuccess_product_skill_async(
        self,
        request: bot_models.StatusIotsuccessProductSkillRequest,
    ) -> bot_models.StatusIotsuccessProductSkillResponse:
        """
        Description: G06 按pluginId查询已有Skill资产状态
        Summary: G06 按pluginId查询已有Skill资产状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.status_iotsuccess_product_skill_ex_async(request, headers, runtime)

    def status_iotsuccess_product_skill_ex(
        self,
        request: bot_models.StatusIotsuccessProductSkillRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StatusIotsuccessProductSkillResponse:
        """
        Description: G06 按pluginId查询已有Skill资产状态
        Summary: G06 按pluginId查询已有Skill资产状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StatusIotsuccessProductSkillResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.skill.status', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def status_iotsuccess_product_skill_ex_async(
        self,
        request: bot_models.StatusIotsuccessProductSkillRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StatusIotsuccessProductSkillResponse:
        """
        Description: G06 按pluginId查询已有Skill资产状态
        Summary: G06 按pluginId查询已有Skill资产状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StatusIotsuccessProductSkillResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.skill.status', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_iotsuccess_product_mcp(
        self,
        request: bot_models.CreateIotsuccessProductMcpRequest,
    ) -> bot_models.CreateIotsuccessProductMcpResponse:
        """
        Description: G07 创建MCP站点，保存前校验
        Summary: G07 创建MCP站点，保存前校验
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_iotsuccess_product_mcp_ex(request, headers, runtime)

    async def create_iotsuccess_product_mcp_async(
        self,
        request: bot_models.CreateIotsuccessProductMcpRequest,
    ) -> bot_models.CreateIotsuccessProductMcpResponse:
        """
        Description: G07 创建MCP站点，保存前校验
        Summary: G07 创建MCP站点，保存前校验
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_iotsuccess_product_mcp_ex_async(request, headers, runtime)

    def create_iotsuccess_product_mcp_ex(
        self,
        request: bot_models.CreateIotsuccessProductMcpRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotsuccessProductMcpResponse:
        """
        Description: G07 创建MCP站点，保存前校验
        Summary: G07 创建MCP站点，保存前校验
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotsuccessProductMcpResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.mcp.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_iotsuccess_product_mcp_ex_async(
        self,
        request: bot_models.CreateIotsuccessProductMcpRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotsuccessProductMcpResponse:
        """
        Description: G07 创建MCP站点，保存前校验
        Summary: G07 创建MCP站点，保存前校验
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotsuccessProductMcpResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.mcp.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_iotsuccess_product_mcp(
        self,
        request: bot_models.UpdateIotsuccessProductMcpRequest,
    ) -> bot_models.UpdateIotsuccessProductMcpResponse:
        """
        Description: G08 更新本租户MCP，headers整体替换，省略保持
        Summary: G08 更新本租户MCP，headers整体替换，省略保持
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_iotsuccess_product_mcp_ex(request, headers, runtime)

    async def update_iotsuccess_product_mcp_async(
        self,
        request: bot_models.UpdateIotsuccessProductMcpRequest,
    ) -> bot_models.UpdateIotsuccessProductMcpResponse:
        """
        Description: G08 更新本租户MCP，headers整体替换，省略保持
        Summary: G08 更新本租户MCP，headers整体替换，省略保持
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_iotsuccess_product_mcp_ex_async(request, headers, runtime)

    def update_iotsuccess_product_mcp_ex(
        self,
        request: bot_models.UpdateIotsuccessProductMcpRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotsuccessProductMcpResponse:
        """
        Description: G08 更新本租户MCP，headers整体替换，省略保持
        Summary: G08 更新本租户MCP，headers整体替换，省略保持
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotsuccessProductMcpResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.mcp.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_iotsuccess_product_mcp_ex_async(
        self,
        request: bot_models.UpdateIotsuccessProductMcpRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotsuccessProductMcpResponse:
        """
        Description: G08 更新本租户MCP，headers整体替换，省略保持
        Summary: G08 更新本租户MCP，headers整体替换，省略保持
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotsuccessProductMcpResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.mcp.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def delete_iotsuccess_product_mcp(
        self,
        request: bot_models.DeleteIotsuccessProductMcpRequest,
    ) -> bot_models.DeleteIotsuccessProductMcpResponse:
        """
        Description: G09 被产品或智能体引用不可删除
        Summary: G09 被产品或智能体引用不可删除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.delete_iotsuccess_product_mcp_ex(request, headers, runtime)

    async def delete_iotsuccess_product_mcp_async(
        self,
        request: bot_models.DeleteIotsuccessProductMcpRequest,
    ) -> bot_models.DeleteIotsuccessProductMcpResponse:
        """
        Description: G09 被产品或智能体引用不可删除
        Summary: G09 被产品或智能体引用不可删除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.delete_iotsuccess_product_mcp_ex_async(request, headers, runtime)

    def delete_iotsuccess_product_mcp_ex(
        self,
        request: bot_models.DeleteIotsuccessProductMcpRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotsuccessProductMcpResponse:
        """
        Description: G09 被产品或智能体引用不可删除
        Summary: G09 被产品或智能体引用不可删除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotsuccessProductMcpResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.mcp.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def delete_iotsuccess_product_mcp_ex_async(
        self,
        request: bot_models.DeleteIotsuccessProductMcpRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotsuccessProductMcpResponse:
        """
        Description: G09 被产品或智能体引用不可删除
        Summary: G09 被产品或智能体引用不可删除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotsuccessProductMcpResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.mcp.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def validate_iotsuccess_product_mcp(
        self,
        request: bot_models.ValidateIotsuccessProductMcpRequest,
    ) -> bot_models.ValidateIotsuccessProductMcpResponse:
        """
        Description: G10 校验wss可达与鉴权，不持久化输入
        Summary: G10 校验wss可达与鉴权，不持久化输入
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.validate_iotsuccess_product_mcp_ex(request, headers, runtime)

    async def validate_iotsuccess_product_mcp_async(
        self,
        request: bot_models.ValidateIotsuccessProductMcpRequest,
    ) -> bot_models.ValidateIotsuccessProductMcpResponse:
        """
        Description: G10 校验wss可达与鉴权，不持久化输入
        Summary: G10 校验wss可达与鉴权，不持久化输入
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.validate_iotsuccess_product_mcp_ex_async(request, headers, runtime)

    def validate_iotsuccess_product_mcp_ex(
        self,
        request: bot_models.ValidateIotsuccessProductMcpRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ValidateIotsuccessProductMcpResponse:
        """
        Description: G10 校验wss可达与鉴权，不持久化输入
        Summary: G10 校验wss可达与鉴权，不持久化输入
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ValidateIotsuccessProductMcpResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.mcp.validate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def validate_iotsuccess_product_mcp_ex_async(
        self,
        request: bot_models.ValidateIotsuccessProductMcpRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ValidateIotsuccessProductMcpResponse:
        """
        Description: G10 校验wss可达与鉴权，不持久化输入
        Summary: G10 校验wss可达与鉴权，不持久化输入
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ValidateIotsuccessProductMcpResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.mcp.validate', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_iotsuccess_product_device(
        self,
        request: bot_models.ImportIotsuccessProductDeviceRequest,
    ) -> bot_models.ImportIotsuccessProductDeviceResponse:
        """
        Description: D01 调用已有设备导入，返回成功/已有/无效名单
        Summary: D01 调用已有设备导入，返回成功/已有/无效名单
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_iotsuccess_product_device_ex(request, headers, runtime)

    async def import_iotsuccess_product_device_async(
        self,
        request: bot_models.ImportIotsuccessProductDeviceRequest,
    ) -> bot_models.ImportIotsuccessProductDeviceResponse:
        """
        Description: D01 调用已有设备导入，返回成功/已有/无效名单
        Summary: D01 调用已有设备导入，返回成功/已有/无效名单
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_iotsuccess_product_device_ex_async(request, headers, runtime)

    def import_iotsuccess_product_device_ex(
        self,
        request: bot_models.ImportIotsuccessProductDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportIotsuccessProductDeviceResponse:
        """
        Description: D01 调用已有设备导入，返回成功/已有/无效名单
        Summary: D01 调用已有设备导入，返回成功/已有/无效名单
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportIotsuccessProductDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.device.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_iotsuccess_product_device_ex_async(
        self,
        request: bot_models.ImportIotsuccessProductDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportIotsuccessProductDeviceResponse:
        """
        Description: D01 调用已有设备导入，返回成功/已有/无效名单
        Summary: D01 调用已有设备导入，返回成功/已有/无效名单
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportIotsuccessProductDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.device.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def status_iotsuccess_product_device_import(
        self,
        request: bot_models.StatusIotsuccessProductDeviceImportRequest,
    ) -> bot_models.StatusIotsuccessProductDeviceImportResponse:
        """
        Description: D02 按产品和MAC查询当前注册状态
        Summary: D02 按产品和MAC查询当前注册状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.status_iotsuccess_product_device_import_ex(request, headers, runtime)

    async def status_iotsuccess_product_device_import_async(
        self,
        request: bot_models.StatusIotsuccessProductDeviceImportRequest,
    ) -> bot_models.StatusIotsuccessProductDeviceImportResponse:
        """
        Description: D02 按产品和MAC查询当前注册状态
        Summary: D02 按产品和MAC查询当前注册状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.status_iotsuccess_product_device_import_ex_async(request, headers, runtime)

    def status_iotsuccess_product_device_import_ex(
        self,
        request: bot_models.StatusIotsuccessProductDeviceImportRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StatusIotsuccessProductDeviceImportResponse:
        """
        Description: D02 按产品和MAC查询当前注册状态
        Summary: D02 按产品和MAC查询当前注册状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StatusIotsuccessProductDeviceImportResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.device.import.status', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def status_iotsuccess_product_device_import_ex_async(
        self,
        request: bot_models.StatusIotsuccessProductDeviceImportRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StatusIotsuccessProductDeviceImportResponse:
        """
        Description: D02 按产品和MAC查询当前注册状态
        Summary: D02 按产品和MAC查询当前注册状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StatusIotsuccessProductDeviceImportResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.device.import.status', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_iotsuccess_product_knowledgebase(
        self,
        request: bot_models.CreateIotsuccessProductKnowledgebaseRequest,
    ) -> bot_models.CreateIotsuccessProductKnowledgebaseResponse:
        """
        Description: K01 创建知识库
        Summary: K01 创建知识库
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_iotsuccess_product_knowledgebase_ex(request, headers, runtime)

    async def create_iotsuccess_product_knowledgebase_async(
        self,
        request: bot_models.CreateIotsuccessProductKnowledgebaseRequest,
    ) -> bot_models.CreateIotsuccessProductKnowledgebaseResponse:
        """
        Description: K01 创建知识库
        Summary: K01 创建知识库
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_iotsuccess_product_knowledgebase_ex_async(request, headers, runtime)

    def create_iotsuccess_product_knowledgebase_ex(
        self,
        request: bot_models.CreateIotsuccessProductKnowledgebaseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotsuccessProductKnowledgebaseResponse:
        """
        Description: K01 创建知识库
        Summary: K01 创建知识库
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotsuccessProductKnowledgebaseResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_iotsuccess_product_knowledgebase_ex_async(
        self,
        request: bot_models.CreateIotsuccessProductKnowledgebaseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateIotsuccessProductKnowledgebaseResponse:
        """
        Description: K01 创建知识库
        Summary: K01 创建知识库
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateIotsuccessProductKnowledgebaseResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotsuccess_product_knowledgebase(
        self,
        request: bot_models.ListIotsuccessProductKnowledgebaseRequest,
    ) -> bot_models.ListIotsuccessProductKnowledgebaseResponse:
        """
        Description: K02 按名称类型分页
        Summary: K02 按名称类型分页
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotsuccess_product_knowledgebase_ex(request, headers, runtime)

    async def list_iotsuccess_product_knowledgebase_async(
        self,
        request: bot_models.ListIotsuccessProductKnowledgebaseRequest,
    ) -> bot_models.ListIotsuccessProductKnowledgebaseResponse:
        """
        Description: K02 按名称类型分页
        Summary: K02 按名称类型分页
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotsuccess_product_knowledgebase_ex_async(request, headers, runtime)

    def list_iotsuccess_product_knowledgebase_ex(
        self,
        request: bot_models.ListIotsuccessProductKnowledgebaseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductKnowledgebaseResponse:
        """
        Description: K02 按名称类型分页
        Summary: K02 按名称类型分页
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductKnowledgebaseResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotsuccess_product_knowledgebase_ex_async(
        self,
        request: bot_models.ListIotsuccessProductKnowledgebaseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductKnowledgebaseResponse:
        """
        Description: K02 按名称类型分页
        Summary: K02 按名称类型分页
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductKnowledgebaseResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def detail_iotsuccess_product_knowledgebase(
        self,
        request: bot_models.DetailIotsuccessProductKnowledgebaseRequest,
    ) -> bot_models.DetailIotsuccessProductKnowledgebaseResponse:
        """
        Description: K03 基本信息、内容统计、关联产品
        Summary: K03 基本信息、内容统计、关联产品
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.detail_iotsuccess_product_knowledgebase_ex(request, headers, runtime)

    async def detail_iotsuccess_product_knowledgebase_async(
        self,
        request: bot_models.DetailIotsuccessProductKnowledgebaseRequest,
    ) -> bot_models.DetailIotsuccessProductKnowledgebaseResponse:
        """
        Description: K03 基本信息、内容统计、关联产品
        Summary: K03 基本信息、内容统计、关联产品
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.detail_iotsuccess_product_knowledgebase_ex_async(request, headers, runtime)

    def detail_iotsuccess_product_knowledgebase_ex(
        self,
        request: bot_models.DetailIotsuccessProductKnowledgebaseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DetailIotsuccessProductKnowledgebaseResponse:
        """
        Description: K03 基本信息、内容统计、关联产品
        Summary: K03 基本信息、内容统计、关联产品
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DetailIotsuccessProductKnowledgebaseResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.detail', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def detail_iotsuccess_product_knowledgebase_ex_async(
        self,
        request: bot_models.DetailIotsuccessProductKnowledgebaseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DetailIotsuccessProductKnowledgebaseResponse:
        """
        Description: K03 基本信息、内容统计、关联产品
        Summary: K03 基本信息、内容统计、关联产品
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DetailIotsuccessProductKnowledgebaseResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.detail', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_iotsuccess_product_knowledgebase(
        self,
        request: bot_models.UpdateIotsuccessProductKnowledgebaseRequest,
    ) -> bot_models.UpdateIotsuccessProductKnowledgebaseResponse:
        """
        Description: K04 更新名称描述
        Summary: K04 更新名称描述
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_iotsuccess_product_knowledgebase_ex(request, headers, runtime)

    async def update_iotsuccess_product_knowledgebase_async(
        self,
        request: bot_models.UpdateIotsuccessProductKnowledgebaseRequest,
    ) -> bot_models.UpdateIotsuccessProductKnowledgebaseResponse:
        """
        Description: K04 更新名称描述
        Summary: K04 更新名称描述
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_iotsuccess_product_knowledgebase_ex_async(request, headers, runtime)

    def update_iotsuccess_product_knowledgebase_ex(
        self,
        request: bot_models.UpdateIotsuccessProductKnowledgebaseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotsuccessProductKnowledgebaseResponse:
        """
        Description: K04 更新名称描述
        Summary: K04 更新名称描述
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotsuccessProductKnowledgebaseResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_iotsuccess_product_knowledgebase_ex_async(
        self,
        request: bot_models.UpdateIotsuccessProductKnowledgebaseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateIotsuccessProductKnowledgebaseResponse:
        """
        Description: K04 更新名称描述
        Summary: K04 更新名称描述
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateIotsuccessProductKnowledgebaseResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def delete_iotsuccess_product_knowledgebase(
        self,
        request: bot_models.DeleteIotsuccessProductKnowledgebaseRequest,
    ) -> bot_models.DeleteIotsuccessProductKnowledgebaseResponse:
        """
        Description: K05 被产品绑定不可删
        Summary: K05 被产品绑定不可删
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.delete_iotsuccess_product_knowledgebase_ex(request, headers, runtime)

    async def delete_iotsuccess_product_knowledgebase_async(
        self,
        request: bot_models.DeleteIotsuccessProductKnowledgebaseRequest,
    ) -> bot_models.DeleteIotsuccessProductKnowledgebaseResponse:
        """
        Description: K05 被产品绑定不可删
        Summary: K05 被产品绑定不可删
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.delete_iotsuccess_product_knowledgebase_ex_async(request, headers, runtime)

    def delete_iotsuccess_product_knowledgebase_ex(
        self,
        request: bot_models.DeleteIotsuccessProductKnowledgebaseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotsuccessProductKnowledgebaseResponse:
        """
        Description: K05 被产品绑定不可删
        Summary: K05 被产品绑定不可删
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotsuccessProductKnowledgebaseResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def delete_iotsuccess_product_knowledgebase_ex_async(
        self,
        request: bot_models.DeleteIotsuccessProductKnowledgebaseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotsuccessProductKnowledgebaseResponse:
        """
        Description: K05 被产品绑定不可删
        Summary: K05 被产品绑定不可删
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotsuccessProductKnowledgebaseResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def upload_iotsuccess_product_knowledgebase_content(
        self,
        request: bot_models.UploadIotsuccessProductKnowledgebaseContentRequest,
    ) -> bot_models.UploadIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K06 创建已有知识文档并交给现有解析链
        Summary: K06 创建已有知识文档并交给现有解析链
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.upload_iotsuccess_product_knowledgebase_content_ex(request, headers, runtime)

    async def upload_iotsuccess_product_knowledgebase_content_async(
        self,
        request: bot_models.UploadIotsuccessProductKnowledgebaseContentRequest,
    ) -> bot_models.UploadIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K06 创建已有知识文档并交给现有解析链
        Summary: K06 创建已有知识文档并交给现有解析链
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.upload_iotsuccess_product_knowledgebase_content_ex_async(request, headers, runtime)

    def upload_iotsuccess_product_knowledgebase_content_ex(
        self,
        request: bot_models.UploadIotsuccessProductKnowledgebaseContentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UploadIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K06 创建已有知识文档并交给现有解析链
        Summary: K06 创建已有知识文档并交给现有解析链
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UploadIotsuccessProductKnowledgebaseContentResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.content.upload', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def upload_iotsuccess_product_knowledgebase_content_ex_async(
        self,
        request: bot_models.UploadIotsuccessProductKnowledgebaseContentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UploadIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K06 创建已有知识文档并交给现有解析链
        Summary: K06 创建已有知识文档并交给现有解析链
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UploadIotsuccessProductKnowledgebaseContentResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.content.upload', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def status_iotsuccess_product_knowledgebase_content(
        self,
        request: bot_models.StatusIotsuccessProductKnowledgebaseContentRequest,
    ) -> bot_models.StatusIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K07 按kbId/docId查询已有文档解析状态
        Summary: K07 按kbId/docId查询已有文档解析状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.status_iotsuccess_product_knowledgebase_content_ex(request, headers, runtime)

    async def status_iotsuccess_product_knowledgebase_content_async(
        self,
        request: bot_models.StatusIotsuccessProductKnowledgebaseContentRequest,
    ) -> bot_models.StatusIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K07 按kbId/docId查询已有文档解析状态
        Summary: K07 按kbId/docId查询已有文档解析状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.status_iotsuccess_product_knowledgebase_content_ex_async(request, headers, runtime)

    def status_iotsuccess_product_knowledgebase_content_ex(
        self,
        request: bot_models.StatusIotsuccessProductKnowledgebaseContentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StatusIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K07 按kbId/docId查询已有文档解析状态
        Summary: K07 按kbId/docId查询已有文档解析状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StatusIotsuccessProductKnowledgebaseContentResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.content.status', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def status_iotsuccess_product_knowledgebase_content_ex_async(
        self,
        request: bot_models.StatusIotsuccessProductKnowledgebaseContentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StatusIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K07 按kbId/docId查询已有文档解析状态
        Summary: K07 按kbId/docId查询已有文档解析状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StatusIotsuccessProductKnowledgebaseContentResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.content.status', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def delete_iotsuccess_product_knowledgebase_content(
        self,
        request: bot_models.DeleteIotsuccessProductKnowledgebaseContentRequest,
    ) -> bot_models.DeleteIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K08 调用已有文档删除与索引清理
        Summary: K08 调用已有文档删除与索引清理
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.delete_iotsuccess_product_knowledgebase_content_ex(request, headers, runtime)

    async def delete_iotsuccess_product_knowledgebase_content_async(
        self,
        request: bot_models.DeleteIotsuccessProductKnowledgebaseContentRequest,
    ) -> bot_models.DeleteIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K08 调用已有文档删除与索引清理
        Summary: K08 调用已有文档删除与索引清理
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.delete_iotsuccess_product_knowledgebase_content_ex_async(request, headers, runtime)

    def delete_iotsuccess_product_knowledgebase_content_ex(
        self,
        request: bot_models.DeleteIotsuccessProductKnowledgebaseContentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K08 调用已有文档删除与索引清理
        Summary: K08 调用已有文档删除与索引清理
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotsuccessProductKnowledgebaseContentResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.content.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def delete_iotsuccess_product_knowledgebase_content_ex_async(
        self,
        request: bot_models.DeleteIotsuccessProductKnowledgebaseContentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K08 调用已有文档删除与索引清理
        Summary: K08 调用已有文档删除与索引清理
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteIotsuccessProductKnowledgebaseContentResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.content.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def set_iotsuccess_product_knowledgebase_trigger(
        self,
        request: bot_models.SetIotsuccessProductKnowledgebaseTriggerRequest,
    ) -> bot_models.SetIotsuccessProductKnowledgebaseTriggerResponse:
        """
        Description: K09 关键词、意图、实体组合触发
        Summary: K09 关键词、意图、实体组合触发
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.set_iotsuccess_product_knowledgebase_trigger_ex(request, headers, runtime)

    async def set_iotsuccess_product_knowledgebase_trigger_async(
        self,
        request: bot_models.SetIotsuccessProductKnowledgebaseTriggerRequest,
    ) -> bot_models.SetIotsuccessProductKnowledgebaseTriggerResponse:
        """
        Description: K09 关键词、意图、实体组合触发
        Summary: K09 关键词、意图、实体组合触发
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.set_iotsuccess_product_knowledgebase_trigger_ex_async(request, headers, runtime)

    def set_iotsuccess_product_knowledgebase_trigger_ex(
        self,
        request: bot_models.SetIotsuccessProductKnowledgebaseTriggerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SetIotsuccessProductKnowledgebaseTriggerResponse:
        """
        Description: K09 关键词、意图、实体组合触发
        Summary: K09 关键词、意图、实体组合触发
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SetIotsuccessProductKnowledgebaseTriggerResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.trigger.set', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def set_iotsuccess_product_knowledgebase_trigger_ex_async(
        self,
        request: bot_models.SetIotsuccessProductKnowledgebaseTriggerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SetIotsuccessProductKnowledgebaseTriggerResponse:
        """
        Description: K09 关键词、意图、实体组合触发
        Summary: K09 关键词、意图、实体组合触发
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SetIotsuccessProductKnowledgebaseTriggerResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.trigger.set', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def test_iotsuccess_product_knowledgebase_recall(
        self,
        request: bot_models.TestIotsuccessProductKnowledgebaseRecallRequest,
    ) -> bot_models.TestIotsuccessProductKnowledgebaseRecallResponse:
        """
        Description: K10 已生效版本召回测试
        Summary: K10 已生效版本召回测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.test_iotsuccess_product_knowledgebase_recall_ex(request, headers, runtime)

    async def test_iotsuccess_product_knowledgebase_recall_async(
        self,
        request: bot_models.TestIotsuccessProductKnowledgebaseRecallRequest,
    ) -> bot_models.TestIotsuccessProductKnowledgebaseRecallResponse:
        """
        Description: K10 已生效版本召回测试
        Summary: K10 已生效版本召回测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.test_iotsuccess_product_knowledgebase_recall_ex_async(request, headers, runtime)

    def test_iotsuccess_product_knowledgebase_recall_ex(
        self,
        request: bot_models.TestIotsuccessProductKnowledgebaseRecallRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.TestIotsuccessProductKnowledgebaseRecallResponse:
        """
        Description: K10 已生效版本召回测试
        Summary: K10 已生效版本召回测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.TestIotsuccessProductKnowledgebaseRecallResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.recall.test', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def test_iotsuccess_product_knowledgebase_recall_ex_async(
        self,
        request: bot_models.TestIotsuccessProductKnowledgebaseRecallRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.TestIotsuccessProductKnowledgebaseRecallResponse:
        """
        Description: K10 已生效版本召回测试
        Summary: K10 已生效版本召回测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.TestIotsuccessProductKnowledgebaseRecallResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.recall.test', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotsuccess_product_license(
        self,
        request: bot_models.ListIotsuccessProductLicenseRequest,
    ) -> bot_models.ListIotsuccessProductLicenseResponse:
        """
        Description: Q01 License码、激活状态、设备、消耗与剩余
        Summary: Q01 License码、激活状态、设备、消耗与剩余
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotsuccess_product_license_ex(request, headers, runtime)

    async def list_iotsuccess_product_license_async(
        self,
        request: bot_models.ListIotsuccessProductLicenseRequest,
    ) -> bot_models.ListIotsuccessProductLicenseResponse:
        """
        Description: Q01 License码、激活状态、设备、消耗与剩余
        Summary: Q01 License码、激活状态、设备、消耗与剩余
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotsuccess_product_license_ex_async(request, headers, runtime)

    def list_iotsuccess_product_license_ex(
        self,
        request: bot_models.ListIotsuccessProductLicenseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductLicenseResponse:
        """
        Description: Q01 License码、激活状态、设备、消耗与剩余
        Summary: Q01 License码、激活状态、设备、消耗与剩余
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductLicenseResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.license.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotsuccess_product_license_ex_async(
        self,
        request: bot_models.ListIotsuccessProductLicenseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductLicenseResponse:
        """
        Description: Q01 License码、激活状态、设备、消耗与剩余
        Summary: Q01 License码、激活状态、设备、消耗与剩余
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductLicenseResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.license.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def overview_iotsuccess_product_quota(
        self,
        request: bot_models.OverviewIotsuccessProductQuotaRequest,
    ) -> bot_models.OverviewIotsuccessProductQuotaResponse:
        """
        Description: Q02 额度总览，带单位和数据时间
        Summary: Q02 额度总览，带单位和数据时间
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.overview_iotsuccess_product_quota_ex(request, headers, runtime)

    async def overview_iotsuccess_product_quota_async(
        self,
        request: bot_models.OverviewIotsuccessProductQuotaRequest,
    ) -> bot_models.OverviewIotsuccessProductQuotaResponse:
        """
        Description: Q02 额度总览，带单位和数据时间
        Summary: Q02 额度总览，带单位和数据时间
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.overview_iotsuccess_product_quota_ex_async(request, headers, runtime)

    def overview_iotsuccess_product_quota_ex(
        self,
        request: bot_models.OverviewIotsuccessProductQuotaRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OverviewIotsuccessProductQuotaResponse:
        """
        Description: Q02 额度总览，带单位和数据时间
        Summary: Q02 额度总览，带单位和数据时间
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OverviewIotsuccessProductQuotaResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.quota.overview', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def overview_iotsuccess_product_quota_ex_async(
        self,
        request: bot_models.OverviewIotsuccessProductQuotaRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OverviewIotsuccessProductQuotaResponse:
        """
        Description: Q02 额度总览，带单位和数据时间
        Summary: Q02 额度总览，带单位和数据时间
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OverviewIotsuccessProductQuotaResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.quota.overview', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotsuccess_product_quota_consumption(
        self,
        request: bot_models.ListIotsuccessProductQuotaConsumptionRequest,
    ) -> bot_models.ListIotsuccessProductQuotaConsumptionResponse:
        """
        Description: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
        Summary: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotsuccess_product_quota_consumption_ex(request, headers, runtime)

    async def list_iotsuccess_product_quota_consumption_async(
        self,
        request: bot_models.ListIotsuccessProductQuotaConsumptionRequest,
    ) -> bot_models.ListIotsuccessProductQuotaConsumptionResponse:
        """
        Description: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
        Summary: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotsuccess_product_quota_consumption_ex_async(request, headers, runtime)

    def list_iotsuccess_product_quota_consumption_ex(
        self,
        request: bot_models.ListIotsuccessProductQuotaConsumptionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductQuotaConsumptionResponse:
        """
        Description: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
        Summary: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductQuotaConsumptionResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.quota.consumption.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotsuccess_product_quota_consumption_ex_async(
        self,
        request: bot_models.ListIotsuccessProductQuotaConsumptionRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductQuotaConsumptionResponse:
        """
        Description: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
        Summary: Q03 UTC+8日周月聚合，范围左闭右开不超过366天
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductQuotaConsumptionResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.quota.consumption.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def status_ioa_product_device_import(
        self,
        request: bot_models.StatusIoaProductDeviceImportRequest,
    ) -> bot_models.StatusIoaProductDeviceImportResponse:
        """
        Description: D02 按产品和MAC查询当前注册状态
        Summary: D02 按产品和MAC查询当前注册状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.status_ioa_product_device_import_ex(request, headers, runtime)

    async def status_ioa_product_device_import_async(
        self,
        request: bot_models.StatusIoaProductDeviceImportRequest,
    ) -> bot_models.StatusIoaProductDeviceImportResponse:
        """
        Description: D02 按产品和MAC查询当前注册状态
        Summary: D02 按产品和MAC查询当前注册状态
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.status_ioa_product_device_import_ex_async(request, headers, runtime)

    def status_ioa_product_device_import_ex(
        self,
        request: bot_models.StatusIoaProductDeviceImportRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StatusIoaProductDeviceImportResponse:
        """
        Description: D02 按产品和MAC查询当前注册状态
        Summary: D02 按产品和MAC查询当前注册状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StatusIoaProductDeviceImportResponse(),
            self.do_request('1.0', 'blockchain.bot.ioa.product.device.import.status', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def status_ioa_product_device_import_ex_async(
        self,
        request: bot_models.StatusIoaProductDeviceImportRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StatusIoaProductDeviceImportResponse:
        """
        Description: D02 按产品和MAC查询当前注册状态
        Summary: D02 按产品和MAC查询当前注册状态
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StatusIoaProductDeviceImportResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.ioa.product.device.import.status', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_iotsuccess_product_knowledgebase_content(
        self,
        request: bot_models.ListIotsuccessProductKnowledgebaseContentRequest,
    ) -> bot_models.ListIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K10 按知识库分页查询文档列表（含解析状态）
        Summary: K10 按知识库分页查询文档列表（含解析状态）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_iotsuccess_product_knowledgebase_content_ex(request, headers, runtime)

    async def list_iotsuccess_product_knowledgebase_content_async(
        self,
        request: bot_models.ListIotsuccessProductKnowledgebaseContentRequest,
    ) -> bot_models.ListIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K10 按知识库分页查询文档列表（含解析状态）
        Summary: K10 按知识库分页查询文档列表（含解析状态）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_iotsuccess_product_knowledgebase_content_ex_async(request, headers, runtime)

    def list_iotsuccess_product_knowledgebase_content_ex(
        self,
        request: bot_models.ListIotsuccessProductKnowledgebaseContentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K10 按知识库分页查询文档列表（含解析状态）
        Summary: K10 按知识库分页查询文档列表（含解析状态）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductKnowledgebaseContentResponse(),
            self.do_request('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.content.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_iotsuccess_product_knowledgebase_content_ex_async(
        self,
        request: bot_models.ListIotsuccessProductKnowledgebaseContentRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListIotsuccessProductKnowledgebaseContentResponse:
        """
        Description: K10 按知识库分页查询文档列表（含解析状态）
        Summary: K10 按知识库分页查询文档列表（含解析状态）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListIotsuccessProductKnowledgebaseContentResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotsuccess.product.knowledgebase.content.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_device_datamodel(
        self,
        request: bot_models.CreateDeviceDatamodelRequest,
    ) -> bot_models.CreateDeviceDatamodelResponse:
        """
        Description: 创建数据模型
        Summary: 创建数据模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_device_datamodel_ex(request, headers, runtime)

    async def create_device_datamodel_async(
        self,
        request: bot_models.CreateDeviceDatamodelRequest,
    ) -> bot_models.CreateDeviceDatamodelResponse:
        """
        Description: 创建数据模型
        Summary: 创建数据模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_device_datamodel_ex_async(request, headers, runtime)

    def create_device_datamodel_ex(
        self,
        request: bot_models.CreateDeviceDatamodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDeviceDatamodelResponse:
        """
        Description: 创建数据模型
        Summary: 创建数据模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDeviceDatamodelResponse(),
            self.do_request('1.0', 'blockchain.bot.device.datamodel.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_device_datamodel_ex_async(
        self,
        request: bot_models.CreateDeviceDatamodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDeviceDatamodelResponse:
        """
        Description: 创建数据模型
        Summary: 创建数据模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDeviceDatamodelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.datamodel.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_device_datamodel(
        self,
        request: bot_models.GetDeviceDatamodelRequest,
    ) -> bot_models.GetDeviceDatamodelResponse:
        """
        Description: 获取数据模型
        Summary: 获取数据模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_device_datamodel_ex(request, headers, runtime)

    async def get_device_datamodel_async(
        self,
        request: bot_models.GetDeviceDatamodelRequest,
    ) -> bot_models.GetDeviceDatamodelResponse:
        """
        Description: 获取数据模型
        Summary: 获取数据模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_device_datamodel_ex_async(request, headers, runtime)

    def get_device_datamodel_ex(
        self,
        request: bot_models.GetDeviceDatamodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDeviceDatamodelResponse:
        """
        Description: 获取数据模型
        Summary: 获取数据模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDeviceDatamodelResponse(),
            self.do_request('1.0', 'blockchain.bot.device.datamodel.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_device_datamodel_ex_async(
        self,
        request: bot_models.GetDeviceDatamodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDeviceDatamodelResponse:
        """
        Description: 获取数据模型
        Summary: 获取数据模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDeviceDatamodelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.datamodel.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_device(
        self,
        request: bot_models.ImportDeviceRequest,
    ) -> bot_models.ImportDeviceResponse:
        """
        Description: 注册设备
        Summary: 注册设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_device_ex(request, headers, runtime)

    async def import_device_async(
        self,
        request: bot_models.ImportDeviceRequest,
    ) -> bot_models.ImportDeviceResponse:
        """
        Description: 注册设备
        Summary: 注册设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_device_ex_async(request, headers, runtime)

    def import_device_ex(
        self,
        request: bot_models.ImportDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportDeviceResponse:
        """
        Description: 注册设备
        Summary: 注册设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.device.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_device_ex_async(
        self,
        request: bot_models.ImportDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportDeviceResponse:
        """
        Description: 注册设备
        Summary: 注册设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_device_bychainid(
        self,
        request: bot_models.GetDeviceBychainidRequest,
    ) -> bot_models.GetDeviceBychainidResponse:
        """
        Description: 通过chainId获取设备详情
        Summary: 通过chainId获取设备详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_device_bychainid_ex(request, headers, runtime)

    async def get_device_bychainid_async(
        self,
        request: bot_models.GetDeviceBychainidRequest,
    ) -> bot_models.GetDeviceBychainidResponse:
        """
        Description: 通过chainId获取设备详情
        Summary: 通过chainId获取设备详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_device_bychainid_ex_async(request, headers, runtime)

    def get_device_bychainid_ex(
        self,
        request: bot_models.GetDeviceBychainidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDeviceBychainidResponse:
        """
        Description: 通过chainId获取设备详情
        Summary: 通过chainId获取设备详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDeviceBychainidResponse(),
            self.do_request('1.0', 'blockchain.bot.device.bychainid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_device_bychainid_ex_async(
        self,
        request: bot_models.GetDeviceBychainidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDeviceBychainidResponse:
        """
        Description: 通过chainId获取设备详情
        Summary: 通过chainId获取设备详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDeviceBychainidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.bychainid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_device_bydeviceid(
        self,
        request: bot_models.GetDeviceBydeviceidRequest,
    ) -> bot_models.GetDeviceBydeviceidResponse:
        """
        Description: 通过deviceId获取设备详情
        Summary: 通过deviceId获取设备详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_device_bydeviceid_ex(request, headers, runtime)

    async def get_device_bydeviceid_async(
        self,
        request: bot_models.GetDeviceBydeviceidRequest,
    ) -> bot_models.GetDeviceBydeviceidResponse:
        """
        Description: 通过deviceId获取设备详情
        Summary: 通过deviceId获取设备详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_device_bydeviceid_ex_async(request, headers, runtime)

    def get_device_bydeviceid_ex(
        self,
        request: bot_models.GetDeviceBydeviceidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDeviceBydeviceidResponse:
        """
        Description: 通过deviceId获取设备详情
        Summary: 通过deviceId获取设备详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDeviceBydeviceidResponse(),
            self.do_request('1.0', 'blockchain.bot.device.bydeviceid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_device_bydeviceid_ex_async(
        self,
        request: bot_models.GetDeviceBydeviceidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDeviceBydeviceidResponse:
        """
        Description: 通过deviceId获取设备详情
        Summary: 通过deviceId获取设备详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDeviceBydeviceidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.bydeviceid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_device_byscene(
        self,
        request: bot_models.ListDeviceBysceneRequest,
    ) -> bot_models.ListDeviceBysceneResponse:
        """
        Description: 通过场景码列举设备
        Summary: 通过场景码列举设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_device_byscene_ex(request, headers, runtime)

    async def list_device_byscene_async(
        self,
        request: bot_models.ListDeviceBysceneRequest,
    ) -> bot_models.ListDeviceBysceneResponse:
        """
        Description: 通过场景码列举设备
        Summary: 通过场景码列举设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_device_byscene_ex_async(request, headers, runtime)

    def list_device_byscene_ex(
        self,
        request: bot_models.ListDeviceBysceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListDeviceBysceneResponse:
        """
        Description: 通过场景码列举设备
        Summary: 通过场景码列举设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListDeviceBysceneResponse(),
            self.do_request('1.0', 'blockchain.bot.device.byscene.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_device_byscene_ex_async(
        self,
        request: bot_models.ListDeviceBysceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListDeviceBysceneResponse:
        """
        Description: 通过场景码列举设备
        Summary: 通过场景码列举设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListDeviceBysceneResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.byscene.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_device_info(
        self,
        request: bot_models.UpdateDeviceInfoRequest,
    ) -> bot_models.UpdateDeviceInfoResponse:
        """
        Description: 更新设备信息
        Summary: 更新设备信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_device_info_ex(request, headers, runtime)

    async def update_device_info_async(
        self,
        request: bot_models.UpdateDeviceInfoRequest,
    ) -> bot_models.UpdateDeviceInfoResponse:
        """
        Description: 更新设备信息
        Summary: 更新设备信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_device_info_ex_async(request, headers, runtime)

    def update_device_info_ex(
        self,
        request: bot_models.UpdateDeviceInfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateDeviceInfoResponse:
        """
        Description: 更新设备信息
        Summary: 更新设备信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateDeviceInfoResponse(),
            self.do_request('1.0', 'blockchain.bot.device.info.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_device_info_ex_async(
        self,
        request: bot_models.UpdateDeviceInfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateDeviceInfoResponse:
        """
        Description: 更新设备信息
        Summary: 更新设备信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateDeviceInfoResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.info.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_distributedevice_bydeviceid(
        self,
        request: bot_models.CreateDistributedeviceBydeviceidRequest,
    ) -> bot_models.CreateDistributedeviceBydeviceidResponse:
        """
        Description: 免签名注册设备
        Summary: 免签名注册设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_distributedevice_bydeviceid_ex(request, headers, runtime)

    async def create_distributedevice_bydeviceid_async(
        self,
        request: bot_models.CreateDistributedeviceBydeviceidRequest,
    ) -> bot_models.CreateDistributedeviceBydeviceidResponse:
        """
        Description: 免签名注册设备
        Summary: 免签名注册设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_distributedevice_bydeviceid_ex_async(request, headers, runtime)

    def create_distributedevice_bydeviceid_ex(
        self,
        request: bot_models.CreateDistributedeviceBydeviceidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceBydeviceidResponse:
        """
        Description: 免签名注册设备
        Summary: 免签名注册设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceBydeviceidResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.bydeviceid.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_distributedevice_bydeviceid_ex_async(
        self,
        request: bot_models.CreateDistributedeviceBydeviceidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceBydeviceidResponse:
        """
        Description: 免签名注册设备
        Summary: 免签名注册设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceBydeviceidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.bydeviceid.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_distributedevice_bychainid(
        self,
        request: bot_models.CreateDistributedeviceBychainidRequest,
    ) -> bot_models.CreateDistributedeviceBychainidResponse:
        """
        Description: 通过链上设备Id发行
        Summary: 通过链上设备Id发行
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_distributedevice_bychainid_ex(request, headers, runtime)

    async def create_distributedevice_bychainid_async(
        self,
        request: bot_models.CreateDistributedeviceBychainidRequest,
    ) -> bot_models.CreateDistributedeviceBychainidResponse:
        """
        Description: 通过链上设备Id发行
        Summary: 通过链上设备Id发行
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_distributedevice_bychainid_ex_async(request, headers, runtime)

    def create_distributedevice_bychainid_ex(
        self,
        request: bot_models.CreateDistributedeviceBychainidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceBychainidResponse:
        """
        Description: 通过链上设备Id发行
        Summary: 通过链上设备Id发行
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceBychainidResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.bychainid.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_distributedevice_bychainid_ex_async(
        self,
        request: bot_models.CreateDistributedeviceBychainidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceBychainidResponse:
        """
        Description: 通过链上设备Id发行
        Summary: 通过链上设备Id发行
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceBychainidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.bychainid.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def replace_distributedevice_bychainid(
        self,
        request: bot_models.ReplaceDistributedeviceBychainidRequest,
    ) -> bot_models.ReplaceDistributedeviceBychainidResponse:
        """
        Description: 替换发行设备
        Summary: 替换发行设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.replace_distributedevice_bychainid_ex(request, headers, runtime)

    async def replace_distributedevice_bychainid_async(
        self,
        request: bot_models.ReplaceDistributedeviceBychainidRequest,
    ) -> bot_models.ReplaceDistributedeviceBychainidResponse:
        """
        Description: 替换发行设备
        Summary: 替换发行设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.replace_distributedevice_bychainid_ex_async(request, headers, runtime)

    def replace_distributedevice_bychainid_ex(
        self,
        request: bot_models.ReplaceDistributedeviceBychainidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ReplaceDistributedeviceBychainidResponse:
        """
        Description: 替换发行设备
        Summary: 替换发行设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ReplaceDistributedeviceBychainidResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.bychainid.replace', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def replace_distributedevice_bychainid_ex_async(
        self,
        request: bot_models.ReplaceDistributedeviceBychainidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ReplaceDistributedeviceBychainidResponse:
        """
        Description: 替换发行设备
        Summary: 替换发行设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ReplaceDistributedeviceBychainidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.bychainid.replace', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def send_collector_bychainid(
        self,
        request: bot_models.SendCollectorBychainidRequest,
    ) -> bot_models.SendCollectorBychainidResponse:
        """
        Description: 上传单个设备所产生的设备数据
        Summary: 上传设备数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.send_collector_bychainid_ex(request, headers, runtime)

    async def send_collector_bychainid_async(
        self,
        request: bot_models.SendCollectorBychainidRequest,
    ) -> bot_models.SendCollectorBychainidResponse:
        """
        Description: 上传单个设备所产生的设备数据
        Summary: 上传设备数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.send_collector_bychainid_ex_async(request, headers, runtime)

    def send_collector_bychainid_ex(
        self,
        request: bot_models.SendCollectorBychainidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendCollectorBychainidResponse:
        """
        Description: 上传单个设备所产生的设备数据
        Summary: 上传设备数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendCollectorBychainidResponse(),
            self.do_request('1.0', 'blockchain.bot.collector.bychainid.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def send_collector_bychainid_ex_async(
        self,
        request: bot_models.SendCollectorBychainidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendCollectorBychainidResponse:
        """
        Description: 上传单个设备所产生的设备数据
        Summary: 上传设备数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendCollectorBychainidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.collector.bychainid.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_distributedevice_bychainid(
        self,
        request: bot_models.GetDistributedeviceBychainidRequest,
    ) -> bot_models.GetDistributedeviceBychainidResponse:
        """
        Description: 通过Id获取发行设备
        Summary: 通过Id获取发行设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_distributedevice_bychainid_ex(request, headers, runtime)

    async def get_distributedevice_bychainid_async(
        self,
        request: bot_models.GetDistributedeviceBychainidRequest,
    ) -> bot_models.GetDistributedeviceBychainidResponse:
        """
        Description: 通过Id获取发行设备
        Summary: 通过Id获取发行设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_distributedevice_bychainid_ex_async(request, headers, runtime)

    def get_distributedevice_bychainid_ex(
        self,
        request: bot_models.GetDistributedeviceBychainidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDistributedeviceBychainidResponse:
        """
        Description: 通过Id获取发行设备
        Summary: 通过Id获取发行设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDistributedeviceBychainidResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.bychainid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_distributedevice_bychainid_ex_async(
        self,
        request: bot_models.GetDistributedeviceBychainidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDistributedeviceBychainidResponse:
        """
        Description: 通过Id获取发行设备
        Summary: 通过Id获取发行设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDistributedeviceBychainidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.bychainid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_distributedevice_byscene(
        self,
        request: bot_models.ListDistributedeviceBysceneRequest,
    ) -> bot_models.ListDistributedeviceBysceneResponse:
        """
        Description: 通过场景码列举发行设备
        Summary: 通过场景码列举发行设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_distributedevice_byscene_ex(request, headers, runtime)

    async def list_distributedevice_byscene_async(
        self,
        request: bot_models.ListDistributedeviceBysceneRequest,
    ) -> bot_models.ListDistributedeviceBysceneResponse:
        """
        Description: 通过场景码列举发行设备
        Summary: 通过场景码列举发行设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_distributedevice_byscene_ex_async(request, headers, runtime)

    def list_distributedevice_byscene_ex(
        self,
        request: bot_models.ListDistributedeviceBysceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListDistributedeviceBysceneResponse:
        """
        Description: 通过场景码列举发行设备
        Summary: 通过场景码列举发行设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListDistributedeviceBysceneResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.byscene.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_distributedevice_byscene_ex_async(
        self,
        request: bot_models.ListDistributedeviceBysceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListDistributedeviceBysceneResponse:
        """
        Description: 通过场景码列举发行设备
        Summary: 通过场景码列举发行设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListDistributedeviceBysceneResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.byscene.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_consumer(
        self,
        request: bot_models.CreateConsumerRequest,
    ) -> bot_models.CreateConsumerResponse:
        """
        Description: 创建消费者
        Summary: 创建消费者
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_consumer_ex(request, headers, runtime)

    async def create_consumer_async(
        self,
        request: bot_models.CreateConsumerRequest,
    ) -> bot_models.CreateConsumerResponse:
        """
        Description: 创建消费者
        Summary: 创建消费者
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_consumer_ex_async(request, headers, runtime)

    def create_consumer_ex(
        self,
        request: bot_models.CreateConsumerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateConsumerResponse:
        """
        Description: 创建消费者
        Summary: 创建消费者
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateConsumerResponse(),
            self.do_request('1.0', 'blockchain.bot.consumer.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_consumer_ex_async(
        self,
        request: bot_models.CreateConsumerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateConsumerResponse:
        """
        Description: 创建消费者
        Summary: 创建消费者
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateConsumerResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.consumer.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def set_consumer_subscribe(
        self,
        request: bot_models.SetConsumerSubscribeRequest,
    ) -> bot_models.SetConsumerSubscribeResponse:
        """
        Description: 消费者订阅
        Summary: 消费者订阅
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.set_consumer_subscribe_ex(request, headers, runtime)

    async def set_consumer_subscribe_async(
        self,
        request: bot_models.SetConsumerSubscribeRequest,
    ) -> bot_models.SetConsumerSubscribeResponse:
        """
        Description: 消费者订阅
        Summary: 消费者订阅
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.set_consumer_subscribe_ex_async(request, headers, runtime)

    def set_consumer_subscribe_ex(
        self,
        request: bot_models.SetConsumerSubscribeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SetConsumerSubscribeResponse:
        """
        Description: 消费者订阅
        Summary: 消费者订阅
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SetConsumerSubscribeResponse(),
            self.do_request('1.0', 'blockchain.bot.consumer.subscribe.set', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def set_consumer_subscribe_ex_async(
        self,
        request: bot_models.SetConsumerSubscribeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SetConsumerSubscribeResponse:
        """
        Description: 消费者订阅
        Summary: 消费者订阅
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SetConsumerSubscribeResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.consumer.subscribe.set', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def set_consumer_unsubscribe(
        self,
        request: bot_models.SetConsumerUnsubscribeRequest,
    ) -> bot_models.SetConsumerUnsubscribeResponse:
        """
        Description: 消费者取消订阅设备
        Summary: 消费者取消订阅设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.set_consumer_unsubscribe_ex(request, headers, runtime)

    async def set_consumer_unsubscribe_async(
        self,
        request: bot_models.SetConsumerUnsubscribeRequest,
    ) -> bot_models.SetConsumerUnsubscribeResponse:
        """
        Description: 消费者取消订阅设备
        Summary: 消费者取消订阅设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.set_consumer_unsubscribe_ex_async(request, headers, runtime)

    def set_consumer_unsubscribe_ex(
        self,
        request: bot_models.SetConsumerUnsubscribeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SetConsumerUnsubscribeResponse:
        """
        Description: 消费者取消订阅设备
        Summary: 消费者取消订阅设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SetConsumerUnsubscribeResponse(),
            self.do_request('1.0', 'blockchain.bot.consumer.unsubscribe.set', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def set_consumer_unsubscribe_ex_async(
        self,
        request: bot_models.SetConsumerUnsubscribeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SetConsumerUnsubscribeResponse:
        """
        Description: 消费者取消订阅设备
        Summary: 消费者取消订阅设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SetConsumerUnsubscribeResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.consumer.unsubscribe.set', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pull_consumer_datasource(
        self,
        request: bot_models.PullConsumerDatasourceRequest,
    ) -> bot_models.PullConsumerDatasourceResponse:
        """
        Description: 消费者获取数据
        Summary: 消费者获取数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pull_consumer_datasource_ex(request, headers, runtime)

    async def pull_consumer_datasource_async(
        self,
        request: bot_models.PullConsumerDatasourceRequest,
    ) -> bot_models.PullConsumerDatasourceResponse:
        """
        Description: 消费者获取数据
        Summary: 消费者获取数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pull_consumer_datasource_ex_async(request, headers, runtime)

    def pull_consumer_datasource_ex(
        self,
        request: bot_models.PullConsumerDatasourceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PullConsumerDatasourceResponse:
        """
        Description: 消费者获取数据
        Summary: 消费者获取数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PullConsumerDatasourceResponse(),
            self.do_request('1.0', 'blockchain.bot.consumer.datasource.pull', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pull_consumer_datasource_ex_async(
        self,
        request: bot_models.PullConsumerDatasourceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PullConsumerDatasourceResponse:
        """
        Description: 消费者获取数据
        Summary: 消费者获取数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PullConsumerDatasourceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.consumer.datasource.pull', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_distributedevice_bydeviceid(
        self,
        request: bot_models.GetDistributedeviceBydeviceidRequest,
    ) -> bot_models.GetDistributedeviceBydeviceidResponse:
        """
        Description: 通过设备id获取发行设备详情
        Summary: 通过设备id获取发行设备详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_distributedevice_bydeviceid_ex(request, headers, runtime)

    async def get_distributedevice_bydeviceid_async(
        self,
        request: bot_models.GetDistributedeviceBydeviceidRequest,
    ) -> bot_models.GetDistributedeviceBydeviceidResponse:
        """
        Description: 通过设备id获取发行设备详情
        Summary: 通过设备id获取发行设备详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_distributedevice_bydeviceid_ex_async(request, headers, runtime)

    def get_distributedevice_bydeviceid_ex(
        self,
        request: bot_models.GetDistributedeviceBydeviceidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDistributedeviceBydeviceidResponse:
        """
        Description: 通过设备id获取发行设备详情
        Summary: 通过设备id获取发行设备详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDistributedeviceBydeviceidResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.bydeviceid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_distributedevice_bydeviceid_ex_async(
        self,
        request: bot_models.GetDistributedeviceBydeviceidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDistributedeviceBydeviceidResponse:
        """
        Description: 通过设备id获取发行设备详情
        Summary: 通过设备id获取发行设备详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDistributedeviceBydeviceidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.bydeviceid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_distributedevice_bydisid(
        self,
        request: bot_models.GetDistributedeviceBydisidRequest,
    ) -> bot_models.GetDistributedeviceBydisidResponse:
        """
        Description: 通过发行id获取设备
        Summary: 通过发行id获取设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_distributedevice_bydisid_ex(request, headers, runtime)

    async def get_distributedevice_bydisid_async(
        self,
        request: bot_models.GetDistributedeviceBydisidRequest,
    ) -> bot_models.GetDistributedeviceBydisidResponse:
        """
        Description: 通过发行id获取设备
        Summary: 通过发行id获取设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_distributedevice_bydisid_ex_async(request, headers, runtime)

    def get_distributedevice_bydisid_ex(
        self,
        request: bot_models.GetDistributedeviceBydisidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDistributedeviceBydisidResponse:
        """
        Description: 通过发行id获取设备
        Summary: 通过发行id获取设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDistributedeviceBydisidResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.bydisid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_distributedevice_bydisid_ex_async(
        self,
        request: bot_models.GetDistributedeviceBydisidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDistributedeviceBydisidResponse:
        """
        Description: 通过发行id获取设备
        Summary: 通过发行id获取设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDistributedeviceBydisidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.bydisid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_peripheral(
        self,
        request: bot_models.ImportPeripheralRequest,
    ) -> bot_models.ImportPeripheralResponse:
        """
        Description: 注册外围设备
        Summary: 注册外围设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_peripheral_ex(request, headers, runtime)

    async def import_peripheral_async(
        self,
        request: bot_models.ImportPeripheralRequest,
    ) -> bot_models.ImportPeripheralResponse:
        """
        Description: 注册外围设备
        Summary: 注册外围设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_peripheral_ex_async(request, headers, runtime)

    def import_peripheral_ex(
        self,
        request: bot_models.ImportPeripheralRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportPeripheralResponse:
        """
        Description: 注册外围设备
        Summary: 注册外围设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportPeripheralResponse(),
            self.do_request('1.0', 'blockchain.bot.peripheral.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_peripheral_ex_async(
        self,
        request: bot_models.ImportPeripheralRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportPeripheralResponse:
        """
        Description: 注册外围设备
        Summary: 注册外围设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportPeripheralResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.peripheral.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_peripheral_bychainperipheralid(
        self,
        request: bot_models.GetPeripheralBychainperipheralidRequest,
    ) -> bot_models.GetPeripheralBychainperipheralidResponse:
        """
        Description: 通过链上外围设备ID获取详情
        Summary: 通过链上外围设备ID获取详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_peripheral_bychainperipheralid_ex(request, headers, runtime)

    async def get_peripheral_bychainperipheralid_async(
        self,
        request: bot_models.GetPeripheralBychainperipheralidRequest,
    ) -> bot_models.GetPeripheralBychainperipheralidResponse:
        """
        Description: 通过链上外围设备ID获取详情
        Summary: 通过链上外围设备ID获取详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_peripheral_bychainperipheralid_ex_async(request, headers, runtime)

    def get_peripheral_bychainperipheralid_ex(
        self,
        request: bot_models.GetPeripheralBychainperipheralidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetPeripheralBychainperipheralidResponse:
        """
        Description: 通过链上外围设备ID获取详情
        Summary: 通过链上外围设备ID获取详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetPeripheralBychainperipheralidResponse(),
            self.do_request('1.0', 'blockchain.bot.peripheral.bychainperipheralid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_peripheral_bychainperipheralid_ex_async(
        self,
        request: bot_models.GetPeripheralBychainperipheralidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetPeripheralBychainperipheralidResponse:
        """
        Description: 通过链上外围设备ID获取详情
        Summary: 通过链上外围设备ID获取详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetPeripheralBychainperipheralidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.peripheral.bychainperipheralid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_peripheral_byperipheralid(
        self,
        request: bot_models.GetPeripheralByperipheralidRequest,
    ) -> bot_models.GetPeripheralByperipheralidResponse:
        """
        Description: 通过外围设备ID获取详情
        Summary: 通过外围设备ID获取详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_peripheral_byperipheralid_ex(request, headers, runtime)

    async def get_peripheral_byperipheralid_async(
        self,
        request: bot_models.GetPeripheralByperipheralidRequest,
    ) -> bot_models.GetPeripheralByperipheralidResponse:
        """
        Description: 通过外围设备ID获取详情
        Summary: 通过外围设备ID获取详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_peripheral_byperipheralid_ex_async(request, headers, runtime)

    def get_peripheral_byperipheralid_ex(
        self,
        request: bot_models.GetPeripheralByperipheralidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetPeripheralByperipheralidResponse:
        """
        Description: 通过外围设备ID获取详情
        Summary: 通过外围设备ID获取详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetPeripheralByperipheralidResponse(),
            self.do_request('1.0', 'blockchain.bot.peripheral.byperipheralid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_peripheral_byperipheralid_ex_async(
        self,
        request: bot_models.GetPeripheralByperipheralidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetPeripheralByperipheralidResponse:
        """
        Description: 通过外围设备ID获取详情
        Summary: 通过外围设备ID获取详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetPeripheralByperipheralidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.peripheral.byperipheralid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_peripheral_byscene(
        self,
        request: bot_models.ListPeripheralBysceneRequest,
    ) -> bot_models.ListPeripheralBysceneResponse:
        """
        Description: 根据场景列举外围设备
        Summary: 根据场景列举外围设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_peripheral_byscene_ex(request, headers, runtime)

    async def list_peripheral_byscene_async(
        self,
        request: bot_models.ListPeripheralBysceneRequest,
    ) -> bot_models.ListPeripheralBysceneResponse:
        """
        Description: 根据场景列举外围设备
        Summary: 根据场景列举外围设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_peripheral_byscene_ex_async(request, headers, runtime)

    def list_peripheral_byscene_ex(
        self,
        request: bot_models.ListPeripheralBysceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListPeripheralBysceneResponse:
        """
        Description: 根据场景列举外围设备
        Summary: 根据场景列举外围设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListPeripheralBysceneResponse(),
            self.do_request('1.0', 'blockchain.bot.peripheral.byscene.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_peripheral_byscene_ex_async(
        self,
        request: bot_models.ListPeripheralBysceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListPeripheralBysceneResponse:
        """
        Description: 根据场景列举外围设备
        Summary: 根据场景列举外围设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListPeripheralBysceneResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.peripheral.byscene.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_distributedevice_byperipheralid(
        self,
        request: bot_models.CreateDistributedeviceByperipheralidRequest,
    ) -> bot_models.CreateDistributedeviceByperipheralidResponse:
        """
        Description: 通过外围设备Id发行
        Summary: 通过外围设备Id发行
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_distributedevice_byperipheralid_ex(request, headers, runtime)

    async def create_distributedevice_byperipheralid_async(
        self,
        request: bot_models.CreateDistributedeviceByperipheralidRequest,
    ) -> bot_models.CreateDistributedeviceByperipheralidResponse:
        """
        Description: 通过外围设备Id发行
        Summary: 通过外围设备Id发行
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_distributedevice_byperipheralid_ex_async(request, headers, runtime)

    def create_distributedevice_byperipheralid_ex(
        self,
        request: bot_models.CreateDistributedeviceByperipheralidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceByperipheralidResponse:
        """
        Description: 通过外围设备Id发行
        Summary: 通过外围设备Id发行
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceByperipheralidResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.byperipheralid.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_distributedevice_byperipheralid_ex_async(
        self,
        request: bot_models.CreateDistributedeviceByperipheralidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceByperipheralidResponse:
        """
        Description: 通过外围设备Id发行
        Summary: 通过外围设备Id发行
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceByperipheralidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.byperipheralid.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_distributedevice_bychainperipheralid(
        self,
        request: bot_models.CreateDistributedeviceBychainperipheralidRequest,
    ) -> bot_models.CreateDistributedeviceBychainperipheralidResponse:
        """
        Description: 通过链上外围设备Id发行
        Summary: 通过链上外围设备Id发行
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_distributedevice_bychainperipheralid_ex(request, headers, runtime)

    async def create_distributedevice_bychainperipheralid_async(
        self,
        request: bot_models.CreateDistributedeviceBychainperipheralidRequest,
    ) -> bot_models.CreateDistributedeviceBychainperipheralidResponse:
        """
        Description: 通过链上外围设备Id发行
        Summary: 通过链上外围设备Id发行
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_distributedevice_bychainperipheralid_ex_async(request, headers, runtime)

    def create_distributedevice_bychainperipheralid_ex(
        self,
        request: bot_models.CreateDistributedeviceBychainperipheralidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceBychainperipheralidResponse:
        """
        Description: 通过链上外围设备Id发行
        Summary: 通过链上外围设备Id发行
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceBychainperipheralidResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.bychainperipheralid.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_distributedevice_bychainperipheralid_ex_async(
        self,
        request: bot_models.CreateDistributedeviceBychainperipheralidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceBychainperipheralidResponse:
        """
        Description: 通过链上外围设备Id发行
        Summary: 通过链上外围设备Id发行
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceBychainperipheralidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.bychainperipheralid.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def replace_distributedevice_bychainperipheralid(
        self,
        request: bot_models.ReplaceDistributedeviceBychainperipheralidRequest,
    ) -> bot_models.ReplaceDistributedeviceBychainperipheralidResponse:
        """
        Description: 替换发行外围设备 by 链上外围设备ID
        Summary: 替换发行外围设备 by 链上外围设备ID
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.replace_distributedevice_bychainperipheralid_ex(request, headers, runtime)

    async def replace_distributedevice_bychainperipheralid_async(
        self,
        request: bot_models.ReplaceDistributedeviceBychainperipheralidRequest,
    ) -> bot_models.ReplaceDistributedeviceBychainperipheralidResponse:
        """
        Description: 替换发行外围设备 by 链上外围设备ID
        Summary: 替换发行外围设备 by 链上外围设备ID
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.replace_distributedevice_bychainperipheralid_ex_async(request, headers, runtime)

    def replace_distributedevice_bychainperipheralid_ex(
        self,
        request: bot_models.ReplaceDistributedeviceBychainperipheralidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ReplaceDistributedeviceBychainperipheralidResponse:
        """
        Description: 替换发行外围设备 by 链上外围设备ID
        Summary: 替换发行外围设备 by 链上外围设备ID
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ReplaceDistributedeviceBychainperipheralidResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.bychainperipheralid.replace', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def replace_distributedevice_bychainperipheralid_ex_async(
        self,
        request: bot_models.ReplaceDistributedeviceBychainperipheralidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ReplaceDistributedeviceBychainperipheralidResponse:
        """
        Description: 替换发行外围设备 by 链上外围设备ID
        Summary: 替换发行外围设备 by 链上外围设备ID
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ReplaceDistributedeviceBychainperipheralidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.bychainperipheralid.replace', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_distributedevice_byperipheralscene(
        self,
        request: bot_models.ListDistributedeviceByperipheralsceneRequest,
    ) -> bot_models.ListDistributedeviceByperipheralsceneResponse:
        """
        Description: 根据场景列举发行外围设备
        Summary: 根据场景列举发行外围设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_distributedevice_byperipheralscene_ex(request, headers, runtime)

    async def list_distributedevice_byperipheralscene_async(
        self,
        request: bot_models.ListDistributedeviceByperipheralsceneRequest,
    ) -> bot_models.ListDistributedeviceByperipheralsceneResponse:
        """
        Description: 根据场景列举发行外围设备
        Summary: 根据场景列举发行外围设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_distributedevice_byperipheralscene_ex_async(request, headers, runtime)

    def list_distributedevice_byperipheralscene_ex(
        self,
        request: bot_models.ListDistributedeviceByperipheralsceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListDistributedeviceByperipheralsceneResponse:
        """
        Description: 根据场景列举发行外围设备
        Summary: 根据场景列举发行外围设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListDistributedeviceByperipheralsceneResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.byperipheralscene.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_distributedevice_byperipheralscene_ex_async(
        self,
        request: bot_models.ListDistributedeviceByperipheralsceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ListDistributedeviceByperipheralsceneResponse:
        """
        Description: 根据场景列举发行外围设备
        Summary: 根据场景列举发行外围设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ListDistributedeviceByperipheralsceneResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.byperipheralscene.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_distributedevice_byperipheralid(
        self,
        request: bot_models.GetDistributedeviceByperipheralidRequest,
    ) -> bot_models.GetDistributedeviceByperipheralidResponse:
        """
        Description: 通过外围设备ID获取发行外围设备信息
        Summary: 通过外围设备ID获取发行外围设备信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_distributedevice_byperipheralid_ex(request, headers, runtime)

    async def get_distributedevice_byperipheralid_async(
        self,
        request: bot_models.GetDistributedeviceByperipheralidRequest,
    ) -> bot_models.GetDistributedeviceByperipheralidResponse:
        """
        Description: 通过外围设备ID获取发行外围设备信息
        Summary: 通过外围设备ID获取发行外围设备信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_distributedevice_byperipheralid_ex_async(request, headers, runtime)

    def get_distributedevice_byperipheralid_ex(
        self,
        request: bot_models.GetDistributedeviceByperipheralidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDistributedeviceByperipheralidResponse:
        """
        Description: 通过外围设备ID获取发行外围设备信息
        Summary: 通过外围设备ID获取发行外围设备信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDistributedeviceByperipheralidResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.byperipheralid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_distributedevice_byperipheralid_ex_async(
        self,
        request: bot_models.GetDistributedeviceByperipheralidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetDistributedeviceByperipheralidResponse:
        """
        Description: 通过外围设备ID获取发行外围设备信息
        Summary: 通过外围设备ID获取发行外围设备信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetDistributedeviceByperipheralidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.byperipheralid.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_distributedevice_bydevice(
        self,
        request: bot_models.CreateDistributedeviceBydeviceRequest,
    ) -> bot_models.CreateDistributedeviceBydeviceResponse:
        """
        Description: 发行设备by_devcie
        Summary: 发行设备by_devcie
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_distributedevice_bydevice_ex(request, headers, runtime)

    async def create_distributedevice_bydevice_async(
        self,
        request: bot_models.CreateDistributedeviceBydeviceRequest,
    ) -> bot_models.CreateDistributedeviceBydeviceResponse:
        """
        Description: 发行设备by_devcie
        Summary: 发行设备by_devcie
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_distributedevice_bydevice_ex_async(request, headers, runtime)

    def create_distributedevice_bydevice_ex(
        self,
        request: bot_models.CreateDistributedeviceBydeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceBydeviceResponse:
        """
        Description: 发行设备by_devcie
        Summary: 发行设备by_devcie
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceBydeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.bydevice.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_distributedevice_bydevice_ex_async(
        self,
        request: bot_models.CreateDistributedeviceBydeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceBydeviceResponse:
        """
        Description: 发行设备by_devcie
        Summary: 发行设备by_devcie
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceBydeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.bydevice.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_task(
        self,
        request: bot_models.CreateTaskRequest,
    ) -> bot_models.CreateTaskResponse:
        """
        Description: 远程任务创建
        Summary: 远程任务创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_task_ex(request, headers, runtime)

    async def create_task_async(
        self,
        request: bot_models.CreateTaskRequest,
    ) -> bot_models.CreateTaskResponse:
        """
        Description: 远程任务创建
        Summary: 远程任务创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_task_ex_async(request, headers, runtime)

    def create_task_ex(
        self,
        request: bot_models.CreateTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateTaskResponse:
        """
        Description: 远程任务创建
        Summary: 远程任务创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateTaskResponse(),
            self.do_request('1.0', 'blockchain.bot.task.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_task_ex_async(
        self,
        request: bot_models.CreateTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateTaskResponse:
        """
        Description: 远程任务创建
        Summary: 远程任务创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateTaskResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.task.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_task(
        self,
        request: bot_models.QueryTaskRequest,
    ) -> bot_models.QueryTaskResponse:
        """
        Description: 远程任务查询
        Summary: 远程任务查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_task_ex(request, headers, runtime)

    async def query_task_async(
        self,
        request: bot_models.QueryTaskRequest,
    ) -> bot_models.QueryTaskResponse:
        """
        Description: 远程任务查询
        Summary: 远程任务查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_task_ex_async(request, headers, runtime)

    def query_task_ex(
        self,
        request: bot_models.QueryTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTaskResponse:
        """
        Description: 远程任务查询
        Summary: 远程任务查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTaskResponse(),
            self.do_request('1.0', 'blockchain.bot.task.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_task_ex_async(
        self,
        request: bot_models.QueryTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTaskResponse:
        """
        Description: 远程任务查询
        Summary: 远程任务查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTaskResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.task.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_analysis(
        self,
        request: bot_models.QueryAnalysisRequest,
    ) -> bot_models.QueryAnalysisResponse:
        """
        Description: 分析数据查询
        Summary: 分析数据查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_analysis_ex(request, headers, runtime)

    async def query_analysis_async(
        self,
        request: bot_models.QueryAnalysisRequest,
    ) -> bot_models.QueryAnalysisResponse:
        """
        Description: 分析数据查询
        Summary: 分析数据查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_analysis_ex_async(request, headers, runtime)

    def query_analysis_ex(
        self,
        request: bot_models.QueryAnalysisRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAnalysisResponse:
        """
        Description: 分析数据查询
        Summary: 分析数据查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAnalysisResponse(),
            self.do_request('1.0', 'blockchain.bot.analysis.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_analysis_ex_async(
        self,
        request: bot_models.QueryAnalysisRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAnalysisResponse:
        """
        Description: 分析数据查询
        Summary: 分析数据查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAnalysisResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.analysis.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def send_collector_bychainidmul(
        self,
        request: bot_models.SendCollectorBychainidmulRequest,
    ) -> bot_models.SendCollectorBychainidmulResponse:
        """
        Description: 上传数据mul（可能是多个不同的设备分别产生的多条数据）
        Summary: 上传设备数据mul
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.send_collector_bychainidmul_ex(request, headers, runtime)

    async def send_collector_bychainidmul_async(
        self,
        request: bot_models.SendCollectorBychainidmulRequest,
    ) -> bot_models.SendCollectorBychainidmulResponse:
        """
        Description: 上传数据mul（可能是多个不同的设备分别产生的多条数据）
        Summary: 上传设备数据mul
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.send_collector_bychainidmul_ex_async(request, headers, runtime)

    def send_collector_bychainidmul_ex(
        self,
        request: bot_models.SendCollectorBychainidmulRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendCollectorBychainidmulResponse:
        """
        Description: 上传数据mul（可能是多个不同的设备分别产生的多条数据）
        Summary: 上传设备数据mul
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendCollectorBychainidmulResponse(),
            self.do_request('1.0', 'blockchain.bot.collector.bychainidmul.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def send_collector_bychainidmul_ex_async(
        self,
        request: bot_models.SendCollectorBychainidmulRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendCollectorBychainidmulResponse:
        """
        Description: 上传数据mul（可能是多个不同的设备分别产生的多条数据）
        Summary: 上传设备数据mul
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendCollectorBychainidmulResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.collector.bychainidmul.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def send_collector_devicebizdata(
        self,
        request: bot_models.SendCollectorDevicebizdataRequest,
    ) -> bot_models.SendCollectorDevicebizdataResponse:
        """
        Description: 上传设备业务数据
        Summary: 上传设备业务数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.send_collector_devicebizdata_ex(request, headers, runtime)

    async def send_collector_devicebizdata_async(
        self,
        request: bot_models.SendCollectorDevicebizdataRequest,
    ) -> bot_models.SendCollectorDevicebizdataResponse:
        """
        Description: 上传设备业务数据
        Summary: 上传设备业务数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.send_collector_devicebizdata_ex_async(request, headers, runtime)

    def send_collector_devicebizdata_ex(
        self,
        request: bot_models.SendCollectorDevicebizdataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendCollectorDevicebizdataResponse:
        """
        Description: 上传设备业务数据
        Summary: 上传设备业务数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendCollectorDevicebizdataResponse(),
            self.do_request('1.0', 'blockchain.bot.collector.devicebizdata.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def send_collector_devicebizdata_ex_async(
        self,
        request: bot_models.SendCollectorDevicebizdataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendCollectorDevicebizdataResponse:
        """
        Description: 上传设备业务数据
        Summary: 上传设备业务数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendCollectorDevicebizdataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.collector.devicebizdata.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_device_infobydevice(
        self,
        request: bot_models.UpdateDeviceInfobydeviceRequest,
    ) -> bot_models.UpdateDeviceInfobydeviceResponse:
        """
        Description: 更新设备信息by_devcie
        Summary: 更新设备信息by_devcie
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_device_infobydevice_ex(request, headers, runtime)

    async def update_device_infobydevice_async(
        self,
        request: bot_models.UpdateDeviceInfobydeviceRequest,
    ) -> bot_models.UpdateDeviceInfobydeviceResponse:
        """
        Description: 更新设备信息by_devcie
        Summary: 更新设备信息by_devcie
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_device_infobydevice_ex_async(request, headers, runtime)

    def update_device_infobydevice_ex(
        self,
        request: bot_models.UpdateDeviceInfobydeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateDeviceInfobydeviceResponse:
        """
        Description: 更新设备信息by_devcie
        Summary: 更新设备信息by_devcie
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateDeviceInfobydeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.device.infobydevice.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_device_infobydevice_ex_async(
        self,
        request: bot_models.UpdateDeviceInfobydeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateDeviceInfobydeviceResponse:
        """
        Description: 更新设备信息by_devcie
        Summary: 更新设备信息by_devcie
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateDeviceInfobydeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.infobydevice.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def offline_device(
        self,
        request: bot_models.OfflineDeviceRequest,
    ) -> bot_models.OfflineDeviceResponse:
        """
        Description: 下线设备
        Summary: 下线设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.offline_device_ex(request, headers, runtime)

    async def offline_device_async(
        self,
        request: bot_models.OfflineDeviceRequest,
    ) -> bot_models.OfflineDeviceResponse:
        """
        Description: 下线设备
        Summary: 下线设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.offline_device_ex_async(request, headers, runtime)

    def offline_device_ex(
        self,
        request: bot_models.OfflineDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OfflineDeviceResponse:
        """
        Description: 下线设备
        Summary: 下线设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OfflineDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.device.offline', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def offline_device_ex_async(
        self,
        request: bot_models.OfflineDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OfflineDeviceResponse:
        """
        Description: 下线设备
        Summary: 下线设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OfflineDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.offline', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def apply_mqtoken(
        self,
        request: bot_models.ApplyMqtokenRequest,
    ) -> bot_models.ApplyMqtokenResponse:
        """
        Description: 申请MQTT token
        Summary: 申请MQTT token
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.apply_mqtoken_ex(request, headers, runtime)

    async def apply_mqtoken_async(
        self,
        request: bot_models.ApplyMqtokenRequest,
    ) -> bot_models.ApplyMqtokenResponse:
        """
        Description: 申请MQTT token
        Summary: 申请MQTT token
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.apply_mqtoken_ex_async(request, headers, runtime)

    def apply_mqtoken_ex(
        self,
        request: bot_models.ApplyMqtokenRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ApplyMqtokenResponse:
        """
        Description: 申请MQTT token
        Summary: 申请MQTT token
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ApplyMqtokenResponse(),
            self.do_request('1.0', 'blockchain.bot.mqtoken.apply', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def apply_mqtoken_ex_async(
        self,
        request: bot_models.ApplyMqtokenRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ApplyMqtokenResponse:
        """
        Description: 申请MQTT token
        Summary: 申请MQTT token
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ApplyMqtokenResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.mqtoken.apply', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_device_registration(
        self,
        request: bot_models.QueryDeviceRegistrationRequest,
    ) -> bot_models.QueryDeviceRegistrationResponse:
        """
        Description: 查询设备所注册的公钥是否正确
        Summary: 查询注册信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_device_registration_ex(request, headers, runtime)

    async def query_device_registration_async(
        self,
        request: bot_models.QueryDeviceRegistrationRequest,
    ) -> bot_models.QueryDeviceRegistrationResponse:
        """
        Description: 查询设备所注册的公钥是否正确
        Summary: 查询注册信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_device_registration_ex_async(request, headers, runtime)

    def query_device_registration_ex(
        self,
        request: bot_models.QueryDeviceRegistrationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceRegistrationResponse:
        """
        Description: 查询设备所注册的公钥是否正确
        Summary: 查询注册信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceRegistrationResponse(),
            self.do_request('1.0', 'blockchain.bot.device.registration.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_device_registration_ex_async(
        self,
        request: bot_models.QueryDeviceRegistrationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceRegistrationResponse:
        """
        Description: 查询设备所注册的公钥是否正确
        Summary: 查询注册信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceRegistrationResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.registration.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def add_abnormal(
        self,
        request: bot_models.AddAbnormalRequest,
    ) -> bot_models.AddAbnormalResponse:
        """
        Description: 设备异常上报
        Summary: 设备异常上报
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.add_abnormal_ex(request, headers, runtime)

    async def add_abnormal_async(
        self,
        request: bot_models.AddAbnormalRequest,
    ) -> bot_models.AddAbnormalResponse:
        """
        Description: 设备异常上报
        Summary: 设备异常上报
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.add_abnormal_ex_async(request, headers, runtime)

    def add_abnormal_ex(
        self,
        request: bot_models.AddAbnormalRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddAbnormalResponse:
        """
        Description: 设备异常上报
        Summary: 设备异常上报
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddAbnormalResponse(),
            self.do_request('1.0', 'blockchain.bot.abnormal.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def add_abnormal_ex_async(
        self,
        request: bot_models.AddAbnormalRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddAbnormalResponse:
        """
        Description: 设备异常上报
        Summary: 设备异常上报
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddAbnormalResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.abnormal.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def online_device(
        self,
        request: bot_models.OnlineDeviceRequest,
    ) -> bot_models.OnlineDeviceResponse:
        """
        Description: 设备下线后，可通过此接口重新上线
        Summary: 设置设备状态为上线
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.online_device_ex(request, headers, runtime)

    async def online_device_async(
        self,
        request: bot_models.OnlineDeviceRequest,
    ) -> bot_models.OnlineDeviceResponse:
        """
        Description: 设备下线后，可通过此接口重新上线
        Summary: 设置设备状态为上线
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.online_device_ex_async(request, headers, runtime)

    def online_device_ex(
        self,
        request: bot_models.OnlineDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OnlineDeviceResponse:
        """
        Description: 设备下线后，可通过此接口重新上线
        Summary: 设置设备状态为上线
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OnlineDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.device.online', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def online_device_ex_async(
        self,
        request: bot_models.OnlineDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OnlineDeviceResponse:
        """
        Description: 设备下线后，可通过此接口重新上线
        Summary: 设置设备状态为上线
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OnlineDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.online', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def offline_device_byunregister(
        self,
        request: bot_models.OfflineDeviceByunregisterRequest,
    ) -> bot_models.OfflineDeviceByunregisterResponse:
        """
        Description: 注销设备
        Summary: 注销设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.offline_device_byunregister_ex(request, headers, runtime)

    async def offline_device_byunregister_async(
        self,
        request: bot_models.OfflineDeviceByunregisterRequest,
    ) -> bot_models.OfflineDeviceByunregisterResponse:
        """
        Description: 注销设备
        Summary: 注销设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.offline_device_byunregister_ex_async(request, headers, runtime)

    def offline_device_byunregister_ex(
        self,
        request: bot_models.OfflineDeviceByunregisterRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OfflineDeviceByunregisterResponse:
        """
        Description: 注销设备
        Summary: 注销设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OfflineDeviceByunregisterResponse(),
            self.do_request('1.0', 'blockchain.bot.device.byunregister.offline', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def offline_device_byunregister_ex_async(
        self,
        request: bot_models.OfflineDeviceByunregisterRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.OfflineDeviceByunregisterResponse:
        """
        Description: 注销设备
        Summary: 注销设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.OfflineDeviceByunregisterResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.byunregister.offline', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_label_trace(
        self,
        request: bot_models.QueryLabelTraceRequest,
    ) -> bot_models.QueryLabelTraceResponse:
        """
        Description: 标签状态查询
        Summary: 标签状态查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_label_trace_ex(request, headers, runtime)

    async def query_label_trace_async(
        self,
        request: bot_models.QueryLabelTraceRequest,
    ) -> bot_models.QueryLabelTraceResponse:
        """
        Description: 标签状态查询
        Summary: 标签状态查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_label_trace_ex_async(request, headers, runtime)

    def query_label_trace_ex(
        self,
        request: bot_models.QueryLabelTraceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryLabelTraceResponse:
        """
        Description: 标签状态查询
        Summary: 标签状态查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryLabelTraceResponse(),
            self.do_request('1.0', 'blockchain.bot.label.trace.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_label_trace_ex_async(
        self,
        request: bot_models.QueryLabelTraceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryLabelTraceResponse:
        """
        Description: 标签状态查询
        Summary: 标签状态查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryLabelTraceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.label.trace.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def sync_label_transfer(
        self,
        request: bot_models.SyncLabelTransferRequest,
    ) -> bot_models.SyncLabelTransferResponse:
        """
        Description: 标签流转状态同步
        Summary: 标签流转状态同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.sync_label_transfer_ex(request, headers, runtime)

    async def sync_label_transfer_async(
        self,
        request: bot_models.SyncLabelTransferRequest,
    ) -> bot_models.SyncLabelTransferResponse:
        """
        Description: 标签流转状态同步
        Summary: 标签流转状态同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.sync_label_transfer_ex_async(request, headers, runtime)

    def sync_label_transfer_ex(
        self,
        request: bot_models.SyncLabelTransferRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncLabelTransferResponse:
        """
        Description: 标签流转状态同步
        Summary: 标签流转状态同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncLabelTransferResponse(),
            self.do_request('1.0', 'blockchain.bot.label.transfer.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def sync_label_transfer_ex_async(
        self,
        request: bot_models.SyncLabelTransferRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncLabelTransferResponse:
        """
        Description: 标签流转状态同步
        Summary: 标签流转状态同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncLabelTransferResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.label.transfer.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def add_label_asset(
        self,
        request: bot_models.AddLabelAssetRequest,
    ) -> bot_models.AddLabelAssetResponse:
        """
        Description: 标签资产绑定
        Summary: 标签资产绑定
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.add_label_asset_ex(request, headers, runtime)

    async def add_label_asset_async(
        self,
        request: bot_models.AddLabelAssetRequest,
    ) -> bot_models.AddLabelAssetResponse:
        """
        Description: 标签资产绑定
        Summary: 标签资产绑定
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.add_label_asset_ex_async(request, headers, runtime)

    def add_label_asset_ex(
        self,
        request: bot_models.AddLabelAssetRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddLabelAssetResponse:
        """
        Description: 标签资产绑定
        Summary: 标签资产绑定
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddLabelAssetResponse(),
            self.do_request('1.0', 'blockchain.bot.label.asset.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def add_label_asset_ex_async(
        self,
        request: bot_models.AddLabelAssetRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddLabelAssetResponse:
        """
        Description: 标签资产绑定
        Summary: 标签资产绑定
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddLabelAssetResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.label.asset.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_data_bytxhash(
        self,
        request: bot_models.QueryDataBytxhashRequest,
    ) -> bot_models.QueryDataBytxhashResponse:
        """
        Description: 通过tx_hash查询上链信息
        Summary: 链上信息查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_data_bytxhash_ex(request, headers, runtime)

    async def query_data_bytxhash_async(
        self,
        request: bot_models.QueryDataBytxhashRequest,
    ) -> bot_models.QueryDataBytxhashResponse:
        """
        Description: 通过tx_hash查询上链信息
        Summary: 链上信息查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_data_bytxhash_ex_async(request, headers, runtime)

    def query_data_bytxhash_ex(
        self,
        request: bot_models.QueryDataBytxhashRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDataBytxhashResponse:
        """
        Description: 通过tx_hash查询上链信息
        Summary: 链上信息查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDataBytxhashResponse(),
            self.do_request('1.0', 'blockchain.bot.data.bytxhash.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_data_bytxhash_ex_async(
        self,
        request: bot_models.QueryDataBytxhashRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDataBytxhashResponse:
        """
        Description: 通过tx_hash查询上链信息
        Summary: 链上信息查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDataBytxhashResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.data.bytxhash.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_unprocessed_task(
        self,
        request: bot_models.ExecUnprocessedTaskRequest,
    ) -> bot_models.ExecUnprocessedTaskResponse:
        """
        Description: 根据taskId 执行未处理的任务
        Summary: 执行未处理的任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_unprocessed_task_ex(request, headers, runtime)

    async def exec_unprocessed_task_async(
        self,
        request: bot_models.ExecUnprocessedTaskRequest,
    ) -> bot_models.ExecUnprocessedTaskResponse:
        """
        Description: 根据taskId 执行未处理的任务
        Summary: 执行未处理的任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_unprocessed_task_ex_async(request, headers, runtime)

    def exec_unprocessed_task_ex(
        self,
        request: bot_models.ExecUnprocessedTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecUnprocessedTaskResponse:
        """
        Description: 根据taskId 执行未处理的任务
        Summary: 执行未处理的任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecUnprocessedTaskResponse(),
            self.do_request('1.0', 'blockchain.bot.unprocessed.task.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_unprocessed_task_ex_async(
        self,
        request: bot_models.ExecUnprocessedTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecUnprocessedTaskResponse:
        """
        Description: 根据taskId 执行未处理的任务
        Summary: 执行未处理的任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecUnprocessedTaskResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.unprocessed.task.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def send_collector_summarydata(
        self,
        request: bot_models.SendCollectorSummarydataRequest,
    ) -> bot_models.SendCollectorSummarydataResponse:
        """
        Description: 上传汇总数据
        Summary: 上传汇总数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.send_collector_summarydata_ex(request, headers, runtime)

    async def send_collector_summarydata_async(
        self,
        request: bot_models.SendCollectorSummarydataRequest,
    ) -> bot_models.SendCollectorSummarydataResponse:
        """
        Description: 上传汇总数据
        Summary: 上传汇总数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.send_collector_summarydata_ex_async(request, headers, runtime)

    def send_collector_summarydata_ex(
        self,
        request: bot_models.SendCollectorSummarydataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendCollectorSummarydataResponse:
        """
        Description: 上传汇总数据
        Summary: 上传汇总数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendCollectorSummarydataResponse(),
            self.do_request('1.0', 'blockchain.bot.collector.summarydata.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def send_collector_summarydata_ex_async(
        self,
        request: bot_models.SendCollectorSummarydataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendCollectorSummarydataResponse:
        """
        Description: 上传汇总数据
        Summary: 上传汇总数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendCollectorSummarydataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.collector.summarydata.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def add_certificate(
        self,
        request: bot_models.AddCertificateRequest,
    ) -> bot_models.AddCertificateResponse:
        """
        Description: 根据请求体内容保存密钥
        Summary: 保存公钥
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.add_certificate_ex(request, headers, runtime)

    async def add_certificate_async(
        self,
        request: bot_models.AddCertificateRequest,
    ) -> bot_models.AddCertificateResponse:
        """
        Description: 根据请求体内容保存密钥
        Summary: 保存公钥
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.add_certificate_ex_async(request, headers, runtime)

    def add_certificate_ex(
        self,
        request: bot_models.AddCertificateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddCertificateResponse:
        """
        Description: 根据请求体内容保存密钥
        Summary: 保存公钥
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddCertificateResponse(),
            self.do_request('1.0', 'blockchain.bot.certificate.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def add_certificate_ex_async(
        self,
        request: bot_models.AddCertificateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddCertificateResponse:
        """
        Description: 根据请求体内容保存密钥
        Summary: 保存公钥
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddCertificateResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.certificate.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def add_tenant(
        self,
        request: bot_models.AddTenantRequest,
    ) -> bot_models.AddTenantResponse:
        """
        Description: 新增租户
        Summary: 新增租户
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.add_tenant_ex(request, headers, runtime)

    async def add_tenant_async(
        self,
        request: bot_models.AddTenantRequest,
    ) -> bot_models.AddTenantResponse:
        """
        Description: 新增租户
        Summary: 新增租户
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.add_tenant_ex_async(request, headers, runtime)

    def add_tenant_ex(
        self,
        request: bot_models.AddTenantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddTenantResponse:
        """
        Description: 新增租户
        Summary: 新增租户
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddTenantResponse(),
            self.do_request('1.0', 'blockchain.bot.tenant.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def add_tenant_ex_async(
        self,
        request: bot_models.AddTenantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddTenantResponse:
        """
        Description: 新增租户
        Summary: 新增租户
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddTenantResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.tenant.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def add_scene(
        self,
        request: bot_models.AddSceneRequest,
    ) -> bot_models.AddSceneResponse:
        """
        Description: 新增场景码
        Summary: 新增场景码
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.add_scene_ex(request, headers, runtime)

    async def add_scene_async(
        self,
        request: bot_models.AddSceneRequest,
    ) -> bot_models.AddSceneResponse:
        """
        Description: 新增场景码
        Summary: 新增场景码
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.add_scene_ex_async(request, headers, runtime)

    def add_scene_ex(
        self,
        request: bot_models.AddSceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddSceneResponse:
        """
        Description: 新增场景码
        Summary: 新增场景码
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddSceneResponse(),
            self.do_request('1.0', 'blockchain.bot.scene.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def add_scene_ex_async(
        self,
        request: bot_models.AddSceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddSceneResponse:
        """
        Description: 新增场景码
        Summary: 新增场景码
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddSceneResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.scene.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def deploy_scene(
        self,
        request: bot_models.DeploySceneRequest,
    ) -> bot_models.DeploySceneResponse:
        """
        Description: 部署场景合同
        Summary: 部署场景合同
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.deploy_scene_ex(request, headers, runtime)

    async def deploy_scene_async(
        self,
        request: bot_models.DeploySceneRequest,
    ) -> bot_models.DeploySceneResponse:
        """
        Description: 部署场景合同
        Summary: 部署场景合同
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.deploy_scene_ex_async(request, headers, runtime)

    def deploy_scene_ex(
        self,
        request: bot_models.DeploySceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeploySceneResponse:
        """
        Description: 部署场景合同
        Summary: 部署场景合同
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeploySceneResponse(),
            self.do_request('1.0', 'blockchain.bot.scene.deploy', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def deploy_scene_ex_async(
        self,
        request: bot_models.DeploySceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeploySceneResponse:
        """
        Description: 部署场景合同
        Summary: 部署场景合同
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeploySceneResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.scene.deploy', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def add_sdk(
        self,
        request: bot_models.AddSdkRequest,
    ) -> bot_models.AddSdkResponse:
        """
        Description: 新增sdk
        Summary: 新增sdk
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.add_sdk_ex(request, headers, runtime)

    async def add_sdk_async(
        self,
        request: bot_models.AddSdkRequest,
    ) -> bot_models.AddSdkResponse:
        """
        Description: 新增sdk
        Summary: 新增sdk
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.add_sdk_ex_async(request, headers, runtime)

    def add_sdk_ex(
        self,
        request: bot_models.AddSdkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddSdkResponse:
        """
        Description: 新增sdk
        Summary: 新增sdk
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddSdkResponse(),
            self.do_request('1.0', 'blockchain.bot.sdk.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def add_sdk_ex_async(
        self,
        request: bot_models.AddSdkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddSdkResponse:
        """
        Description: 新增sdk
        Summary: 新增sdk
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddSdkResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.sdk.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_sdk(
        self,
        request: bot_models.UpdateSdkRequest,
    ) -> bot_models.UpdateSdkResponse:
        """
        Description: 更新sdk
        Summary: 更新sdk
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_sdk_ex(request, headers, runtime)

    async def update_sdk_async(
        self,
        request: bot_models.UpdateSdkRequest,
    ) -> bot_models.UpdateSdkResponse:
        """
        Description: 更新sdk
        Summary: 更新sdk
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_sdk_ex_async(request, headers, runtime)

    def update_sdk_ex(
        self,
        request: bot_models.UpdateSdkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateSdkResponse:
        """
        Description: 更新sdk
        Summary: 更新sdk
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateSdkResponse(),
            self.do_request('1.0', 'blockchain.bot.sdk.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_sdk_ex_async(
        self,
        request: bot_models.UpdateSdkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateSdkResponse:
        """
        Description: 更新sdk
        Summary: 更新sdk
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateSdkResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.sdk.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def add_productkey(
        self,
        request: bot_models.AddProductkeyRequest,
    ) -> bot_models.AddProductkeyResponse:
        """
        Description: 新增productKey
        Summary: 新增productKey
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.add_productkey_ex(request, headers, runtime)

    async def add_productkey_async(
        self,
        request: bot_models.AddProductkeyRequest,
    ) -> bot_models.AddProductkeyResponse:
        """
        Description: 新增productKey
        Summary: 新增productKey
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.add_productkey_ex_async(request, headers, runtime)

    def add_productkey_ex(
        self,
        request: bot_models.AddProductkeyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddProductkeyResponse:
        """
        Description: 新增productKey
        Summary: 新增productKey
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddProductkeyResponse(),
            self.do_request('1.0', 'blockchain.bot.productkey.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def add_productkey_ex_async(
        self,
        request: bot_models.AddProductkeyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddProductkeyResponse:
        """
        Description: 新增productKey
        Summary: 新增productKey
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddProductkeyResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.productkey.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_productkey(
        self,
        request: bot_models.UpdateProductkeyRequest,
    ) -> bot_models.UpdateProductkeyResponse:
        """
        Description: 更新productKey
        Summary: 更新productKey
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_productkey_ex(request, headers, runtime)

    async def update_productkey_async(
        self,
        request: bot_models.UpdateProductkeyRequest,
    ) -> bot_models.UpdateProductkeyResponse:
        """
        Description: 更新productKey
        Summary: 更新productKey
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_productkey_ex_async(request, headers, runtime)

    def update_productkey_ex(
        self,
        request: bot_models.UpdateProductkeyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateProductkeyResponse:
        """
        Description: 更新productKey
        Summary: 更新productKey
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateProductkeyResponse(),
            self.do_request('1.0', 'blockchain.bot.productkey.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_productkey_ex_async(
        self,
        request: bot_models.UpdateProductkeyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateProductkeyResponse:
        """
        Description: 更新productKey
        Summary: 更新productKey
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateProductkeyResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.productkey.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_tenant(
        self,
        request: bot_models.UpdateTenantRequest,
    ) -> bot_models.UpdateTenantResponse:
        """
        Description: 更新租户
        Summary: 更新租户
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_tenant_ex(request, headers, runtime)

    async def update_tenant_async(
        self,
        request: bot_models.UpdateTenantRequest,
    ) -> bot_models.UpdateTenantResponse:
        """
        Description: 更新租户
        Summary: 更新租户
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_tenant_ex_async(request, headers, runtime)

    def update_tenant_ex(
        self,
        request: bot_models.UpdateTenantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateTenantResponse:
        """
        Description: 更新租户
        Summary: 更新租户
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateTenantResponse(),
            self.do_request('1.0', 'blockchain.bot.tenant.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_tenant_ex_async(
        self,
        request: bot_models.UpdateTenantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateTenantResponse:
        """
        Description: 更新租户
        Summary: 更新租户
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateTenantResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.tenant.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_scene(
        self,
        request: bot_models.UpdateSceneRequest,
    ) -> bot_models.UpdateSceneResponse:
        """
        Description: 更新场景码
        Summary: 更新场景码
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_scene_ex(request, headers, runtime)

    async def update_scene_async(
        self,
        request: bot_models.UpdateSceneRequest,
    ) -> bot_models.UpdateSceneResponse:
        """
        Description: 更新场景码
        Summary: 更新场景码
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_scene_ex_async(request, headers, runtime)

    def update_scene_ex(
        self,
        request: bot_models.UpdateSceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateSceneResponse:
        """
        Description: 更新场景码
        Summary: 更新场景码
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateSceneResponse(),
            self.do_request('1.0', 'blockchain.bot.scene.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_scene_ex_async(
        self,
        request: bot_models.UpdateSceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateSceneResponse:
        """
        Description: 更新场景码
        Summary: 更新场景码
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateSceneResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.scene.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def send_label_transferonasync(
        self,
        request: bot_models.SendLabelTransferonasyncRequest,
    ) -> bot_models.SendLabelTransferonasyncResponse:
        """
        Description: 上报标签流转的异步接口，是 blockchain.bot.label.transfer.sync的异步接口版本
        Summary: 上报标签流转的异步接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.send_label_transferonasync_ex(request, headers, runtime)

    async def send_label_transferonasync_async(
        self,
        request: bot_models.SendLabelTransferonasyncRequest,
    ) -> bot_models.SendLabelTransferonasyncResponse:
        """
        Description: 上报标签流转的异步接口，是 blockchain.bot.label.transfer.sync的异步接口版本
        Summary: 上报标签流转的异步接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.send_label_transferonasync_ex_async(request, headers, runtime)

    def send_label_transferonasync_ex(
        self,
        request: bot_models.SendLabelTransferonasyncRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendLabelTransferonasyncResponse:
        """
        Description: 上报标签流转的异步接口，是 blockchain.bot.label.transfer.sync的异步接口版本
        Summary: 上报标签流转的异步接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendLabelTransferonasyncResponse(),
            self.do_request('1.0', 'blockchain.bot.label.transferonasync.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def send_label_transferonasync_ex_async(
        self,
        request: bot_models.SendLabelTransferonasyncRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendLabelTransferonasyncResponse:
        """
        Description: 上报标签流转的异步接口，是 blockchain.bot.label.transfer.sync的异步接口版本
        Summary: 上报标签流转的异步接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendLabelTransferonasyncResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.label.transferonasync.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_async_request(
        self,
        request: bot_models.QueryAsyncRequestRequest,
    ) -> bot_models.QueryAsyncRequestResponse:
        """
        Description: 调用异步接口后，在reponsePeriod 天内，可调用此接口查询异步接口的执行结果
        Summary: 异步接口结果查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_async_request_ex(request, headers, runtime)

    async def query_async_request_async(
        self,
        request: bot_models.QueryAsyncRequestRequest,
    ) -> bot_models.QueryAsyncRequestResponse:
        """
        Description: 调用异步接口后，在reponsePeriod 天内，可调用此接口查询异步接口的执行结果
        Summary: 异步接口结果查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_async_request_ex_async(request, headers, runtime)

    def query_async_request_ex(
        self,
        request: bot_models.QueryAsyncRequestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAsyncRequestResponse:
        """
        Description: 调用异步接口后，在reponsePeriod 天内，可调用此接口查询异步接口的执行结果
        Summary: 异步接口结果查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAsyncRequestResponse(),
            self.do_request('1.0', 'blockchain.bot.async.request.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_async_request_ex_async(
        self,
        request: bot_models.QueryAsyncRequestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAsyncRequestResponse:
        """
        Description: 调用异步接口后，在reponsePeriod 天内，可调用此接口查询异步接口的执行结果
        Summary: 异步接口结果查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAsyncRequestResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.async.request.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_tenant(
        self,
        request: bot_models.PagequeryTenantRequest,
    ) -> bot_models.PagequeryTenantResponse:
        """
        Description: 分页查询租户
        Summary: 分页查询租户
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_tenant_ex(request, headers, runtime)

    async def pagequery_tenant_async(
        self,
        request: bot_models.PagequeryTenantRequest,
    ) -> bot_models.PagequeryTenantResponse:
        """
        Description: 分页查询租户
        Summary: 分页查询租户
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_tenant_ex_async(request, headers, runtime)

    def pagequery_tenant_ex(
        self,
        request: bot_models.PagequeryTenantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryTenantResponse:
        """
        Description: 分页查询租户
        Summary: 分页查询租户
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryTenantResponse(),
            self.do_request('1.0', 'blockchain.bot.tenant.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_tenant_ex_async(
        self,
        request: bot_models.PagequeryTenantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryTenantResponse:
        """
        Description: 分页查询租户
        Summary: 分页查询租户
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryTenantResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.tenant.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_scene(
        self,
        request: bot_models.PagequerySceneRequest,
    ) -> bot_models.PagequerySceneResponse:
        """
        Description: 分页查询场景码
        Summary: 分页查询场景码
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_scene_ex(request, headers, runtime)

    async def pagequery_scene_async(
        self,
        request: bot_models.PagequerySceneRequest,
    ) -> bot_models.PagequerySceneResponse:
        """
        Description: 分页查询场景码
        Summary: 分页查询场景码
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_scene_ex_async(request, headers, runtime)

    def pagequery_scene_ex(
        self,
        request: bot_models.PagequerySceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequerySceneResponse:
        """
        Description: 分页查询场景码
        Summary: 分页查询场景码
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequerySceneResponse(),
            self.do_request('1.0', 'blockchain.bot.scene.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_scene_ex_async(
        self,
        request: bot_models.PagequerySceneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequerySceneResponse:
        """
        Description: 分页查询场景码
        Summary: 分页查询场景码
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequerySceneResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.scene.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_sdk(
        self,
        request: bot_models.PagequerySdkRequest,
    ) -> bot_models.PagequerySdkResponse:
        """
        Description: 分页查询sdk
        Summary: 分页查询sdk
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_sdk_ex(request, headers, runtime)

    async def pagequery_sdk_async(
        self,
        request: bot_models.PagequerySdkRequest,
    ) -> bot_models.PagequerySdkResponse:
        """
        Description: 分页查询sdk
        Summary: 分页查询sdk
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_sdk_ex_async(request, headers, runtime)

    def pagequery_sdk_ex(
        self,
        request: bot_models.PagequerySdkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequerySdkResponse:
        """
        Description: 分页查询sdk
        Summary: 分页查询sdk
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequerySdkResponse(),
            self.do_request('1.0', 'blockchain.bot.sdk.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_sdk_ex_async(
        self,
        request: bot_models.PagequerySdkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequerySdkResponse:
        """
        Description: 分页查询sdk
        Summary: 分页查询sdk
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequerySdkResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.sdk.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_productkey(
        self,
        request: bot_models.PagequeryProductkeyRequest,
    ) -> bot_models.PagequeryProductkeyResponse:
        """
        Description: 分页查询productKey
        Summary: 分页查询productKey
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_productkey_ex(request, headers, runtime)

    async def pagequery_productkey_async(
        self,
        request: bot_models.PagequeryProductkeyRequest,
    ) -> bot_models.PagequeryProductkeyResponse:
        """
        Description: 分页查询productKey
        Summary: 分页查询productKey
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_productkey_ex_async(request, headers, runtime)

    def pagequery_productkey_ex(
        self,
        request: bot_models.PagequeryProductkeyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryProductkeyResponse:
        """
        Description: 分页查询productKey
        Summary: 分页查询productKey
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryProductkeyResponse(),
            self.do_request('1.0', 'blockchain.bot.productkey.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_productkey_ex_async(
        self,
        request: bot_models.PagequeryProductkeyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryProductkeyResponse:
        """
        Description: 分页查询productKey
        Summary: 分页查询productKey
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryProductkeyResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.productkey.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_dataverify_failure(
        self,
        request: bot_models.PagequeryDataverifyFailureRequest,
    ) -> bot_models.PagequeryDataverifyFailureResponse:
        """
        Description: 分页查询校验失败的数据
        Summary: 分页查询校验失败的数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_dataverify_failure_ex(request, headers, runtime)

    async def pagequery_dataverify_failure_async(
        self,
        request: bot_models.PagequeryDataverifyFailureRequest,
    ) -> bot_models.PagequeryDataverifyFailureResponse:
        """
        Description: 分页查询校验失败的数据
        Summary: 分页查询校验失败的数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_dataverify_failure_ex_async(request, headers, runtime)

    def pagequery_dataverify_failure_ex(
        self,
        request: bot_models.PagequeryDataverifyFailureRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryDataverifyFailureResponse:
        """
        Description: 分页查询校验失败的数据
        Summary: 分页查询校验失败的数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryDataverifyFailureResponse(),
            self.do_request('1.0', 'blockchain.bot.dataverify.failure.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_dataverify_failure_ex_async(
        self,
        request: bot_models.PagequeryDataverifyFailureRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryDataverifyFailureResponse:
        """
        Description: 分页查询校验失败的数据
        Summary: 分页查询校验失败的数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryDataverifyFailureResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.dataverify.failure.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def add_alert_strategy(
        self,
        request: bot_models.AddAlertStrategyRequest,
    ) -> bot_models.AddAlertStrategyResponse:
        """
        Description:  新增告警策略
        Summary:  新增告警策略
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.add_alert_strategy_ex(request, headers, runtime)

    async def add_alert_strategy_async(
        self,
        request: bot_models.AddAlertStrategyRequest,
    ) -> bot_models.AddAlertStrategyResponse:
        """
        Description:  新增告警策略
        Summary:  新增告警策略
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.add_alert_strategy_ex_async(request, headers, runtime)

    def add_alert_strategy_ex(
        self,
        request: bot_models.AddAlertStrategyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddAlertStrategyResponse:
        """
        Description:  新增告警策略
        Summary:  新增告警策略
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddAlertStrategyResponse(),
            self.do_request('1.0', 'blockchain.bot.alert.strategy.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def add_alert_strategy_ex_async(
        self,
        request: bot_models.AddAlertStrategyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.AddAlertStrategyResponse:
        """
        Description:  新增告警策略
        Summary:  新增告警策略
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.AddAlertStrategyResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.alert.strategy.add', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_alert_strategy(
        self,
        request: bot_models.UpdateAlertStrategyRequest,
    ) -> bot_models.UpdateAlertStrategyResponse:
        """
        Description: 更新告警策略接口
        Summary: 更新告警策略接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_alert_strategy_ex(request, headers, runtime)

    async def update_alert_strategy_async(
        self,
        request: bot_models.UpdateAlertStrategyRequest,
    ) -> bot_models.UpdateAlertStrategyResponse:
        """
        Description: 更新告警策略接口
        Summary: 更新告警策略接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_alert_strategy_ex_async(request, headers, runtime)

    def update_alert_strategy_ex(
        self,
        request: bot_models.UpdateAlertStrategyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateAlertStrategyResponse:
        """
        Description: 更新告警策略接口
        Summary: 更新告警策略接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateAlertStrategyResponse(),
            self.do_request('1.0', 'blockchain.bot.alert.strategy.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_alert_strategy_ex_async(
        self,
        request: bot_models.UpdateAlertStrategyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateAlertStrategyResponse:
        """
        Description: 更新告警策略接口
        Summary: 更新告警策略接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateAlertStrategyResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.alert.strategy.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_alert_strategy(
        self,
        request: bot_models.PagequeryAlertStrategyRequest,
    ) -> bot_models.PagequeryAlertStrategyResponse:
        """
        Description: 分页查询告警策略接口
        Summary: 分页查询告警策略接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_alert_strategy_ex(request, headers, runtime)

    async def pagequery_alert_strategy_async(
        self,
        request: bot_models.PagequeryAlertStrategyRequest,
    ) -> bot_models.PagequeryAlertStrategyResponse:
        """
        Description: 分页查询告警策略接口
        Summary: 分页查询告警策略接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_alert_strategy_ex_async(request, headers, runtime)

    def pagequery_alert_strategy_ex(
        self,
        request: bot_models.PagequeryAlertStrategyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryAlertStrategyResponse:
        """
        Description: 分页查询告警策略接口
        Summary: 分页查询告警策略接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryAlertStrategyResponse(),
            self.do_request('1.0', 'blockchain.bot.alert.strategy.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_alert_strategy_ex_async(
        self,
        request: bot_models.PagequeryAlertStrategyRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryAlertStrategyResponse:
        """
        Description: 分页查询告警策略接口
        Summary: 分页查询告警策略接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryAlertStrategyResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.alert.strategy.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def sync_label_transferraw(
        self,
        request: bot_models.SyncLabelTransferrawRequest,
    ) -> bot_models.SyncLabelTransferrawResponse:
        """
        Description: 标签流转状态同步（元数据，无签名）
        Summary: 标签流转状态同步（元数据，无签名）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.sync_label_transferraw_ex(request, headers, runtime)

    async def sync_label_transferraw_async(
        self,
        request: bot_models.SyncLabelTransferrawRequest,
    ) -> bot_models.SyncLabelTransferrawResponse:
        """
        Description: 标签流转状态同步（元数据，无签名）
        Summary: 标签流转状态同步（元数据，无签名）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.sync_label_transferraw_ex_async(request, headers, runtime)

    def sync_label_transferraw_ex(
        self,
        request: bot_models.SyncLabelTransferrawRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncLabelTransferrawResponse:
        """
        Description: 标签流转状态同步（元数据，无签名）
        Summary: 标签流转状态同步（元数据，无签名）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncLabelTransferrawResponse(),
            self.do_request('1.0', 'blockchain.bot.label.transferraw.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def sync_label_transferraw_ex_async(
        self,
        request: bot_models.SyncLabelTransferrawRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncLabelTransferrawResponse:
        """
        Description: 标签流转状态同步（元数据，无签名）
        Summary: 标签流转状态同步（元数据，无签名）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncLabelTransferrawResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.label.transferraw.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def send_label_transferrawonasync(
        self,
        request: bot_models.SendLabelTransferrawonasyncRequest,
    ) -> bot_models.SendLabelTransferrawonasyncResponse:
        """
        Description: 上报标签流转的异步接口（元数据，无签名），是 blockchain.bot.label.transferraw.sync的异步接口版本
        Summary: 上报标签流转的异步接口（元数据，无签名）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.send_label_transferrawonasync_ex(request, headers, runtime)

    async def send_label_transferrawonasync_async(
        self,
        request: bot_models.SendLabelTransferrawonasyncRequest,
    ) -> bot_models.SendLabelTransferrawonasyncResponse:
        """
        Description: 上报标签流转的异步接口（元数据，无签名），是 blockchain.bot.label.transferraw.sync的异步接口版本
        Summary: 上报标签流转的异步接口（元数据，无签名）
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.send_label_transferrawonasync_ex_async(request, headers, runtime)

    def send_label_transferrawonasync_ex(
        self,
        request: bot_models.SendLabelTransferrawonasyncRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendLabelTransferrawonasyncResponse:
        """
        Description: 上报标签流转的异步接口（元数据，无签名），是 blockchain.bot.label.transferraw.sync的异步接口版本
        Summary: 上报标签流转的异步接口（元数据，无签名）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendLabelTransferrawonasyncResponse(),
            self.do_request('1.0', 'blockchain.bot.label.transferrawonasync.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def send_label_transferrawonasync_ex_async(
        self,
        request: bot_models.SendLabelTransferrawonasyncRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendLabelTransferrawonasyncResponse:
        """
        Description: 上报标签流转的异步接口（元数据，无签名），是 blockchain.bot.label.transferraw.sync的异步接口版本
        Summary: 上报标签流转的异步接口（元数据，无签名）
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendLabelTransferrawonasyncResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.label.transferrawonasync.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_docked_data(
        self,
        request: bot_models.QueryDockedDataRequest,
    ) -> bot_models.QueryDockedDataResponse:
        """
        Description: 根据接口名和关键key（deviceId等）, 查询验收已对接的数据
        Summary: 查询验收已对接的数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_docked_data_ex(request, headers, runtime)

    async def query_docked_data_async(
        self,
        request: bot_models.QueryDockedDataRequest,
    ) -> bot_models.QueryDockedDataResponse:
        """
        Description: 根据接口名和关键key（deviceId等）, 查询验收已对接的数据
        Summary: 查询验收已对接的数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_docked_data_ex_async(request, headers, runtime)

    def query_docked_data_ex(
        self,
        request: bot_models.QueryDockedDataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDockedDataResponse:
        """
        Description: 根据接口名和关键key（deviceId等）, 查询验收已对接的数据
        Summary: 查询验收已对接的数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDockedDataResponse(),
            self.do_request('1.0', 'blockchain.bot.docked.data.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_docked_data_ex_async(
        self,
        request: bot_models.QueryDockedDataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDockedDataResponse:
        """
        Description: 根据接口名和关键key（deviceId等）, 查询验收已对接的数据
        Summary: 查询验收已对接的数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDockedDataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.docked.data.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_device_relation(
        self,
        request: bot_models.CreateDeviceRelationRequest,
    ) -> bot_models.CreateDeviceRelationResponse:
        """
        Description: 创建实体关联关系
        Summary: 创建实体关联关系
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_device_relation_ex(request, headers, runtime)

    async def create_device_relation_async(
        self,
        request: bot_models.CreateDeviceRelationRequest,
    ) -> bot_models.CreateDeviceRelationResponse:
        """
        Description: 创建实体关联关系
        Summary: 创建实体关联关系
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_device_relation_ex_async(request, headers, runtime)

    def create_device_relation_ex(
        self,
        request: bot_models.CreateDeviceRelationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDeviceRelationResponse:
        """
        Description: 创建实体关联关系
        Summary: 创建实体关联关系
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDeviceRelationResponse(),
            self.do_request('1.0', 'blockchain.bot.device.relation.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_device_relation_ex_async(
        self,
        request: bot_models.CreateDeviceRelationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDeviceRelationResponse:
        """
        Description: 创建实体关联关系
        Summary: 创建实体关联关系
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDeviceRelationResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.relation.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def delete_device_relation(
        self,
        request: bot_models.DeleteDeviceRelationRequest,
    ) -> bot_models.DeleteDeviceRelationResponse:
        """
        Description: 删除实体关联关系
        Summary: 删除实体关联关系
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.delete_device_relation_ex(request, headers, runtime)

    async def delete_device_relation_async(
        self,
        request: bot_models.DeleteDeviceRelationRequest,
    ) -> bot_models.DeleteDeviceRelationResponse:
        """
        Description: 删除实体关联关系
        Summary: 删除实体关联关系
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.delete_device_relation_ex_async(request, headers, runtime)

    def delete_device_relation_ex(
        self,
        request: bot_models.DeleteDeviceRelationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteDeviceRelationResponse:
        """
        Description: 删除实体关联关系
        Summary: 删除实体关联关系
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteDeviceRelationResponse(),
            self.do_request('1.0', 'blockchain.bot.device.relation.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def delete_device_relation_ex_async(
        self,
        request: bot_models.DeleteDeviceRelationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeleteDeviceRelationResponse:
        """
        Description: 删除实体关联关系
        Summary: 删除实体关联关系
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeleteDeviceRelationResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.relation.delete', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_collectot_bychainid(
        self,
        request: bot_models.PushCollectotBychainidRequest,
    ) -> bot_models.PushCollectotBychainidResponse:
        """
        Description: 推送单个设备所产生的设备数据
        Summary: 推送设备数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_collectot_bychainid_ex(request, headers, runtime)

    async def push_collectot_bychainid_async(
        self,
        request: bot_models.PushCollectotBychainidRequest,
    ) -> bot_models.PushCollectotBychainidResponse:
        """
        Description: 推送单个设备所产生的设备数据
        Summary: 推送设备数据
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_collectot_bychainid_ex_async(request, headers, runtime)

    def push_collectot_bychainid_ex(
        self,
        request: bot_models.PushCollectotBychainidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushCollectotBychainidResponse:
        """
        Description: 推送单个设备所产生的设备数据
        Summary: 推送设备数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushCollectotBychainidResponse(),
            self.do_request('1.0', 'blockchain.bot.collectot.bychainid.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_collectot_bychainid_ex_async(
        self,
        request: bot_models.PushCollectotBychainidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PushCollectotBychainidResponse:
        """
        Description: 推送单个设备所产生的设备数据
        Summary: 推送设备数据
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PushCollectotBychainidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.collectot.bychainid.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def notify_pullstrategy_changestatus(
        self,
        request: bot_models.NotifyPullstrategyChangestatusRequest,
    ) -> bot_models.NotifyPullstrategyChangestatusResponse:
        """
        Description: 推送设备状态变更信息
        Summary: 推送设备状态变更信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.notify_pullstrategy_changestatus_ex(request, headers, runtime)

    async def notify_pullstrategy_changestatus_async(
        self,
        request: bot_models.NotifyPullstrategyChangestatusRequest,
    ) -> bot_models.NotifyPullstrategyChangestatusResponse:
        """
        Description: 推送设备状态变更信息
        Summary: 推送设备状态变更信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.notify_pullstrategy_changestatus_ex_async(request, headers, runtime)

    def notify_pullstrategy_changestatus_ex(
        self,
        request: bot_models.NotifyPullstrategyChangestatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.NotifyPullstrategyChangestatusResponse:
        """
        Description: 推送设备状态变更信息
        Summary: 推送设备状态变更信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.NotifyPullstrategyChangestatusResponse(),
            self.do_request('1.0', 'blockchain.bot.pullstrategy.changestatus.notify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def notify_pullstrategy_changestatus_ex_async(
        self,
        request: bot_models.NotifyPullstrategyChangestatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.NotifyPullstrategyChangestatusResponse:
        """
        Description: 推送设备状态变更信息
        Summary: 推送设备状态变更信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.NotifyPullstrategyChangestatusResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.pullstrategy.changestatus.notify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def notify_pullstrategy_chargeorderinfo(
        self,
        request: bot_models.NotifyPullstrategyChargeorderinfoRequest,
    ) -> bot_models.NotifyPullstrategyChargeorderinfoResponse:
        """
        Description: 推送订单信息
        Summary: 推送订单信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.notify_pullstrategy_chargeorderinfo_ex(request, headers, runtime)

    async def notify_pullstrategy_chargeorderinfo_async(
        self,
        request: bot_models.NotifyPullstrategyChargeorderinfoRequest,
    ) -> bot_models.NotifyPullstrategyChargeorderinfoResponse:
        """
        Description: 推送订单信息
        Summary: 推送订单信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.notify_pullstrategy_chargeorderinfo_ex_async(request, headers, runtime)

    def notify_pullstrategy_chargeorderinfo_ex(
        self,
        request: bot_models.NotifyPullstrategyChargeorderinfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.NotifyPullstrategyChargeorderinfoResponse:
        """
        Description: 推送订单信息
        Summary: 推送订单信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.NotifyPullstrategyChargeorderinfoResponse(),
            self.do_request('1.0', 'blockchain.bot.pullstrategy.chargeorderinfo.notify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def notify_pullstrategy_chargeorderinfo_ex_async(
        self,
        request: bot_models.NotifyPullstrategyChargeorderinfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.NotifyPullstrategyChargeorderinfoResponse:
        """
        Description: 推送订单信息
        Summary: 推送订单信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.NotifyPullstrategyChargeorderinfoResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.pullstrategy.chargeorderinfo.notify', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_scflease_eqpinfo(
        self,
        request: bot_models.QueryScfleaseEqpinfoRequest,
    ) -> bot_models.QueryScfleaseEqpinfoResponse:
        """
        Description: 菜鸟设备监控信息获取
        Summary: 菜鸟设备监控信息获取
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_scflease_eqpinfo_ex(request, headers, runtime)

    async def query_scflease_eqpinfo_async(
        self,
        request: bot_models.QueryScfleaseEqpinfoRequest,
    ) -> bot_models.QueryScfleaseEqpinfoResponse:
        """
        Description: 菜鸟设备监控信息获取
        Summary: 菜鸟设备监控信息获取
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_scflease_eqpinfo_ex_async(request, headers, runtime)

    def query_scflease_eqpinfo_ex(
        self,
        request: bot_models.QueryScfleaseEqpinfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryScfleaseEqpinfoResponse:
        """
        Description: 菜鸟设备监控信息获取
        Summary: 菜鸟设备监控信息获取
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryScfleaseEqpinfoResponse(),
            self.do_request('1.0', 'blockchain.bot.scflease.eqpinfo.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_scflease_eqpinfo_ex_async(
        self,
        request: bot_models.QueryScfleaseEqpinfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryScfleaseEqpinfoResponse:
        """
        Description: 菜鸟设备监控信息获取
        Summary: 菜鸟设备监控信息获取
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryScfleaseEqpinfoResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.scflease.eqpinfo.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_customer_entity(
        self,
        request: bot_models.CreateCustomerEntityRequest,
    ) -> bot_models.CreateCustomerEntityResponse:
        """
        Description: 创建自定义的实体数据
        Summary: 创建自定义实体
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_customer_entity_ex(request, headers, runtime)

    async def create_customer_entity_async(
        self,
        request: bot_models.CreateCustomerEntityRequest,
    ) -> bot_models.CreateCustomerEntityResponse:
        """
        Description: 创建自定义的实体数据
        Summary: 创建自定义实体
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_customer_entity_ex_async(request, headers, runtime)

    def create_customer_entity_ex(
        self,
        request: bot_models.CreateCustomerEntityRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateCustomerEntityResponse:
        """
        Description: 创建自定义的实体数据
        Summary: 创建自定义实体
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateCustomerEntityResponse(),
            self.do_request('1.0', 'blockchain.bot.customer.entity.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_customer_entity_ex_async(
        self,
        request: bot_models.CreateCustomerEntityRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateCustomerEntityResponse:
        """
        Description: 创建自定义的实体数据
        Summary: 创建自定义实体
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateCustomerEntityResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.customer.entity.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_customer_entity(
        self,
        request: bot_models.UpdateCustomerEntityRequest,
    ) -> bot_models.UpdateCustomerEntityResponse:
        """
        Description: 更新自定义实体，通过场景码+实体ID来更新 实体内容或实体名称
        Summary: 更新自定义实体
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_customer_entity_ex(request, headers, runtime)

    async def update_customer_entity_async(
        self,
        request: bot_models.UpdateCustomerEntityRequest,
    ) -> bot_models.UpdateCustomerEntityResponse:
        """
        Description: 更新自定义实体，通过场景码+实体ID来更新 实体内容或实体名称
        Summary: 更新自定义实体
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_customer_entity_ex_async(request, headers, runtime)

    def update_customer_entity_ex(
        self,
        request: bot_models.UpdateCustomerEntityRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateCustomerEntityResponse:
        """
        Description: 更新自定义实体，通过场景码+实体ID来更新 实体内容或实体名称
        Summary: 更新自定义实体
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateCustomerEntityResponse(),
            self.do_request('1.0', 'blockchain.bot.customer.entity.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_customer_entity_ex_async(
        self,
        request: bot_models.UpdateCustomerEntityRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateCustomerEntityResponse:
        """
        Description: 更新自定义实体，通过场景码+实体ID来更新 实体内容或实体名称
        Summary: 更新自定义实体
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateCustomerEntityResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.customer.entity.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_thingmodel(
        self,
        request: bot_models.CreateThingmodelRequest,
    ) -> bot_models.CreateThingmodelResponse:
        """
        Description: 为租户创建物模型
        Summary: 为租户创建物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_thingmodel_ex(request, headers, runtime)

    async def create_thingmodel_async(
        self,
        request: bot_models.CreateThingmodelRequest,
    ) -> bot_models.CreateThingmodelResponse:
        """
        Description: 为租户创建物模型
        Summary: 为租户创建物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_thingmodel_ex_async(request, headers, runtime)

    def create_thingmodel_ex(
        self,
        request: bot_models.CreateThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateThingmodelResponse:
        """
        Description: 为租户创建物模型
        Summary: 为租户创建物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateThingmodelResponse(),
            self.do_request('1.0', 'blockchain.bot.thingmodel.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_thingmodel_ex_async(
        self,
        request: bot_models.CreateThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateThingmodelResponse:
        """
        Description: 为租户创建物模型
        Summary: 为租户创建物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateThingmodelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingmodel.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_thingmodel(
        self,
        request: bot_models.QueryThingmodelRequest,
    ) -> bot_models.QueryThingmodelResponse:
        """
        Description: 查询租户的物模型
        Summary: 查询租户的物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_thingmodel_ex(request, headers, runtime)

    async def query_thingmodel_async(
        self,
        request: bot_models.QueryThingmodelRequest,
    ) -> bot_models.QueryThingmodelResponse:
        """
        Description: 查询租户的物模型
        Summary: 查询租户的物模型
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_thingmodel_ex_async(request, headers, runtime)

    def query_thingmodel_ex(
        self,
        request: bot_models.QueryThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryThingmodelResponse:
        """
        Description: 查询租户的物模型
        Summary: 查询租户的物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryThingmodelResponse(),
            self.do_request('1.0', 'blockchain.bot.thingmodel.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_thingmodel_ex_async(
        self,
        request: bot_models.QueryThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryThingmodelResponse:
        """
        Description: 查询租户的物模型
        Summary: 查询租户的物模型
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryThingmodelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingmodel.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_distributedevice_bydevicemul(
        self,
        request: bot_models.CreateDistributedeviceBydevicemulRequest,
    ) -> bot_models.CreateDistributedeviceBydevicemulResponse:
        """
        Description: 通过设备异步批量发行设备
        Summary: 通过设备异步批量发行设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_distributedevice_bydevicemul_ex(request, headers, runtime)

    async def create_distributedevice_bydevicemul_async(
        self,
        request: bot_models.CreateDistributedeviceBydevicemulRequest,
    ) -> bot_models.CreateDistributedeviceBydevicemulResponse:
        """
        Description: 通过设备异步批量发行设备
        Summary: 通过设备异步批量发行设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_distributedevice_bydevicemul_ex_async(request, headers, runtime)

    def create_distributedevice_bydevicemul_ex(
        self,
        request: bot_models.CreateDistributedeviceBydevicemulRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceBydevicemulResponse:
        """
        Description: 通过设备异步批量发行设备
        Summary: 通过设备异步批量发行设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceBydevicemulResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.bydevicemul.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_distributedevice_bydevicemul_ex_async(
        self,
        request: bot_models.CreateDistributedeviceBydevicemulRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceBydevicemulResponse:
        """
        Description: 通过设备异步批量发行设备
        Summary: 通过设备异步批量发行设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceBydevicemulResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.bydevicemul.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_distributedevice_bydeviceidmul(
        self,
        request: bot_models.CreateDistributedeviceBydeviceidmulRequest,
    ) -> bot_models.CreateDistributedeviceBydeviceidmulResponse:
        """
        Description: 通过设备ID异步批量发行设备
        Summary: 通过设备ID异步批量发行设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_distributedevice_bydeviceidmul_ex(request, headers, runtime)

    async def create_distributedevice_bydeviceidmul_async(
        self,
        request: bot_models.CreateDistributedeviceBydeviceidmulRequest,
    ) -> bot_models.CreateDistributedeviceBydeviceidmulResponse:
        """
        Description: 通过设备ID异步批量发行设备
        Summary: 通过设备ID异步批量发行设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_distributedevice_bydeviceidmul_ex_async(request, headers, runtime)

    def create_distributedevice_bydeviceidmul_ex(
        self,
        request: bot_models.CreateDistributedeviceBydeviceidmulRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceBydeviceidmulResponse:
        """
        Description: 通过设备ID异步批量发行设备
        Summary: 通过设备ID异步批量发行设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceBydeviceidmulResponse(),
            self.do_request('1.0', 'blockchain.bot.distributedevice.bydeviceidmul.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_distributedevice_bydeviceidmul_ex_async(
        self,
        request: bot_models.CreateDistributedeviceBydeviceidmulRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateDistributedeviceBydeviceidmulResponse:
        """
        Description: 通过设备ID异步批量发行设备
        Summary: 通过设备ID异步批量发行设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateDistributedeviceBydeviceidmulResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.distributedevice.bydeviceidmul.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def bind_entityrelation(
        self,
        request: bot_models.BindEntityrelationRequest,
    ) -> bot_models.BindEntityrelationResponse:
        """
        Description: 绑定实体关系
        Summary: 绑定实体关系
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.bind_entityrelation_ex(request, headers, runtime)

    async def bind_entityrelation_async(
        self,
        request: bot_models.BindEntityrelationRequest,
    ) -> bot_models.BindEntityrelationResponse:
        """
        Description: 绑定实体关系
        Summary: 绑定实体关系
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.bind_entityrelation_ex_async(request, headers, runtime)

    def bind_entityrelation_ex(
        self,
        request: bot_models.BindEntityrelationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.BindEntityrelationResponse:
        """
        Description: 绑定实体关系
        Summary: 绑定实体关系
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.BindEntityrelationResponse(),
            self.do_request('1.0', 'blockchain.bot.entityrelation.bind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def bind_entityrelation_ex_async(
        self,
        request: bot_models.BindEntityrelationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.BindEntityrelationResponse:
        """
        Description: 绑定实体关系
        Summary: 绑定实体关系
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.BindEntityrelationResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.entityrelation.bind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def unbind_entityrelation(
        self,
        request: bot_models.UnbindEntityrelationRequest,
    ) -> bot_models.UnbindEntityrelationResponse:
        """
        Description: 批量解绑实体关系
        Summary: 批量解绑实体关系
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.unbind_entityrelation_ex(request, headers, runtime)

    async def unbind_entityrelation_async(
        self,
        request: bot_models.UnbindEntityrelationRequest,
    ) -> bot_models.UnbindEntityrelationResponse:
        """
        Description: 批量解绑实体关系
        Summary: 批量解绑实体关系
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.unbind_entityrelation_ex_async(request, headers, runtime)

    def unbind_entityrelation_ex(
        self,
        request: bot_models.UnbindEntityrelationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UnbindEntityrelationResponse:
        """
        Description: 批量解绑实体关系
        Summary: 批量解绑实体关系
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UnbindEntityrelationResponse(),
            self.do_request('1.0', 'blockchain.bot.entityrelation.unbind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def unbind_entityrelation_ex_async(
        self,
        request: bot_models.UnbindEntityrelationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UnbindEntityrelationResponse:
        """
        Description: 批量解绑实体关系
        Summary: 批量解绑实体关系
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UnbindEntityrelationResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.entityrelation.unbind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def detail_thingmodel_device(
        self,
        request: bot_models.DetailThingmodelDeviceRequest,
    ) -> bot_models.DetailThingmodelDeviceResponse:
        """
        Description: 查询物模型设备详情
        Summary: 查询物模型设备详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.detail_thingmodel_device_ex(request, headers, runtime)

    async def detail_thingmodel_device_async(
        self,
        request: bot_models.DetailThingmodelDeviceRequest,
    ) -> bot_models.DetailThingmodelDeviceResponse:
        """
        Description: 查询物模型设备详情
        Summary: 查询物模型设备详情
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.detail_thingmodel_device_ex_async(request, headers, runtime)

    def detail_thingmodel_device_ex(
        self,
        request: bot_models.DetailThingmodelDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DetailThingmodelDeviceResponse:
        """
        Description: 查询物模型设备详情
        Summary: 查询物模型设备详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DetailThingmodelDeviceResponse(),
            self.do_request('1.0', 'blockchain.bot.thingmodel.device.detail', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def detail_thingmodel_device_ex_async(
        self,
        request: bot_models.DetailThingmodelDeviceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DetailThingmodelDeviceResponse:
        """
        Description: 查询物模型设备详情
        Summary: 查询物模型设备详情
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DetailThingmodelDeviceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingmodel.device.detail', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_collector_uploadfileurl(
        self,
        request: bot_models.CreateCollectorUploadfileurlRequest,
    ) -> bot_models.CreateCollectorUploadfileurlResponse:
        """
        Description: 通过CSV文件上报数据时，需要先通过这个接口获取上报地址URL
        Summary: 创建上传文件URL
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_collector_uploadfileurl_ex(request, headers, runtime)

    async def create_collector_uploadfileurl_async(
        self,
        request: bot_models.CreateCollectorUploadfileurlRequest,
    ) -> bot_models.CreateCollectorUploadfileurlResponse:
        """
        Description: 通过CSV文件上报数据时，需要先通过这个接口获取上报地址URL
        Summary: 创建上传文件URL
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_collector_uploadfileurl_ex_async(request, headers, runtime)

    def create_collector_uploadfileurl_ex(
        self,
        request: bot_models.CreateCollectorUploadfileurlRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateCollectorUploadfileurlResponse:
        """
        Description: 通过CSV文件上报数据时，需要先通过这个接口获取上报地址URL
        Summary: 创建上传文件URL
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateCollectorUploadfileurlResponse(),
            self.do_request('1.0', 'blockchain.bot.collector.uploadfileurl.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_collector_uploadfileurl_ex_async(
        self,
        request: bot_models.CreateCollectorUploadfileurlRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateCollectorUploadfileurlResponse:
        """
        Description: 通过CSV文件上报数据时，需要先通过这个接口获取上报地址URL
        Summary: 创建上传文件URL
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateCollectorUploadfileurlResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.collector.uploadfileurl.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def confirm_collector_uploadfile(
        self,
        request: bot_models.ConfirmCollectorUploadfileRequest,
    ) -> bot_models.ConfirmCollectorUploadfileResponse:
        """
        Description: 通过文件上报数据流程，先获取上报文件URL，然后向目标URL中上传文件，最后调用此接口进行确认
        Summary: 通过文件上报数据，上传完毕后确认
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.confirm_collector_uploadfile_ex(request, headers, runtime)

    async def confirm_collector_uploadfile_async(
        self,
        request: bot_models.ConfirmCollectorUploadfileRequest,
    ) -> bot_models.ConfirmCollectorUploadfileResponse:
        """
        Description: 通过文件上报数据流程，先获取上报文件URL，然后向目标URL中上传文件，最后调用此接口进行确认
        Summary: 通过文件上报数据，上传完毕后确认
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.confirm_collector_uploadfile_ex_async(request, headers, runtime)

    def confirm_collector_uploadfile_ex(
        self,
        request: bot_models.ConfirmCollectorUploadfileRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ConfirmCollectorUploadfileResponse:
        """
        Description: 通过文件上报数据流程，先获取上报文件URL，然后向目标URL中上传文件，最后调用此接口进行确认
        Summary: 通过文件上报数据，上传完毕后确认
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ConfirmCollectorUploadfileResponse(),
            self.do_request('1.0', 'blockchain.bot.collector.uploadfile.confirm', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def confirm_collector_uploadfile_ex_async(
        self,
        request: bot_models.ConfirmCollectorUploadfileRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ConfirmCollectorUploadfileResponse:
        """
        Description: 通过文件上报数据流程，先获取上报文件URL，然后向目标URL中上传文件，最后调用此接口进行确认
        Summary: 通过文件上报数据，上传完毕后确认
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ConfirmCollectorUploadfileResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.collector.uploadfile.confirm', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_thingmodel_event(
        self,
        request: bot_models.CreateThingmodelEventRequest,
    ) -> bot_models.CreateThingmodelEventResponse:
        """
        Description: 创建物模型事件
        Summary: 创建物模型事件
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_thingmodel_event_ex(request, headers, runtime)

    async def create_thingmodel_event_async(
        self,
        request: bot_models.CreateThingmodelEventRequest,
    ) -> bot_models.CreateThingmodelEventResponse:
        """
        Description: 创建物模型事件
        Summary: 创建物模型事件
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_thingmodel_event_ex_async(request, headers, runtime)

    def create_thingmodel_event_ex(
        self,
        request: bot_models.CreateThingmodelEventRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateThingmodelEventResponse:
        """
        Description: 创建物模型事件
        Summary: 创建物模型事件
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateThingmodelEventResponse(),
            self.do_request('1.0', 'blockchain.bot.thingmodel.event.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_thingmodel_event_ex_async(
        self,
        request: bot_models.CreateThingmodelEventRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateThingmodelEventResponse:
        """
        Description: 创建物模型事件
        Summary: 创建物模型事件
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateThingmodelEventResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingmodel.event.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_thingmodel_event(
        self,
        request: bot_models.QueryThingmodelEventRequest,
    ) -> bot_models.QueryThingmodelEventResponse:
        """
        Description: 查询物模型事件
        Summary: 查询物模型事件
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_thingmodel_event_ex(request, headers, runtime)

    async def query_thingmodel_event_async(
        self,
        request: bot_models.QueryThingmodelEventRequest,
    ) -> bot_models.QueryThingmodelEventResponse:
        """
        Description: 查询物模型事件
        Summary: 查询物模型事件
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_thingmodel_event_ex_async(request, headers, runtime)

    def query_thingmodel_event_ex(
        self,
        request: bot_models.QueryThingmodelEventRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryThingmodelEventResponse:
        """
        Description: 查询物模型事件
        Summary: 查询物模型事件
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryThingmodelEventResponse(),
            self.do_request('1.0', 'blockchain.bot.thingmodel.event.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_thingmodel_event_ex_async(
        self,
        request: bot_models.QueryThingmodelEventRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryThingmodelEventResponse:
        """
        Description: 查询物模型事件
        Summary: 查询物模型事件
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryThingmodelEventResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingmodel.event.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_entityrelation_jtdevicebycar(
        self,
        request: bot_models.QueryEntityrelationJtdevicebycarRequest,
    ) -> bot_models.QueryEntityrelationJtdevicebycarResponse:
        """
        Description: 通过车辆车牌的颜色+号码+场景码，查询关联的部标设备对应的IoT可信平台唯一ID
        Summary: 车辆关联的部标设备列表查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_entityrelation_jtdevicebycar_ex(request, headers, runtime)

    async def query_entityrelation_jtdevicebycar_async(
        self,
        request: bot_models.QueryEntityrelationJtdevicebycarRequest,
    ) -> bot_models.QueryEntityrelationJtdevicebycarResponse:
        """
        Description: 通过车辆车牌的颜色+号码+场景码，查询关联的部标设备对应的IoT可信平台唯一ID
        Summary: 车辆关联的部标设备列表查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_entityrelation_jtdevicebycar_ex_async(request, headers, runtime)

    def query_entityrelation_jtdevicebycar_ex(
        self,
        request: bot_models.QueryEntityrelationJtdevicebycarRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryEntityrelationJtdevicebycarResponse:
        """
        Description: 通过车辆车牌的颜色+号码+场景码，查询关联的部标设备对应的IoT可信平台唯一ID
        Summary: 车辆关联的部标设备列表查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryEntityrelationJtdevicebycarResponse(),
            self.do_request('1.0', 'blockchain.bot.entityrelation.jtdevicebycar.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_entityrelation_jtdevicebycar_ex_async(
        self,
        request: bot_models.QueryEntityrelationJtdevicebycarRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryEntityrelationJtdevicebycarResponse:
        """
        Description: 通过车辆车牌的颜色+号码+场景码，查询关联的部标设备对应的IoT可信平台唯一ID
        Summary: 车辆关联的部标设备列表查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryEntityrelationJtdevicebycarResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.entityrelation.jtdevicebycar.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_collector_jtflux(
        self,
        request: bot_models.QueryCollectorJtfluxRequest,
    ) -> bot_models.QueryCollectorJtfluxResponse:
        """
        Description: 部标设备位置/轨迹/异常数据查询
        Summary: 部标设备位置/轨迹/异常数据查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_collector_jtflux_ex(request, headers, runtime)

    async def query_collector_jtflux_async(
        self,
        request: bot_models.QueryCollectorJtfluxRequest,
    ) -> bot_models.QueryCollectorJtfluxResponse:
        """
        Description: 部标设备位置/轨迹/异常数据查询
        Summary: 部标设备位置/轨迹/异常数据查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_collector_jtflux_ex_async(request, headers, runtime)

    def query_collector_jtflux_ex(
        self,
        request: bot_models.QueryCollectorJtfluxRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryCollectorJtfluxResponse:
        """
        Description: 部标设备位置/轨迹/异常数据查询
        Summary: 部标设备位置/轨迹/异常数据查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryCollectorJtfluxResponse(),
            self.do_request('1.0', 'blockchain.bot.collector.jtflux.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_collector_jtflux_ex_async(
        self,
        request: bot_models.QueryCollectorJtfluxRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryCollectorJtfluxResponse:
        """
        Description: 部标设备位置/轨迹/异常数据查询
        Summary: 部标设备位置/轨迹/异常数据查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryCollectorJtfluxResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.collector.jtflux.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_collector_jtmedia(
        self,
        request: bot_models.QueryCollectorJtmediaRequest,
    ) -> bot_models.QueryCollectorJtmediaResponse:
        """
        Description: 通过异常事件ID查询部标多媒体文件地址
        Summary: 通过异常事件ID查询部标多媒体文件地址
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_collector_jtmedia_ex(request, headers, runtime)

    async def query_collector_jtmedia_async(
        self,
        request: bot_models.QueryCollectorJtmediaRequest,
    ) -> bot_models.QueryCollectorJtmediaResponse:
        """
        Description: 通过异常事件ID查询部标多媒体文件地址
        Summary: 通过异常事件ID查询部标多媒体文件地址
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_collector_jtmedia_ex_async(request, headers, runtime)

    def query_collector_jtmedia_ex(
        self,
        request: bot_models.QueryCollectorJtmediaRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryCollectorJtmediaResponse:
        """
        Description: 通过异常事件ID查询部标多媒体文件地址
        Summary: 通过异常事件ID查询部标多媒体文件地址
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryCollectorJtmediaResponse(),
            self.do_request('1.0', 'blockchain.bot.collector.jtmedia.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_collector_jtmedia_ex_async(
        self,
        request: bot_models.QueryCollectorJtmediaRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryCollectorJtmediaResponse:
        """
        Description: 通过异常事件ID查询部标多媒体文件地址
        Summary: 通过异常事件ID查询部标多媒体文件地址
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryCollectorJtmediaResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.collector.jtmedia.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_onlinepressuretest(
        self,
        request: bot_models.QueryOnlinepressuretestRequest,
    ) -> bot_models.QueryOnlinepressuretestResponse:
        """
        Description: 查询产线压测任务
        Summary: 查询项目关联的产线压测任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_onlinepressuretest_ex(request, headers, runtime)

    async def query_onlinepressuretest_async(
        self,
        request: bot_models.QueryOnlinepressuretestRequest,
    ) -> bot_models.QueryOnlinepressuretestResponse:
        """
        Description: 查询产线压测任务
        Summary: 查询项目关联的产线压测任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_onlinepressuretest_ex_async(request, headers, runtime)

    def query_onlinepressuretest_ex(
        self,
        request: bot_models.QueryOnlinepressuretestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryOnlinepressuretestResponse:
        """
        Description: 查询产线压测任务
        Summary: 查询项目关联的产线压测任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryOnlinepressuretestResponse(),
            self.do_request('1.0', 'blockchain.bot.onlinepressuretest.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_onlinepressuretest_ex_async(
        self,
        request: bot_models.QueryOnlinepressuretestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryOnlinepressuretestResponse:
        """
        Description: 查询产线压测任务
        Summary: 查询项目关联的产线压测任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryOnlinepressuretestResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.onlinepressuretest.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_onlinepressuretest(
        self,
        request: bot_models.CreateOnlinepressuretestRequest,
    ) -> bot_models.CreateOnlinepressuretestResponse:
        """
        Description:  【自主联调平台】创建产线压测任务
        Summary:  【自主联调平台】创建产线压测任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_onlinepressuretest_ex(request, headers, runtime)

    async def create_onlinepressuretest_async(
        self,
        request: bot_models.CreateOnlinepressuretestRequest,
    ) -> bot_models.CreateOnlinepressuretestResponse:
        """
        Description:  【自主联调平台】创建产线压测任务
        Summary:  【自主联调平台】创建产线压测任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_onlinepressuretest_ex_async(request, headers, runtime)

    def create_onlinepressuretest_ex(
        self,
        request: bot_models.CreateOnlinepressuretestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateOnlinepressuretestResponse:
        """
        Description:  【自主联调平台】创建产线压测任务
        Summary:  【自主联调平台】创建产线压测任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateOnlinepressuretestResponse(),
            self.do_request('1.0', 'blockchain.bot.onlinepressuretest.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_onlinepressuretest_ex_async(
        self,
        request: bot_models.CreateOnlinepressuretestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateOnlinepressuretestResponse:
        """
        Description:  【自主联调平台】创建产线压测任务
        Summary:  【自主联调平台】创建产线压测任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateOnlinepressuretestResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.onlinepressuretest.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_onlinepressuretest_customerreport(
        self,
        request: bot_models.UpdateOnlinepressuretestCustomerreportRequest,
    ) -> bot_models.UpdateOnlinepressuretestCustomerreportResponse:
        """
        Description: 更新客户侧的压测报告
        Summary: 更新客户侧的压测报告
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_onlinepressuretest_customerreport_ex(request, headers, runtime)

    async def update_onlinepressuretest_customerreport_async(
        self,
        request: bot_models.UpdateOnlinepressuretestCustomerreportRequest,
    ) -> bot_models.UpdateOnlinepressuretestCustomerreportResponse:
        """
        Description: 更新客户侧的压测报告
        Summary: 更新客户侧的压测报告
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_onlinepressuretest_customerreport_ex_async(request, headers, runtime)

    def update_onlinepressuretest_customerreport_ex(
        self,
        request: bot_models.UpdateOnlinepressuretestCustomerreportRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateOnlinepressuretestCustomerreportResponse:
        """
        Description: 更新客户侧的压测报告
        Summary: 更新客户侧的压测报告
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateOnlinepressuretestCustomerreportResponse(),
            self.do_request('1.0', 'blockchain.bot.onlinepressuretest.customerreport.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_onlinepressuretest_customerreport_ex_async(
        self,
        request: bot_models.UpdateOnlinepressuretestCustomerreportRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateOnlinepressuretestCustomerreportResponse:
        """
        Description: 更新客户侧的压测报告
        Summary: 更新客户侧的压测报告
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateOnlinepressuretestCustomerreportResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.onlinepressuretest.customerreport.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_thingmodelevent_bycustomertenant(
        self,
        request: bot_models.QueryThingmodeleventBycustomertenantRequest,
    ) -> bot_models.QueryThingmodeleventBycustomertenantResponse:
        """
        Description: 查询客户的物模型事件
        Summary: 查询客户的物模型事件列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_thingmodelevent_bycustomertenant_ex(request, headers, runtime)

    async def query_thingmodelevent_bycustomertenant_async(
        self,
        request: bot_models.QueryThingmodeleventBycustomertenantRequest,
    ) -> bot_models.QueryThingmodeleventBycustomertenantResponse:
        """
        Description: 查询客户的物模型事件
        Summary: 查询客户的物模型事件列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_thingmodelevent_bycustomertenant_ex_async(request, headers, runtime)

    def query_thingmodelevent_bycustomertenant_ex(
        self,
        request: bot_models.QueryThingmodeleventBycustomertenantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryThingmodeleventBycustomertenantResponse:
        """
        Description: 查询客户的物模型事件
        Summary: 查询客户的物模型事件列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryThingmodeleventBycustomertenantResponse(),
            self.do_request('1.0', 'blockchain.bot.thingmodelevent.bycustomertenant.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_thingmodelevent_bycustomertenant_ex_async(
        self,
        request: bot_models.QueryThingmodeleventBycustomertenantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryThingmodeleventBycustomertenantResponse:
        """
        Description: 查询客户的物模型事件
        Summary: 查询客户的物模型事件列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryThingmodeleventBycustomertenantResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingmodelevent.bycustomertenant.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def deploy_thingudf(
        self,
        request: bot_models.DeployThingudfRequest,
    ) -> bot_models.DeployThingudfResponse:
        """
        Description: 从联调环境部署物模型UDF到生产环境
        Summary: 从联调环境部署物模型UDF到生产环境
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.deploy_thingudf_ex(request, headers, runtime)

    async def deploy_thingudf_async(
        self,
        request: bot_models.DeployThingudfRequest,
    ) -> bot_models.DeployThingudfResponse:
        """
        Description: 从联调环境部署物模型UDF到生产环境
        Summary: 从联调环境部署物模型UDF到生产环境
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.deploy_thingudf_ex_async(request, headers, runtime)

    def deploy_thingudf_ex(
        self,
        request: bot_models.DeployThingudfRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeployThingudfResponse:
        """
        Description: 从联调环境部署物模型UDF到生产环境
        Summary: 从联调环境部署物模型UDF到生产环境
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeployThingudfResponse(),
            self.do_request('1.0', 'blockchain.bot.thingudf.deploy', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def deploy_thingudf_ex_async(
        self,
        request: bot_models.DeployThingudfRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.DeployThingudfResponse:
        """
        Description: 从联调环境部署物模型UDF到生产环境
        Summary: 从联调环境部署物模型UDF到生产环境
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.DeployThingudfResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingudf.deploy', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def pagequery_ebike_operationlog(
        self,
        request: bot_models.PagequeryEbikeOperationlogRequest,
    ) -> bot_models.PagequeryEbikeOperationlogResponse:
        """
        Description: 分页查询二轮车操作日志
        Summary: 分页查询二轮车操作日志
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.pagequery_ebike_operationlog_ex(request, headers, runtime)

    async def pagequery_ebike_operationlog_async(
        self,
        request: bot_models.PagequeryEbikeOperationlogRequest,
    ) -> bot_models.PagequeryEbikeOperationlogResponse:
        """
        Description: 分页查询二轮车操作日志
        Summary: 分页查询二轮车操作日志
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.pagequery_ebike_operationlog_ex_async(request, headers, runtime)

    def pagequery_ebike_operationlog_ex(
        self,
        request: bot_models.PagequeryEbikeOperationlogRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryEbikeOperationlogResponse:
        """
        Description: 分页查询二轮车操作日志
        Summary: 分页查询二轮车操作日志
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryEbikeOperationlogResponse(),
            self.do_request('1.0', 'blockchain.bot.ebike.operationlog.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def pagequery_ebike_operationlog_ex_async(
        self,
        request: bot_models.PagequeryEbikeOperationlogRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.PagequeryEbikeOperationlogResponse:
        """
        Description: 分页查询二轮车操作日志
        Summary: 分页查询二轮车操作日志
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.PagequeryEbikeOperationlogResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.ebike.operationlog.pagequery', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_customerentity_service(
        self,
        request: bot_models.QueryCustomerentityServiceRequest,
    ) -> bot_models.QueryCustomerentityServiceResponse:
        """
        Description: 客户实体拓展功能查询
        Summary: 客户实体拓展功能查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_customerentity_service_ex(request, headers, runtime)

    async def query_customerentity_service_async(
        self,
        request: bot_models.QueryCustomerentityServiceRequest,
    ) -> bot_models.QueryCustomerentityServiceResponse:
        """
        Description: 客户实体拓展功能查询
        Summary: 客户实体拓展功能查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_customerentity_service_ex_async(request, headers, runtime)

    def query_customerentity_service_ex(
        self,
        request: bot_models.QueryCustomerentityServiceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryCustomerentityServiceResponse:
        """
        Description: 客户实体拓展功能查询
        Summary: 客户实体拓展功能查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryCustomerentityServiceResponse(),
            self.do_request('1.0', 'blockchain.bot.customerentity.service.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_customerentity_service_ex_async(
        self,
        request: bot_models.QueryCustomerentityServiceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryCustomerentityServiceResponse:
        """
        Description: 客户实体拓展功能查询
        Summary: 客户实体拓展功能查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryCustomerentityServiceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.customerentity.service.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def apply_techintegration_skuship(
        self,
        request: bot_models.ApplyTechintegrationSkushipRequest,
    ) -> bot_models.ApplyTechintegrationSkushipResponse:
        """
        Description: 支付芯证书申请
        Summary: 支付芯证书申请
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.apply_techintegration_skuship_ex(request, headers, runtime)

    async def apply_techintegration_skuship_async(
        self,
        request: bot_models.ApplyTechintegrationSkushipRequest,
    ) -> bot_models.ApplyTechintegrationSkushipResponse:
        """
        Description: 支付芯证书申请
        Summary: 支付芯证书申请
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.apply_techintegration_skuship_ex_async(request, headers, runtime)

    def apply_techintegration_skuship_ex(
        self,
        request: bot_models.ApplyTechintegrationSkushipRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ApplyTechintegrationSkushipResponse:
        """
        Description: 支付芯证书申请
        Summary: 支付芯证书申请
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ApplyTechintegrationSkushipResponse(),
            self.do_request('1.0', 'blockchain.bot.techintegration.skuship.apply', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def apply_techintegration_skuship_ex_async(
        self,
        request: bot_models.ApplyTechintegrationSkushipRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ApplyTechintegrationSkushipResponse:
        """
        Description: 支付芯证书申请
        Summary: 支付芯证书申请
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ApplyTechintegrationSkushipResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.techintegration.skuship.apply', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def apply_techintegration_skushipbyuid(
        self,
        request: bot_models.ApplyTechintegrationSkushipbyuidRequest,
    ) -> bot_models.ApplyTechintegrationSkushipbyuidResponse:
        """
        Description: 支付芯证书申请接口，适用于唯一编码软件接入形式
        Summary: 支付芯证书申请接口，唯一编码软件接入形式
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.apply_techintegration_skushipbyuid_ex(request, headers, runtime)

    async def apply_techintegration_skushipbyuid_async(
        self,
        request: bot_models.ApplyTechintegrationSkushipbyuidRequest,
    ) -> bot_models.ApplyTechintegrationSkushipbyuidResponse:
        """
        Description: 支付芯证书申请接口，适用于唯一编码软件接入形式
        Summary: 支付芯证书申请接口，唯一编码软件接入形式
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.apply_techintegration_skushipbyuid_ex_async(request, headers, runtime)

    def apply_techintegration_skushipbyuid_ex(
        self,
        request: bot_models.ApplyTechintegrationSkushipbyuidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ApplyTechintegrationSkushipbyuidResponse:
        """
        Description: 支付芯证书申请接口，适用于唯一编码软件接入形式
        Summary: 支付芯证书申请接口，唯一编码软件接入形式
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ApplyTechintegrationSkushipbyuidResponse(),
            self.do_request('1.0', 'blockchain.bot.techintegration.skushipbyuid.apply', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def apply_techintegration_skushipbyuid_ex_async(
        self,
        request: bot_models.ApplyTechintegrationSkushipbyuidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ApplyTechintegrationSkushipbyuidResponse:
        """
        Description: 支付芯证书申请接口，适用于唯一编码软件接入形式
        Summary: 支付芯证书申请接口，唯一编码软件接入形式
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ApplyTechintegrationSkushipbyuidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.techintegration.skushipbyuid.apply', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_onlinepressuretest_data(
        self,
        request: bot_models.QueryOnlinepressuretestDataRequest,
    ) -> bot_models.QueryOnlinepressuretestDataResponse:
        """
        Description: 查询压测任务所关联的实体的最新上链数据列表
        Summary: 查询压测任务的上链数据列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_onlinepressuretest_data_ex(request, headers, runtime)

    async def query_onlinepressuretest_data_async(
        self,
        request: bot_models.QueryOnlinepressuretestDataRequest,
    ) -> bot_models.QueryOnlinepressuretestDataResponse:
        """
        Description: 查询压测任务所关联的实体的最新上链数据列表
        Summary: 查询压测任务的上链数据列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_onlinepressuretest_data_ex_async(request, headers, runtime)

    def query_onlinepressuretest_data_ex(
        self,
        request: bot_models.QueryOnlinepressuretestDataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryOnlinepressuretestDataResponse:
        """
        Description: 查询压测任务所关联的实体的最新上链数据列表
        Summary: 查询压测任务的上链数据列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryOnlinepressuretestDataResponse(),
            self.do_request('1.0', 'blockchain.bot.onlinepressuretest.data.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_onlinepressuretest_data_ex_async(
        self,
        request: bot_models.QueryOnlinepressuretestDataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryOnlinepressuretestDataResponse:
        """
        Description: 查询压测任务所关联的实体的最新上链数据列表
        Summary: 查询压测任务的上链数据列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryOnlinepressuretestDataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.onlinepressuretest.data.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_thing_service(
        self,
        request: bot_models.ExecThingServiceRequest,
    ) -> bot_models.ExecThingServiceResponse:
        """
        Description: 物模型服务调用
        Summary: 物模型服务调用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_thing_service_ex(request, headers, runtime)

    async def exec_thing_service_async(
        self,
        request: bot_models.ExecThingServiceRequest,
    ) -> bot_models.ExecThingServiceResponse:
        """
        Description: 物模型服务调用
        Summary: 物模型服务调用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_thing_service_ex_async(request, headers, runtime)

    def exec_thing_service_ex(
        self,
        request: bot_models.ExecThingServiceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecThingServiceResponse:
        """
        Description: 物模型服务调用
        Summary: 物模型服务调用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecThingServiceResponse(),
            self.do_request('1.0', 'blockchain.bot.thing.service.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_thing_service_ex_async(
        self,
        request: bot_models.ExecThingServiceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecThingServiceResponse:
        """
        Description: 物模型服务调用
        Summary: 物模型服务调用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecThingServiceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thing.service.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def callback_thing_servicebyevent(
        self,
        request: bot_models.CallbackThingServicebyeventRequest,
    ) -> bot_models.CallbackThingServicebyeventResponse:
        """
        Description: 物模型服务回复接口，通过场景码、数据模型ID等作为回复标识
        Summary: 物模型服务回复接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.callback_thing_servicebyevent_ex(request, headers, runtime)

    async def callback_thing_servicebyevent_async(
        self,
        request: bot_models.CallbackThingServicebyeventRequest,
    ) -> bot_models.CallbackThingServicebyeventResponse:
        """
        Description: 物模型服务回复接口，通过场景码、数据模型ID等作为回复标识
        Summary: 物模型服务回复接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.callback_thing_servicebyevent_ex_async(request, headers, runtime)

    def callback_thing_servicebyevent_ex(
        self,
        request: bot_models.CallbackThingServicebyeventRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CallbackThingServicebyeventResponse:
        """
        Description: 物模型服务回复接口，通过场景码、数据模型ID等作为回复标识
        Summary: 物模型服务回复接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CallbackThingServicebyeventResponse(),
            self.do_request('1.0', 'blockchain.bot.thing.servicebyevent.callback', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def callback_thing_servicebyevent_ex_async(
        self,
        request: bot_models.CallbackThingServicebyeventRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CallbackThingServicebyeventResponse:
        """
        Description: 物模型服务回复接口，通过场景码、数据模型ID等作为回复标识
        Summary: 物模型服务回复接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CallbackThingServicebyeventResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thing.servicebyevent.callback', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_techintegration_skugrantwhitelist(
        self,
        request: bot_models.ImportTechintegrationSkugrantwhitelistRequest,
    ) -> bot_models.ImportTechintegrationSkugrantwhitelistResponse:
        """
        Description: 添加SKU授权白名单
        Summary: 添加SKU授权白名单
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_techintegration_skugrantwhitelist_ex(request, headers, runtime)

    async def import_techintegration_skugrantwhitelist_async(
        self,
        request: bot_models.ImportTechintegrationSkugrantwhitelistRequest,
    ) -> bot_models.ImportTechintegrationSkugrantwhitelistResponse:
        """
        Description: 添加SKU授权白名单
        Summary: 添加SKU授权白名单
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_techintegration_skugrantwhitelist_ex_async(request, headers, runtime)

    def import_techintegration_skugrantwhitelist_ex(
        self,
        request: bot_models.ImportTechintegrationSkugrantwhitelistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportTechintegrationSkugrantwhitelistResponse:
        """
        Description: 添加SKU授权白名单
        Summary: 添加SKU授权白名单
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportTechintegrationSkugrantwhitelistResponse(),
            self.do_request('1.0', 'blockchain.bot.techintegration.skugrantwhitelist.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_techintegration_skugrantwhitelist_ex_async(
        self,
        request: bot_models.ImportTechintegrationSkugrantwhitelistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportTechintegrationSkugrantwhitelistResponse:
        """
        Description: 添加SKU授权白名单
        Summary: 添加SKU授权白名单
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportTechintegrationSkugrantwhitelistResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.techintegration.skugrantwhitelist.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def send_thing_data(
        self,
        request: bot_models.SendThingDataRequest,
    ) -> bot_models.SendThingDataResponse:
        """
        Description: 物模型数据上报
        Summary: 物模型数据上报
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.send_thing_data_ex(request, headers, runtime)

    async def send_thing_data_async(
        self,
        request: bot_models.SendThingDataRequest,
    ) -> bot_models.SendThingDataResponse:
        """
        Description: 物模型数据上报
        Summary: 物模型数据上报
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.send_thing_data_ex_async(request, headers, runtime)

    def send_thing_data_ex(
        self,
        request: bot_models.SendThingDataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendThingDataResponse:
        """
        Description: 物模型数据上报
        Summary: 物模型数据上报
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendThingDataResponse(),
            self.do_request('1.0', 'blockchain.bot.thing.data.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def send_thing_data_ex_async(
        self,
        request: bot_models.SendThingDataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendThingDataResponse:
        """
        Description: 物模型数据上报
        Summary: 物模型数据上报
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendThingDataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thing.data.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_techintegration_skugrantstockinfo(
        self,
        request: bot_models.QueryTechintegrationSkugrantstockinfoRequest,
    ) -> bot_models.QueryTechintegrationSkugrantstockinfoResponse:
        """
        Description: 支付芯证书授权信息查询
        Summary: 支付芯证书授权信息查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_techintegration_skugrantstockinfo_ex(request, headers, runtime)

    async def query_techintegration_skugrantstockinfo_async(
        self,
        request: bot_models.QueryTechintegrationSkugrantstockinfoRequest,
    ) -> bot_models.QueryTechintegrationSkugrantstockinfoResponse:
        """
        Description: 支付芯证书授权信息查询
        Summary: 支付芯证书授权信息查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_techintegration_skugrantstockinfo_ex_async(request, headers, runtime)

    def query_techintegration_skugrantstockinfo_ex(
        self,
        request: bot_models.QueryTechintegrationSkugrantstockinfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTechintegrationSkugrantstockinfoResponse:
        """
        Description: 支付芯证书授权信息查询
        Summary: 支付芯证书授权信息查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTechintegrationSkugrantstockinfoResponse(),
            self.do_request('1.0', 'blockchain.bot.techintegration.skugrantstockinfo.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_techintegration_skugrantstockinfo_ex_async(
        self,
        request: bot_models.QueryTechintegrationSkugrantstockinfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTechintegrationSkugrantstockinfoResponse:
        """
        Description: 支付芯证书授权信息查询
        Summary: 支付芯证书授权信息查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTechintegrationSkugrantstockinfoResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.techintegration.skugrantstockinfo.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def send_event_data(
        self,
        request: bot_models.SendEventDataRequest,
    ) -> bot_models.SendEventDataResponse:
        """
        Description: 整合目前的设备数据、汇总数据、业务数据、无主体数据、标签数据上报接口
        Summary: 事件数据上报整合接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.send_event_data_ex(request, headers, runtime)

    async def send_event_data_async(
        self,
        request: bot_models.SendEventDataRequest,
    ) -> bot_models.SendEventDataResponse:
        """
        Description: 整合目前的设备数据、汇总数据、业务数据、无主体数据、标签数据上报接口
        Summary: 事件数据上报整合接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.send_event_data_ex_async(request, headers, runtime)

    def send_event_data_ex(
        self,
        request: bot_models.SendEventDataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendEventDataResponse:
        """
        Description: 整合目前的设备数据、汇总数据、业务数据、无主体数据、标签数据上报接口
        Summary: 事件数据上报整合接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendEventDataResponse(),
            self.do_request('1.0', 'blockchain.bot.event.data.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def send_event_data_ex_async(
        self,
        request: bot_models.SendEventDataRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendEventDataResponse:
        """
        Description: 整合目前的设备数据、汇总数据、业务数据、无主体数据、标签数据上报接口
        Summary: 事件数据上报整合接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendEventDataResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.event.data.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_oss_downloadjoburl(
        self,
        request: bot_models.QueryOssDownloadjoburlRequest,
    ) -> bot_models.QueryOssDownloadjoburlResponse:
        """
        Description: 获取定时任务保存至oss的文件链接
        Summary: 获取定时任务保存至oss的文件链接
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_oss_downloadjoburl_ex(request, headers, runtime)

    async def query_oss_downloadjoburl_async(
        self,
        request: bot_models.QueryOssDownloadjoburlRequest,
    ) -> bot_models.QueryOssDownloadjoburlResponse:
        """
        Description: 获取定时任务保存至oss的文件链接
        Summary: 获取定时任务保存至oss的文件链接
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_oss_downloadjoburl_ex_async(request, headers, runtime)

    def query_oss_downloadjoburl_ex(
        self,
        request: bot_models.QueryOssDownloadjoburlRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryOssDownloadjoburlResponse:
        """
        Description: 获取定时任务保存至oss的文件链接
        Summary: 获取定时任务保存至oss的文件链接
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryOssDownloadjoburlResponse(),
            self.do_request('1.0', 'blockchain.bot.oss.downloadjoburl.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_oss_downloadjoburl_ex_async(
        self,
        request: bot_models.QueryOssDownloadjoburlRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryOssDownloadjoburlResponse:
        """
        Description: 获取定时任务保存至oss的文件链接
        Summary: 获取定时任务保存至oss的文件链接
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryOssDownloadjoburlResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.oss.downloadjoburl.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def sync_assetelement_project(
        self,
        request: bot_models.SyncAssetelementProjectRequest,
    ) -> bot_models.SyncAssetelementProjectResponse:
        """
        Description: 要素项目同步
        Summary: 要素项目同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.sync_assetelement_project_ex(request, headers, runtime)

    async def sync_assetelement_project_async(
        self,
        request: bot_models.SyncAssetelementProjectRequest,
    ) -> bot_models.SyncAssetelementProjectResponse:
        """
        Description: 要素项目同步
        Summary: 要素项目同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.sync_assetelement_project_ex_async(request, headers, runtime)

    def sync_assetelement_project_ex(
        self,
        request: bot_models.SyncAssetelementProjectRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncAssetelementProjectResponse:
        """
        Description: 要素项目同步
        Summary: 要素项目同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncAssetelementProjectResponse(),
            self.do_request('1.0', 'blockchain.bot.assetelement.project.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def sync_assetelement_project_ex_async(
        self,
        request: bot_models.SyncAssetelementProjectRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SyncAssetelementProjectResponse:
        """
        Description: 要素项目同步
        Summary: 要素项目同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SyncAssetelementProjectResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.assetelement.project.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_device_bydeviceid(
        self,
        request: bot_models.UpdateDeviceBydeviceidRequest,
    ) -> bot_models.UpdateDeviceBydeviceidResponse:
        """
        Description: 根据deviceId更新设备
        Summary: 根据deviceId更新设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_device_bydeviceid_ex(request, headers, runtime)

    async def update_device_bydeviceid_async(
        self,
        request: bot_models.UpdateDeviceBydeviceidRequest,
    ) -> bot_models.UpdateDeviceBydeviceidResponse:
        """
        Description: 根据deviceId更新设备
        Summary: 根据deviceId更新设备
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_device_bydeviceid_ex_async(request, headers, runtime)

    def update_device_bydeviceid_ex(
        self,
        request: bot_models.UpdateDeviceBydeviceidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateDeviceBydeviceidResponse:
        """
        Description: 根据deviceId更新设备
        Summary: 根据deviceId更新设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateDeviceBydeviceidResponse(),
            self.do_request('1.0', 'blockchain.bot.device.bydeviceid.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_device_bydeviceid_ex_async(
        self,
        request: bot_models.UpdateDeviceBydeviceidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateDeviceBydeviceidResponse:
        """
        Description: 根据deviceId更新设备
        Summary: 根据deviceId更新设备
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateDeviceBydeviceidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.bydeviceid.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_taskscan(
        self,
        request: bot_models.QueryTaskscanRequest,
    ) -> bot_models.QueryTaskscanResponse:
        """
        Description: 时序异常检测任务扫描
        Summary: 任务扫描
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_taskscan_ex(request, headers, runtime)

    async def query_taskscan_async(
        self,
        request: bot_models.QueryTaskscanRequest,
    ) -> bot_models.QueryTaskscanResponse:
        """
        Description: 时序异常检测任务扫描
        Summary: 任务扫描
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_taskscan_ex_async(request, headers, runtime)

    def query_taskscan_ex(
        self,
        request: bot_models.QueryTaskscanRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTaskscanResponse:
        """
        Description: 时序异常检测任务扫描
        Summary: 任务扫描
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTaskscanResponse(),
            self.do_request('1.0', 'blockchain.bot.taskscan.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_taskscan_ex_async(
        self,
        request: bot_models.QueryTaskscanRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTaskscanResponse:
        """
        Description: 时序异常检测任务扫描
        Summary: 任务扫描
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTaskscanResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.taskscan.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def send_taskalarm(
        self,
        request: bot_models.SendTaskalarmRequest,
    ) -> bot_models.SendTaskalarmResponse:
        """
        Description: 时序异常检测检测到任务后，发出告警通知
        Summary: 异常检测任务告警
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.send_taskalarm_ex(request, headers, runtime)

    async def send_taskalarm_async(
        self,
        request: bot_models.SendTaskalarmRequest,
    ) -> bot_models.SendTaskalarmResponse:
        """
        Description: 时序异常检测检测到任务后，发出告警通知
        Summary: 异常检测任务告警
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.send_taskalarm_ex_async(request, headers, runtime)

    def send_taskalarm_ex(
        self,
        request: bot_models.SendTaskalarmRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendTaskalarmResponse:
        """
        Description: 时序异常检测检测到任务后，发出告警通知
        Summary: 异常检测任务告警
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendTaskalarmResponse(),
            self.do_request('1.0', 'blockchain.bot.taskalarm.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def send_taskalarm_ex_async(
        self,
        request: bot_models.SendTaskalarmRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SendTaskalarmResponse:
        """
        Description: 时序异常检测检测到任务后，发出告警通知
        Summary: 异常检测任务告警
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SendTaskalarmResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.taskalarm.send', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def apply_techintegration_skushipemptymodelbyuid(
        self,
        request: bot_models.ApplyTechintegrationSkushipemptymodelbyuidRequest,
    ) -> bot_models.ApplyTechintegrationSkushipemptymodelbyuidResponse:
        """
        Description: 支付芯非SE方案空发接口
        Summary: 支付芯非SE方案空发接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.apply_techintegration_skushipemptymodelbyuid_ex(request, headers, runtime)

    async def apply_techintegration_skushipemptymodelbyuid_async(
        self,
        request: bot_models.ApplyTechintegrationSkushipemptymodelbyuidRequest,
    ) -> bot_models.ApplyTechintegrationSkushipemptymodelbyuidResponse:
        """
        Description: 支付芯非SE方案空发接口
        Summary: 支付芯非SE方案空发接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.apply_techintegration_skushipemptymodelbyuid_ex_async(request, headers, runtime)

    def apply_techintegration_skushipemptymodelbyuid_ex(
        self,
        request: bot_models.ApplyTechintegrationSkushipemptymodelbyuidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ApplyTechintegrationSkushipemptymodelbyuidResponse:
        """
        Description: 支付芯非SE方案空发接口
        Summary: 支付芯非SE方案空发接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ApplyTechintegrationSkushipemptymodelbyuidResponse(),
            self.do_request('1.0', 'blockchain.bot.techintegration.skushipemptymodelbyuid.apply', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def apply_techintegration_skushipemptymodelbyuid_ex_async(
        self,
        request: bot_models.ApplyTechintegrationSkushipemptymodelbyuidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ApplyTechintegrationSkushipemptymodelbyuidResponse:
        """
        Description: 支付芯非SE方案空发接口
        Summary: 支付芯非SE方案空发接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ApplyTechintegrationSkushipemptymodelbyuidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.techintegration.skushipemptymodelbyuid.apply', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_ai_streamtest(
        self,
        request: bot_models.QueryAiStreamtestRequest,
    ) -> bot_models.QueryAiStreamtestResponse:
        """
        Description: 流式链路测试
        Summary: 流式链路测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_ai_streamtest_ex(request, headers, runtime)

    async def query_ai_streamtest_async(
        self,
        request: bot_models.QueryAiStreamtestRequest,
    ) -> bot_models.QueryAiStreamtestResponse:
        """
        Description: 流式链路测试
        Summary: 流式链路测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_ai_streamtest_ex_async(request, headers, runtime)

    def query_ai_streamtest_ex(
        self,
        request: bot_models.QueryAiStreamtestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAiStreamtestResponse:
        """
        Description: 流式链路测试
        Summary: 流式链路测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAiStreamtestResponse(),
            self.do_request('1.0', 'blockchain.bot.ai.streamtest.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_ai_streamtest_ex_async(
        self,
        request: bot_models.QueryAiStreamtestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAiStreamtestResponse:
        """
        Description: 流式链路测试
        Summary: 流式链路测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAiStreamtestResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.ai.streamtest.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def start_iotagent_chat(
        self,
        request: bot_models.StartIotagentChatRequest,
    ) -> bot_models.StartIotagentChatResponse:
        """
        Description: 智能体流式对话接口
        Summary: 智能体流式对话接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.start_iotagent_chat_ex(request, headers, runtime)

    async def start_iotagent_chat_async(
        self,
        request: bot_models.StartIotagentChatRequest,
    ) -> bot_models.StartIotagentChatResponse:
        """
        Description: 智能体流式对话接口
        Summary: 智能体流式对话接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.start_iotagent_chat_ex_async(request, headers, runtime)

    def start_iotagent_chat_ex(
        self,
        request: bot_models.StartIotagentChatRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartIotagentChatResponse:
        """
        Description: 智能体流式对话接口
        Summary: 智能体流式对话接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartIotagentChatResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.chat.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def start_iotagent_chat_ex_async(
        self,
        request: bot_models.StartIotagentChatRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartIotagentChatResponse:
        """
        Description: 智能体流式对话接口
        Summary: 智能体流式对话接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartIotagentChatResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.chat.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def start_iotagent_thingmodel(
        self,
        request: bot_models.StartIotagentThingmodelRequest,
    ) -> bot_models.StartIotagentThingmodelResponse:
        """
        Description: 智能体流式物模型上报接口
        Summary: 智能体流式物模型上报接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.start_iotagent_thingmodel_ex(request, headers, runtime)

    async def start_iotagent_thingmodel_async(
        self,
        request: bot_models.StartIotagentThingmodelRequest,
    ) -> bot_models.StartIotagentThingmodelResponse:
        """
        Description: 智能体流式物模型上报接口
        Summary: 智能体流式物模型上报接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.start_iotagent_thingmodel_ex_async(request, headers, runtime)

    def start_iotagent_thingmodel_ex(
        self,
        request: bot_models.StartIotagentThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartIotagentThingmodelResponse:
        """
        Description: 智能体流式物模型上报接口
        Summary: 智能体流式物模型上报接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartIotagentThingmodelResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.thingmodel.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def start_iotagent_thingmodel_ex_async(
        self,
        request: bot_models.StartIotagentThingmodelRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartIotagentThingmodelResponse:
        """
        Description: 智能体流式物模型上报接口
        Summary: 智能体流式物模型上报接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartIotagentThingmodelResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.thingmodel.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_iotagent_client(
        self,
        request: bot_models.ImportIotagentClientRequest,
    ) -> bot_models.ImportIotagentClientResponse:
        """
        Description: 智能体设备标识导入接口
        Summary: 智能体设备标识导入接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_iotagent_client_ex(request, headers, runtime)

    async def import_iotagent_client_async(
        self,
        request: bot_models.ImportIotagentClientRequest,
    ) -> bot_models.ImportIotagentClientResponse:
        """
        Description: 智能体设备标识导入接口
        Summary: 智能体设备标识导入接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_iotagent_client_ex_async(request, headers, runtime)

    def import_iotagent_client_ex(
        self,
        request: bot_models.ImportIotagentClientRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportIotagentClientResponse:
        """
        Description: 智能体设备标识导入接口
        Summary: 智能体设备标识导入接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportIotagentClientResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.client.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_iotagent_client_ex_async(
        self,
        request: bot_models.ImportIotagentClientRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ImportIotagentClientResponse:
        """
        Description: 智能体设备标识导入接口
        Summary: 智能体设备标识导入接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ImportIotagentClientResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.client.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_pullstrategy_ordercheck(
        self,
        request: bot_models.ExecPullstrategyOrdercheckRequest,
    ) -> bot_models.ExecPullstrategyOrdercheckResponse:
        """
        Description: 订单数据核对
        Summary: 订单数据核对
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_pullstrategy_ordercheck_ex(request, headers, runtime)

    async def exec_pullstrategy_ordercheck_async(
        self,
        request: bot_models.ExecPullstrategyOrdercheckRequest,
    ) -> bot_models.ExecPullstrategyOrdercheckResponse:
        """
        Description: 订单数据核对
        Summary: 订单数据核对
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_pullstrategy_ordercheck_ex_async(request, headers, runtime)

    def exec_pullstrategy_ordercheck_ex(
        self,
        request: bot_models.ExecPullstrategyOrdercheckRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecPullstrategyOrdercheckResponse:
        """
        Description: 订单数据核对
        Summary: 订单数据核对
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecPullstrategyOrdercheckResponse(),
            self.do_request('1.0', 'blockchain.bot.pullstrategy.ordercheck.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_pullstrategy_ordercheck_ex_async(
        self,
        request: bot_models.ExecPullstrategyOrdercheckRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecPullstrategyOrdercheckResponse:
        """
        Description: 订单数据核对
        Summary: 订单数据核对
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecPullstrategyOrdercheckResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.pullstrategy.ordercheck.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_pullstrategy_stationcheck(
        self,
        request: bot_models.ExecPullstrategyStationcheckRequest,
    ) -> bot_models.ExecPullstrategyStationcheckResponse:
        """
        Description: 资产信息核对
        Summary: 资产信息核对
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_pullstrategy_stationcheck_ex(request, headers, runtime)

    async def exec_pullstrategy_stationcheck_async(
        self,
        request: bot_models.ExecPullstrategyStationcheckRequest,
    ) -> bot_models.ExecPullstrategyStationcheckResponse:
        """
        Description: 资产信息核对
        Summary: 资产信息核对
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_pullstrategy_stationcheck_ex_async(request, headers, runtime)

    def exec_pullstrategy_stationcheck_ex(
        self,
        request: bot_models.ExecPullstrategyStationcheckRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecPullstrategyStationcheckResponse:
        """
        Description: 资产信息核对
        Summary: 资产信息核对
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecPullstrategyStationcheckResponse(),
            self.do_request('1.0', 'blockchain.bot.pullstrategy.stationcheck.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_pullstrategy_stationcheck_ex_async(
        self,
        request: bot_models.ExecPullstrategyStationcheckRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecPullstrategyStationcheckResponse:
        """
        Description: 资产信息核对
        Summary: 资产信息核对
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecPullstrategyStationcheckResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.pullstrategy.stationcheck.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_mcp_endpoint(
        self,
        request: bot_models.QueryMcpEndpointRequest,
    ) -> bot_models.QueryMcpEndpointResponse:
        """
        Description: 查询mcp服务连接点
        Summary: 查询mcp服务连接点
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_mcp_endpoint_ex(request, headers, runtime)

    async def query_mcp_endpoint_async(
        self,
        request: bot_models.QueryMcpEndpointRequest,
    ) -> bot_models.QueryMcpEndpointResponse:
        """
        Description: 查询mcp服务连接点
        Summary: 查询mcp服务连接点
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_mcp_endpoint_ex_async(request, headers, runtime)

    def query_mcp_endpoint_ex(
        self,
        request: bot_models.QueryMcpEndpointRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryMcpEndpointResponse:
        """
        Description: 查询mcp服务连接点
        Summary: 查询mcp服务连接点
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryMcpEndpointResponse(),
            self.do_request('1.0', 'blockchain.bot.mcp.endpoint.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_mcp_endpoint_ex_async(
        self,
        request: bot_models.QueryMcpEndpointRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryMcpEndpointResponse:
        """
        Description: 查询mcp服务连接点
        Summary: 查询mcp服务连接点
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryMcpEndpointResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.mcp.endpoint.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def grant_device_empower(
        self,
        request: bot_models.GrantDeviceEmpowerRequest,
    ) -> bot_models.GrantDeviceEmpowerResponse:
        """
        Description: 自主联调平台数据授权接口
        Summary: 自主联调平台数据授权接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.grant_device_empower_ex(request, headers, runtime)

    async def grant_device_empower_async(
        self,
        request: bot_models.GrantDeviceEmpowerRequest,
    ) -> bot_models.GrantDeviceEmpowerResponse:
        """
        Description: 自主联调平台数据授权接口
        Summary: 自主联调平台数据授权接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.grant_device_empower_ex_async(request, headers, runtime)

    def grant_device_empower_ex(
        self,
        request: bot_models.GrantDeviceEmpowerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GrantDeviceEmpowerResponse:
        """
        Description: 自主联调平台数据授权接口
        Summary: 自主联调平台数据授权接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GrantDeviceEmpowerResponse(),
            self.do_request('1.0', 'blockchain.bot.device.empower.grant', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def grant_device_empower_ex_async(
        self,
        request: bot_models.GrantDeviceEmpowerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GrantDeviceEmpowerResponse:
        """
        Description: 自主联调平台数据授权接口
        Summary: 自主联调平台数据授权接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GrantDeviceEmpowerResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.empower.grant', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_deivce_empower(
        self,
        request: bot_models.QueryDeivceEmpowerRequest,
    ) -> bot_models.QueryDeivceEmpowerResponse:
        """
        Description: 查询授权列表
        Summary: 查询授权列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_deivce_empower_ex(request, headers, runtime)

    async def query_deivce_empower_async(
        self,
        request: bot_models.QueryDeivceEmpowerRequest,
    ) -> bot_models.QueryDeivceEmpowerResponse:
        """
        Description: 查询授权列表
        Summary: 查询授权列表
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_deivce_empower_ex_async(request, headers, runtime)

    def query_deivce_empower_ex(
        self,
        request: bot_models.QueryDeivceEmpowerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeivceEmpowerResponse:
        """
        Description: 查询授权列表
        Summary: 查询授权列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeivceEmpowerResponse(),
            self.do_request('1.0', 'blockchain.bot.deivce.empower.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_deivce_empower_ex_async(
        self,
        request: bot_models.QueryDeivceEmpowerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeivceEmpowerResponse:
        """
        Description: 查询授权列表
        Summary: 查询授权列表
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeivceEmpowerResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.deivce.empower.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_device_empower(
        self,
        request: bot_models.QueryDeviceEmpowerRequest,
    ) -> bot_models.QueryDeviceEmpowerResponse:
        """
        Description: 查询授权记录
        Summary: 查询授权记录
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_device_empower_ex(request, headers, runtime)

    async def query_device_empower_async(
        self,
        request: bot_models.QueryDeviceEmpowerRequest,
    ) -> bot_models.QueryDeviceEmpowerResponse:
        """
        Description: 查询授权记录
        Summary: 查询授权记录
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_device_empower_ex_async(request, headers, runtime)

    def query_device_empower_ex(
        self,
        request: bot_models.QueryDeviceEmpowerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceEmpowerResponse:
        """
        Description: 查询授权记录
        Summary: 查询授权记录
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceEmpowerResponse(),
            self.do_request('1.0', 'blockchain.bot.device.empower.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_device_empower_ex_async(
        self,
        request: bot_models.QueryDeviceEmpowerRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDeviceEmpowerResponse:
        """
        Description: 查询授权记录
        Summary: 查询授权记录
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDeviceEmpowerResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.device.empower.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def get_idsquared_otp(
        self,
        request: bot_models.GetIdsquaredOtpRequest,
    ) -> bot_models.GetIdsquaredOtpResponse:
        """
        Description: 获取id2 provision信息
        Summary: 获取id2 provision信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.get_idsquared_otp_ex(request, headers, runtime)

    async def get_idsquared_otp_async(
        self,
        request: bot_models.GetIdsquaredOtpRequest,
    ) -> bot_models.GetIdsquaredOtpResponse:
        """
        Description: 获取id2 provision信息
        Summary: 获取id2 provision信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.get_idsquared_otp_ex_async(request, headers, runtime)

    def get_idsquared_otp_ex(
        self,
        request: bot_models.GetIdsquaredOtpRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetIdsquaredOtpResponse:
        """
        Description: 获取id2 provision信息
        Summary: 获取id2 provision信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetIdsquaredOtpResponse(),
            self.do_request('1.0', 'blockchain.bot.idsquared.otp.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def get_idsquared_otp_ex_async(
        self,
        request: bot_models.GetIdsquaredOtpRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.GetIdsquaredOtpResponse:
        """
        Description: 获取id2 provision信息
        Summary: 获取id2 provision信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.GetIdsquaredOtpResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.idsquared.otp.get', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def encrypt_idsquared_auth(
        self,
        request: bot_models.EncryptIdsquaredAuthRequest,
    ) -> bot_models.EncryptIdsquaredAuthResponse:
        """
        Description: id2鉴权加密服务
        Summary: id2鉴权加密服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.encrypt_idsquared_auth_ex(request, headers, runtime)

    async def encrypt_idsquared_auth_async(
        self,
        request: bot_models.EncryptIdsquaredAuthRequest,
    ) -> bot_models.EncryptIdsquaredAuthResponse:
        """
        Description: id2鉴权加密服务
        Summary: id2鉴权加密服务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.encrypt_idsquared_auth_ex_async(request, headers, runtime)

    def encrypt_idsquared_auth_ex(
        self,
        request: bot_models.EncryptIdsquaredAuthRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.EncryptIdsquaredAuthResponse:
        """
        Description: id2鉴权加密服务
        Summary: id2鉴权加密服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.EncryptIdsquaredAuthResponse(),
            self.do_request('1.0', 'blockchain.bot.idsquared.auth.encrypt', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def encrypt_idsquared_auth_ex_async(
        self,
        request: bot_models.EncryptIdsquaredAuthRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.EncryptIdsquaredAuthResponse:
        """
        Description: id2鉴权加密服务
        Summary: id2鉴权加密服务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.EncryptIdsquaredAuthResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.idsquared.auth.encrypt', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_trustiot_miniapp(
        self,
        request: bot_models.QueryTrustiotMiniappRequest,
    ) -> bot_models.QueryTrustiotMiniappResponse:
        """
        Description: 可信上链小程序跳转链接查询接口
        Summary: 可信上链小程序跳转链接查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_trustiot_miniapp_ex(request, headers, runtime)

    async def query_trustiot_miniapp_async(
        self,
        request: bot_models.QueryTrustiotMiniappRequest,
    ) -> bot_models.QueryTrustiotMiniappResponse:
        """
        Description: 可信上链小程序跳转链接查询接口
        Summary: 可信上链小程序跳转链接查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_trustiot_miniapp_ex_async(request, headers, runtime)

    def query_trustiot_miniapp_ex(
        self,
        request: bot_models.QueryTrustiotMiniappRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTrustiotMiniappResponse:
        """
        Description: 可信上链小程序跳转链接查询接口
        Summary: 可信上链小程序跳转链接查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTrustiotMiniappResponse(),
            self.do_request('1.0', 'blockchain.bot.trustiot.miniapp.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_trustiot_miniapp_ex_async(
        self,
        request: bot_models.QueryTrustiotMiniappRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTrustiotMiniappResponse:
        """
        Description: 可信上链小程序跳转链接查询接口
        Summary: 可信上链小程序跳转链接查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTrustiotMiniappResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.trustiot.miniapp.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iotagent_userids(
        self,
        request: bot_models.QueryIotagentUseridsRequest,
    ) -> bot_models.QueryIotagentUseridsResponse:
        """
        Description: 查询租户下的userid
        Summary: 查询租户下的userid
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iotagent_userids_ex(request, headers, runtime)

    async def query_iotagent_userids_async(
        self,
        request: bot_models.QueryIotagentUseridsRequest,
    ) -> bot_models.QueryIotagentUseridsResponse:
        """
        Description: 查询租户下的userid
        Summary: 查询租户下的userid
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iotagent_userids_ex_async(request, headers, runtime)

    def query_iotagent_userids_ex(
        self,
        request: bot_models.QueryIotagentUseridsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentUseridsResponse:
        """
        Description: 查询租户下的userid
        Summary: 查询租户下的userid
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentUseridsResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.userids.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iotagent_userids_ex_async(
        self,
        request: bot_models.QueryIotagentUseridsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryIotagentUseridsResponse:
        """
        Description: 查询租户下的userid
        Summary: 查询租户下的userid
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryIotagentUseridsResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.userids.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def test_iotagent_plugin(
        self,
        request: bot_models.TestIotagentPluginRequest,
    ) -> bot_models.TestIotagentPluginResponse:
        """
        Description: 测试用
        Summary: 测试用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.test_iotagent_plugin_ex(request, headers, runtime)

    async def test_iotagent_plugin_async(
        self,
        request: bot_models.TestIotagentPluginRequest,
    ) -> bot_models.TestIotagentPluginResponse:
        """
        Description: 测试用
        Summary: 测试用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.test_iotagent_plugin_ex_async(request, headers, runtime)

    def test_iotagent_plugin_ex(
        self,
        request: bot_models.TestIotagentPluginRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.TestIotagentPluginResponse:
        """
        Description: 测试用
        Summary: 测试用
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = bot_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='blockchain.bot.iotagent.plugin.test',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                test_iotagent_plugin_response = bot_models.TestIotagentPluginResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return test_iotagent_plugin_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.TestIotagentPluginResponse(),
            self.do_request('1.0', 'blockchain.bot.iotagent.plugin.test', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def test_iotagent_plugin_ex_async(
        self,
        request: bot_models.TestIotagentPluginRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.TestIotagentPluginResponse:
        """
        Description: 测试用
        Summary: 测试用
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = bot_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='blockchain.bot.iotagent.plugin.test',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                test_iotagent_plugin_response = bot_models.TestIotagentPluginResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return test_iotagent_plugin_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.TestIotagentPluginResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.iotagent.plugin.test', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_datalink_source(
        self,
        request: bot_models.ExecDatalinkSourceRequest,
    ) -> bot_models.ExecDatalinkSourceResponse:
        """
        Description: 智能问数执行查询OB/STARROCKS 接口
        Summary: 智能问数执行查询OB/STARROCKS 接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_datalink_source_ex(request, headers, runtime)

    async def exec_datalink_source_async(
        self,
        request: bot_models.ExecDatalinkSourceRequest,
    ) -> bot_models.ExecDatalinkSourceResponse:
        """
        Description: 智能问数执行查询OB/STARROCKS 接口
        Summary: 智能问数执行查询OB/STARROCKS 接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_datalink_source_ex_async(request, headers, runtime)

    def exec_datalink_source_ex(
        self,
        request: bot_models.ExecDatalinkSourceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecDatalinkSourceResponse:
        """
        Description: 智能问数执行查询OB/STARROCKS 接口
        Summary: 智能问数执行查询OB/STARROCKS 接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecDatalinkSourceResponse(),
            self.do_request('1.0', 'blockchain.bot.datalink.source.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_datalink_source_ex_async(
        self,
        request: bot_models.ExecDatalinkSourceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecDatalinkSourceResponse:
        """
        Description: 智能问数执行查询OB/STARROCKS 接口
        Summary: 智能问数执行查询OB/STARROCKS 接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecDatalinkSourceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.datalink.source.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_datalink_source(
        self,
        request: bot_models.QueryDatalinkSourceRequest,
    ) -> bot_models.QueryDatalinkSourceResponse:
        """
        Description: 问数查询数据信息
        Summary: 问数查询数据信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_datalink_source_ex(request, headers, runtime)

    async def query_datalink_source_async(
        self,
        request: bot_models.QueryDatalinkSourceRequest,
    ) -> bot_models.QueryDatalinkSourceResponse:
        """
        Description: 问数查询数据信息
        Summary: 问数查询数据信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_datalink_source_ex_async(request, headers, runtime)

    def query_datalink_source_ex(
        self,
        request: bot_models.QueryDatalinkSourceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDatalinkSourceResponse:
        """
        Description: 问数查询数据信息
        Summary: 问数查询数据信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDatalinkSourceResponse(),
            self.do_request('1.0', 'blockchain.bot.datalink.source.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_datalink_source_ex_async(
        self,
        request: bot_models.QueryDatalinkSourceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryDatalinkSourceResponse:
        """
        Description: 问数查询数据信息
        Summary: 问数查询数据信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryDatalinkSourceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.datalink.source.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_trustiot_skugrantwhitelist(
        self,
        request: bot_models.QueryTrustiotSkugrantwhitelistRequest,
    ) -> bot_models.QueryTrustiotSkugrantwhitelistResponse:
        """
        Description: 查询已加白SN
        Summary: 查询已加白SN
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_trustiot_skugrantwhitelist_ex(request, headers, runtime)

    async def query_trustiot_skugrantwhitelist_async(
        self,
        request: bot_models.QueryTrustiotSkugrantwhitelistRequest,
    ) -> bot_models.QueryTrustiotSkugrantwhitelistResponse:
        """
        Description: 查询已加白SN
        Summary: 查询已加白SN
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_trustiot_skugrantwhitelist_ex_async(request, headers, runtime)

    def query_trustiot_skugrantwhitelist_ex(
        self,
        request: bot_models.QueryTrustiotSkugrantwhitelistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTrustiotSkugrantwhitelistResponse:
        """
        Description: 查询已加白SN
        Summary: 查询已加白SN
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTrustiotSkugrantwhitelistResponse(),
            self.do_request('1.0', 'blockchain.bot.trustiot.skugrantwhitelist.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_trustiot_skugrantwhitelist_ex_async(
        self,
        request: bot_models.QueryTrustiotSkugrantwhitelistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTrustiotSkugrantwhitelistResponse:
        """
        Description: 查询已加白SN
        Summary: 查询已加白SN
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTrustiotSkugrantwhitelistResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.trustiot.skugrantwhitelist.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_techintegration_skugrantwhitelist(
        self,
        request: bot_models.QueryTechintegrationSkugrantwhitelistRequest,
    ) -> bot_models.QueryTechintegrationSkugrantwhitelistResponse:
        """
        Description: 查询支付芯已加白SN
        Summary: 查询支付芯已加白SN
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_techintegration_skugrantwhitelist_ex(request, headers, runtime)

    async def query_techintegration_skugrantwhitelist_async(
        self,
        request: bot_models.QueryTechintegrationSkugrantwhitelistRequest,
    ) -> bot_models.QueryTechintegrationSkugrantwhitelistResponse:
        """
        Description: 查询支付芯已加白SN
        Summary: 查询支付芯已加白SN
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_techintegration_skugrantwhitelist_ex_async(request, headers, runtime)

    def query_techintegration_skugrantwhitelist_ex(
        self,
        request: bot_models.QueryTechintegrationSkugrantwhitelistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTechintegrationSkugrantwhitelistResponse:
        """
        Description: 查询支付芯已加白SN
        Summary: 查询支付芯已加白SN
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTechintegrationSkugrantwhitelistResponse(),
            self.do_request('1.0', 'blockchain.bot.techintegration.skugrantwhitelist.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_techintegration_skugrantwhitelist_ex_async(
        self,
        request: bot_models.QueryTechintegrationSkugrantwhitelistRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTechintegrationSkugrantwhitelistResponse:
        """
        Description: 查询支付芯已加白SN
        Summary: 查询支付芯已加白SN
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTechintegrationSkugrantwhitelistResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.techintegration.skugrantwhitelist.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def submit_datalink_export(
        self,
        request: bot_models.SubmitDatalinkExportRequest,
    ) -> bot_models.SubmitDatalinkExportResponse:
        """
        Description: 智能问数数据导出提交接口
        Summary: 智能问数数据导出提交接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.submit_datalink_export_ex(request, headers, runtime)

    async def submit_datalink_export_async(
        self,
        request: bot_models.SubmitDatalinkExportRequest,
    ) -> bot_models.SubmitDatalinkExportResponse:
        """
        Description: 智能问数数据导出提交接口
        Summary: 智能问数数据导出提交接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.submit_datalink_export_ex_async(request, headers, runtime)

    def submit_datalink_export_ex(
        self,
        request: bot_models.SubmitDatalinkExportRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SubmitDatalinkExportResponse:
        """
        Description: 智能问数数据导出提交接口
        Summary: 智能问数数据导出提交接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SubmitDatalinkExportResponse(),
            self.do_request('1.0', 'blockchain.bot.datalink.export.submit', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def submit_datalink_export_ex_async(
        self,
        request: bot_models.SubmitDatalinkExportRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.SubmitDatalinkExportResponse:
        """
        Description: 智能问数数据导出提交接口
        Summary: 智能问数数据导出提交接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.SubmitDatalinkExportResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.datalink.export.submit', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def result_datalink_export(
        self,
        request: bot_models.ResultDatalinkExportRequest,
    ) -> bot_models.ResultDatalinkExportResponse:
        """
        Description: 智能问数数据导出结果接口
        Summary: 智能问数数据导出结果接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.result_datalink_export_ex(request, headers, runtime)

    async def result_datalink_export_async(
        self,
        request: bot_models.ResultDatalinkExportRequest,
    ) -> bot_models.ResultDatalinkExportResponse:
        """
        Description: 智能问数数据导出结果接口
        Summary: 智能问数数据导出结果接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.result_datalink_export_ex_async(request, headers, runtime)

    def result_datalink_export_ex(
        self,
        request: bot_models.ResultDatalinkExportRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ResultDatalinkExportResponse:
        """
        Description: 智能问数数据导出结果接口
        Summary: 智能问数数据导出结果接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ResultDatalinkExportResponse(),
            self.do_request('1.0', 'blockchain.bot.datalink.export.result', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def result_datalink_export_ex_async(
        self,
        request: bot_models.ResultDatalinkExportRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ResultDatalinkExportResponse:
        """
        Description: 智能问数数据导出结果接口
        Summary: 智能问数数据导出结果接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ResultDatalinkExportResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.datalink.export.result', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def reset_aidevice_batch(
        self,
        request: bot_models.ResetAideviceBatchRequest,
    ) -> bot_models.ResetAideviceBatchResponse:
        """
        Description: AI设备批次重置
        Summary: AI设备批次重置
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.reset_aidevice_batch_ex(request, headers, runtime)

    async def reset_aidevice_batch_async(
        self,
        request: bot_models.ResetAideviceBatchRequest,
    ) -> bot_models.ResetAideviceBatchResponse:
        """
        Description: AI设备批次重置
        Summary: AI设备批次重置
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.reset_aidevice_batch_ex_async(request, headers, runtime)

    def reset_aidevice_batch_ex(
        self,
        request: bot_models.ResetAideviceBatchRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ResetAideviceBatchResponse:
        """
        Description: AI设备批次重置
        Summary: AI设备批次重置
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ResetAideviceBatchResponse(),
            self.do_request('1.0', 'blockchain.bot.aidevice.batch.reset', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def reset_aidevice_batch_ex_async(
        self,
        request: bot_models.ResetAideviceBatchRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ResetAideviceBatchResponse:
        """
        Description: AI设备批次重置
        Summary: AI设备批次重置
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ResetAideviceBatchResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aidevice.batch.reset', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_aidevice_batchreset(
        self,
        request: bot_models.QueryAideviceBatchresetRequest,
    ) -> bot_models.QueryAideviceBatchresetResponse:
        """
        Description: AI设备批次重置状态查询
        Summary: AI设备批次重置状态查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_aidevice_batchreset_ex(request, headers, runtime)

    async def query_aidevice_batchreset_async(
        self,
        request: bot_models.QueryAideviceBatchresetRequest,
    ) -> bot_models.QueryAideviceBatchresetResponse:
        """
        Description: AI设备批次重置状态查询
        Summary: AI设备批次重置状态查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_aidevice_batchreset_ex_async(request, headers, runtime)

    def query_aidevice_batchreset_ex(
        self,
        request: bot_models.QueryAideviceBatchresetRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAideviceBatchresetResponse:
        """
        Description: AI设备批次重置状态查询
        Summary: AI设备批次重置状态查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAideviceBatchresetResponse(),
            self.do_request('1.0', 'blockchain.bot.aidevice.batchreset.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_aidevice_batchreset_ex_async(
        self,
        request: bot_models.QueryAideviceBatchresetRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryAideviceBatchresetResponse:
        """
        Description: AI设备批次重置状态查询
        Summary: AI设备批次重置状态查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryAideviceBatchresetResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.aidevice.batchreset.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def exec_thingsdid_oneapi(
        self,
        request: bot_models.ExecThingsdidOneapiRequest,
    ) -> bot_models.ExecThingsdidOneapiResponse:
        """
        Description: 信物链oneapi
        Summary: 信物链oneapi
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.exec_thingsdid_oneapi_ex(request, headers, runtime)

    async def exec_thingsdid_oneapi_async(
        self,
        request: bot_models.ExecThingsdidOneapiRequest,
    ) -> bot_models.ExecThingsdidOneapiResponse:
        """
        Description: 信物链oneapi
        Summary: 信物链oneapi
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.exec_thingsdid_oneapi_ex_async(request, headers, runtime)

    def exec_thingsdid_oneapi_ex(
        self,
        request: bot_models.ExecThingsdidOneapiRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecThingsdidOneapiResponse:
        """
        Description: 信物链oneapi
        Summary: 信物链oneapi
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecThingsdidOneapiResponse(),
            self.do_request('1.0', 'blockchain.bot.thingsdid.oneapi.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def exec_thingsdid_oneapi_ex_async(
        self,
        request: bot_models.ExecThingsdidOneapiRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.ExecThingsdidOneapiResponse:
        """
        Description: 信物链oneapi
        Summary: 信物链oneapi
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.ExecThingsdidOneapiResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingsdid.oneapi.exec', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def start_evidence_store(
        self,
        request: bot_models.StartEvidenceStoreRequest,
    ) -> bot_models.StartEvidenceStoreResponse:
        """
        Description: 信物链存证
        Summary: 信物链存证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.start_evidence_store_ex(request, headers, runtime)

    async def start_evidence_store_async(
        self,
        request: bot_models.StartEvidenceStoreRequest,
    ) -> bot_models.StartEvidenceStoreResponse:
        """
        Description: 信物链存证
        Summary: 信物链存证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.start_evidence_store_ex_async(request, headers, runtime)

    def start_evidence_store_ex(
        self,
        request: bot_models.StartEvidenceStoreRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartEvidenceStoreResponse:
        """
        Description: 信物链存证
        Summary: 信物链存证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartEvidenceStoreResponse(),
            self.do_request('1.0', 'blockchain.bot.evidence.store.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def start_evidence_store_ex_async(
        self,
        request: bot_models.StartEvidenceStoreRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartEvidenceStoreResponse:
        """
        Description: 信物链存证
        Summary: 信物链存证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartEvidenceStoreResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.evidence.store.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def start_evidence_query(
        self,
        request: bot_models.StartEvidenceQueryRequest,
    ) -> bot_models.StartEvidenceQueryResponse:
        """
        Description: 信物链存证查询
        Summary: 信物链存证查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.start_evidence_query_ex(request, headers, runtime)

    async def start_evidence_query_async(
        self,
        request: bot_models.StartEvidenceQueryRequest,
    ) -> bot_models.StartEvidenceQueryResponse:
        """
        Description: 信物链存证查询
        Summary: 信物链存证查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.start_evidence_query_ex_async(request, headers, runtime)

    def start_evidence_query_ex(
        self,
        request: bot_models.StartEvidenceQueryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartEvidenceQueryResponse:
        """
        Description: 信物链存证查询
        Summary: 信物链存证查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartEvidenceQueryResponse(),
            self.do_request('1.0', 'blockchain.bot.evidence.query.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def start_evidence_query_ex_async(
        self,
        request: bot_models.StartEvidenceQueryRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartEvidenceQueryResponse:
        """
        Description: 信物链存证查询
        Summary: 信物链存证查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartEvidenceQueryResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.evidence.query.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def start_thingsdid_register(
        self,
        request: bot_models.StartThingsdidRegisterRequest,
    ) -> bot_models.StartThingsdidRegisterResponse:
        """
        Description: 信物链实体身份注册
        Summary: 信物链实体身份注册
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.start_thingsdid_register_ex(request, headers, runtime)

    async def start_thingsdid_register_async(
        self,
        request: bot_models.StartThingsdidRegisterRequest,
    ) -> bot_models.StartThingsdidRegisterResponse:
        """
        Description: 信物链实体身份注册
        Summary: 信物链实体身份注册
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.start_thingsdid_register_ex_async(request, headers, runtime)

    def start_thingsdid_register_ex(
        self,
        request: bot_models.StartThingsdidRegisterRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartThingsdidRegisterResponse:
        """
        Description: 信物链实体身份注册
        Summary: 信物链实体身份注册
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartThingsdidRegisterResponse(),
            self.do_request('1.0', 'blockchain.bot.thingsdid.register.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def start_thingsdid_register_ex_async(
        self,
        request: bot_models.StartThingsdidRegisterRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartThingsdidRegisterResponse:
        """
        Description: 信物链实体身份注册
        Summary: 信物链实体身份注册
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartThingsdidRegisterResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingsdid.register.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_thingsdid_asyncprocess(
        self,
        request: bot_models.QueryThingsdidAsyncprocessRequest,
    ) -> bot_models.QueryThingsdidAsyncprocessResponse:
        """
        Description: 信物链异步操作查询
        智能合约操作由于比较耗时，因此内部实现通过异步实现，调用完exectuted返回是false的API后，需要调用此api来轮询原先操作是否完成。
        Summary: 信物链异步操作查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_thingsdid_asyncprocess_ex(request, headers, runtime)

    async def query_thingsdid_asyncprocess_async(
        self,
        request: bot_models.QueryThingsdidAsyncprocessRequest,
    ) -> bot_models.QueryThingsdidAsyncprocessResponse:
        """
        Description: 信物链异步操作查询
        智能合约操作由于比较耗时，因此内部实现通过异步实现，调用完exectuted返回是false的API后，需要调用此api来轮询原先操作是否完成。
        Summary: 信物链异步操作查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_thingsdid_asyncprocess_ex_async(request, headers, runtime)

    def query_thingsdid_asyncprocess_ex(
        self,
        request: bot_models.QueryThingsdidAsyncprocessRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryThingsdidAsyncprocessResponse:
        """
        Description: 信物链异步操作查询
        智能合约操作由于比较耗时，因此内部实现通过异步实现，调用完exectuted返回是false的API后，需要调用此api来轮询原先操作是否完成。
        Summary: 信物链异步操作查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryThingsdidAsyncprocessResponse(),
            self.do_request('1.0', 'blockchain.bot.thingsdid.asyncprocess.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_thingsdid_asyncprocess_ex_async(
        self,
        request: bot_models.QueryThingsdidAsyncprocessRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryThingsdidAsyncprocessResponse:
        """
        Description: 信物链异步操作查询
        智能合约操作由于比较耗时，因此内部实现通过异步实现，调用完exectuted返回是false的API后，需要调用此api来轮询原先操作是否完成。
        Summary: 信物链异步操作查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryThingsdidAsyncprocessResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingsdid.asyncprocess.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_thingsdid_status(
        self,
        request: bot_models.UpdateThingsdidStatusRequest,
    ) -> bot_models.UpdateThingsdidStatusResponse:
        """
        Description: 信物链身份状态更新，此API目前仅支持设备状态更新
        Summary: 信物链身份状态更新
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_thingsdid_status_ex(request, headers, runtime)

    async def update_thingsdid_status_async(
        self,
        request: bot_models.UpdateThingsdidStatusRequest,
    ) -> bot_models.UpdateThingsdidStatusResponse:
        """
        Description: 信物链身份状态更新，此API目前仅支持设备状态更新
        Summary: 信物链身份状态更新
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_thingsdid_status_ex_async(request, headers, runtime)

    def update_thingsdid_status_ex(
        self,
        request: bot_models.UpdateThingsdidStatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateThingsdidStatusResponse:
        """
        Description: 信物链身份状态更新，此API目前仅支持设备状态更新
        Summary: 信物链身份状态更新
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateThingsdidStatusResponse(),
            self.do_request('1.0', 'blockchain.bot.thingsdid.status.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_thingsdid_status_ex_async(
        self,
        request: bot_models.UpdateThingsdidStatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateThingsdidStatusResponse:
        """
        Description: 信物链身份状态更新，此API目前仅支持设备状态更新
        Summary: 信物链身份状态更新
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateThingsdidStatusResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingsdid.status.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_thingsdid_devicespace(
        self,
        request: bot_models.UpdateThingsdidDevicespaceRequest,
    ) -> bot_models.UpdateThingsdidDevicespaceResponse:
        """
        Description: 信物链设备空间关联更新，完成设备和空间关联绑定
        Summary: 信物链设备空间关联更新
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_thingsdid_devicespace_ex(request, headers, runtime)

    async def update_thingsdid_devicespace_async(
        self,
        request: bot_models.UpdateThingsdidDevicespaceRequest,
    ) -> bot_models.UpdateThingsdidDevicespaceResponse:
        """
        Description: 信物链设备空间关联更新，完成设备和空间关联绑定
        Summary: 信物链设备空间关联更新
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_thingsdid_devicespace_ex_async(request, headers, runtime)

    def update_thingsdid_devicespace_ex(
        self,
        request: bot_models.UpdateThingsdidDevicespaceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateThingsdidDevicespaceResponse:
        """
        Description: 信物链设备空间关联更新，完成设备和空间关联绑定
        Summary: 信物链设备空间关联更新
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateThingsdidDevicespaceResponse(),
            self.do_request('1.0', 'blockchain.bot.thingsdid.devicespace.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_thingsdid_devicespace_ex_async(
        self,
        request: bot_models.UpdateThingsdidDevicespaceRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateThingsdidDevicespaceResponse:
        """
        Description: 信物链设备空间关联更新，完成设备和空间关联绑定
        Summary: 信物链设备空间关联更新
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateThingsdidDevicespaceResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingsdid.devicespace.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_thingsdid_did(
        self,
        request: bot_models.QueryThingsdidDidRequest,
    ) -> bot_models.QueryThingsdidDidResponse:
        """
        Description: 信物链实体did查询，根据dataFilter过滤输出
        Summary: 信物链实体did查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_thingsdid_did_ex(request, headers, runtime)

    async def query_thingsdid_did_async(
        self,
        request: bot_models.QueryThingsdidDidRequest,
    ) -> bot_models.QueryThingsdidDidResponse:
        """
        Description: 信物链实体did查询，根据dataFilter过滤输出
        Summary: 信物链实体did查询
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_thingsdid_did_ex_async(request, headers, runtime)

    def query_thingsdid_did_ex(
        self,
        request: bot_models.QueryThingsdidDidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryThingsdidDidResponse:
        """
        Description: 信物链实体did查询，根据dataFilter过滤输出
        Summary: 信物链实体did查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryThingsdidDidResponse(),
            self.do_request('1.0', 'blockchain.bot.thingsdid.did.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_thingsdid_did_ex_async(
        self,
        request: bot_models.QueryThingsdidDidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryThingsdidDidResponse:
        """
        Description: 信物链实体did查询，根据dataFilter过滤输出
        Summary: 信物链实体did查询
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryThingsdidDidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingsdid.did.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_thingsdid_did(
        self,
        request: bot_models.UpdateThingsdidDidRequest,
    ) -> bot_models.UpdateThingsdidDidResponse:
        """
        Description: 信物链实体身份更新，字段空则不更新。
        Summary: 信物链实体身份更新
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_thingsdid_did_ex(request, headers, runtime)

    async def update_thingsdid_did_async(
        self,
        request: bot_models.UpdateThingsdidDidRequest,
    ) -> bot_models.UpdateThingsdidDidResponse:
        """
        Description: 信物链实体身份更新，字段空则不更新。
        Summary: 信物链实体身份更新
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_thingsdid_did_ex_async(request, headers, runtime)

    def update_thingsdid_did_ex(
        self,
        request: bot_models.UpdateThingsdidDidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateThingsdidDidResponse:
        """
        Description: 信物链实体身份更新，字段空则不更新。
        Summary: 信物链实体身份更新
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateThingsdidDidResponse(),
            self.do_request('1.0', 'blockchain.bot.thingsdid.did.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_thingsdid_did_ex_async(
        self,
        request: bot_models.UpdateThingsdidDidRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateThingsdidDidResponse:
        """
        Description: 信物链实体身份更新，字段空则不更新。
        Summary: 信物链实体身份更新
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateThingsdidDidResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingsdid.did.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def start_tenant_bindinfo(
        self,
        request: bot_models.StartTenantBindinfoRequest,
    ) -> bot_models.StartTenantBindinfoResponse:
        """
        Description: 信物链租户信息关联
        Summary: 信物链租户信息关联
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.start_tenant_bindinfo_ex(request, headers, runtime)

    async def start_tenant_bindinfo_async(
        self,
        request: bot_models.StartTenantBindinfoRequest,
    ) -> bot_models.StartTenantBindinfoResponse:
        """
        Description: 信物链租户信息关联
        Summary: 信物链租户信息关联
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.start_tenant_bindinfo_ex_async(request, headers, runtime)

    def start_tenant_bindinfo_ex(
        self,
        request: bot_models.StartTenantBindinfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartTenantBindinfoResponse:
        """
        Description: 信物链租户信息关联
        Summary: 信物链租户信息关联
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartTenantBindinfoResponse(),
            self.do_request('1.0', 'blockchain.bot.tenant.bindinfo.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def start_tenant_bindinfo_ex_async(
        self,
        request: bot_models.StartTenantBindinfoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartTenantBindinfoResponse:
        """
        Description: 信物链租户信息关联
        Summary: 信物链租户信息关联
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartTenantBindinfoResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.tenant.bindinfo.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_tenant_project(
        self,
        request: bot_models.CreateTenantProjectRequest,
    ) -> bot_models.CreateTenantProjectResponse:
        """
        Description: 信物链租户项目创建，项目可以用来管理同一租户不同业务的存证
        Summary: 信物链租户项目创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_tenant_project_ex(request, headers, runtime)

    async def create_tenant_project_async(
        self,
        request: bot_models.CreateTenantProjectRequest,
    ) -> bot_models.CreateTenantProjectResponse:
        """
        Description: 信物链租户项目创建，项目可以用来管理同一租户不同业务的存证
        Summary: 信物链租户项目创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_tenant_project_ex_async(request, headers, runtime)

    def create_tenant_project_ex(
        self,
        request: bot_models.CreateTenantProjectRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateTenantProjectResponse:
        """
        Description: 信物链租户项目创建，项目可以用来管理同一租户不同业务的存证
        Summary: 信物链租户项目创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateTenantProjectResponse(),
            self.do_request('1.0', 'blockchain.bot.tenant.project.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_tenant_project_ex_async(
        self,
        request: bot_models.CreateTenantProjectRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateTenantProjectResponse:
        """
        Description: 信物链租户项目创建，项目可以用来管理同一租户不同业务的存证
        Summary: 信物链租户项目创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateTenantProjectResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.tenant.project.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def update_thingsdid_tenant(
        self,
        request: bot_models.UpdateThingsdidTenantRequest,
    ) -> bot_models.UpdateThingsdidTenantResponse:
        """
        Description: 信物链实体访问权限更新
        所有者/使用者/观察者权限更新
        Summary: 信物链实体访问权限更新
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.update_thingsdid_tenant_ex(request, headers, runtime)

    async def update_thingsdid_tenant_async(
        self,
        request: bot_models.UpdateThingsdidTenantRequest,
    ) -> bot_models.UpdateThingsdidTenantResponse:
        """
        Description: 信物链实体访问权限更新
        所有者/使用者/观察者权限更新
        Summary: 信物链实体访问权限更新
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.update_thingsdid_tenant_ex_async(request, headers, runtime)

    def update_thingsdid_tenant_ex(
        self,
        request: bot_models.UpdateThingsdidTenantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateThingsdidTenantResponse:
        """
        Description: 信物链实体访问权限更新
        所有者/使用者/观察者权限更新
        Summary: 信物链实体访问权限更新
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateThingsdidTenantResponse(),
            self.do_request('1.0', 'blockchain.bot.thingsdid.tenant.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def update_thingsdid_tenant_ex_async(
        self,
        request: bot_models.UpdateThingsdidTenantRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.UpdateThingsdidTenantResponse:
        """
        Description: 信物链实体访问权限更新
        所有者/使用者/观察者权限更新
        Summary: 信物链实体访问权限更新
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.UpdateThingsdidTenantResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.thingsdid.tenant.update', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def load_tsm_certificatetsm(
        self,
        request: bot_models.LoadTsmCertificatetsmRequest,
    ) -> bot_models.LoadTsmCertificatetsmResponse:
        """
        Description: LoadCertificateTSMCmd，仅限内部使用api
        Summary: TSM迁移内部使用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.load_tsm_certificatetsm_ex(request, headers, runtime)

    async def load_tsm_certificatetsm_async(
        self,
        request: bot_models.LoadTsmCertificatetsmRequest,
    ) -> bot_models.LoadTsmCertificatetsmResponse:
        """
        Description: LoadCertificateTSMCmd，仅限内部使用api
        Summary: TSM迁移内部使用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.load_tsm_certificatetsm_ex_async(request, headers, runtime)

    def load_tsm_certificatetsm_ex(
        self,
        request: bot_models.LoadTsmCertificatetsmRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.LoadTsmCertificatetsmResponse:
        """
        Description: LoadCertificateTSMCmd，仅限内部使用api
        Summary: TSM迁移内部使用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.LoadTsmCertificatetsmResponse(),
            self.do_request('1.0', 'blockchain.bot.tsm.certificatetsm.load', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def load_tsm_certificatetsm_ex_async(
        self,
        request: bot_models.LoadTsmCertificatetsmRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.LoadTsmCertificatetsmResponse:
        """
        Description: LoadCertificateTSMCmd，仅限内部使用api
        Summary: TSM迁移内部使用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.LoadTsmCertificatetsmResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.tsm.certificatetsm.load', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def load_tsm_resourcefile(
        self,
        request: bot_models.LoadTsmResourcefileRequest,
    ) -> bot_models.LoadTsmResourcefileResponse:
        """
        Description: TSM迁移内部使用
        Summary: loadResourceFile
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.load_tsm_resourcefile_ex(request, headers, runtime)

    async def load_tsm_resourcefile_async(
        self,
        request: bot_models.LoadTsmResourcefileRequest,
    ) -> bot_models.LoadTsmResourcefileResponse:
        """
        Description: TSM迁移内部使用
        Summary: loadResourceFile
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.load_tsm_resourcefile_ex_async(request, headers, runtime)

    def load_tsm_resourcefile_ex(
        self,
        request: bot_models.LoadTsmResourcefileRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.LoadTsmResourcefileResponse:
        """
        Description: TSM迁移内部使用
        Summary: loadResourceFile
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.LoadTsmResourcefileResponse(),
            self.do_request('1.0', 'blockchain.bot.tsm.resourcefile.load', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def load_tsm_resourcefile_ex_async(
        self,
        request: bot_models.LoadTsmResourcefileRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.LoadTsmResourcefileResponse:
        """
        Description: TSM迁移内部使用
        Summary: loadResourceFile
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.LoadTsmResourcefileResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.tsm.resourcefile.load', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def start_tlsnotary_task(
        self,
        request: bot_models.StartTlsnotaryTaskRequest,
    ) -> bot_models.StartTlsnotaryTaskResponse:
        """
        Description: 触发tlsnotary文件认证任务
        Summary: 触发tlsnotary文件认证任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.start_tlsnotary_task_ex(request, headers, runtime)

    async def start_tlsnotary_task_async(
        self,
        request: bot_models.StartTlsnotaryTaskRequest,
    ) -> bot_models.StartTlsnotaryTaskResponse:
        """
        Description: 触发tlsnotary文件认证任务
        Summary: 触发tlsnotary文件认证任务
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.start_tlsnotary_task_ex_async(request, headers, runtime)

    def start_tlsnotary_task_ex(
        self,
        request: bot_models.StartTlsnotaryTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartTlsnotaryTaskResponse:
        """
        Description: 触发tlsnotary文件认证任务
        Summary: 触发tlsnotary文件认证任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartTlsnotaryTaskResponse(),
            self.do_request('1.0', 'blockchain.bot.tlsnotary.task.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def start_tlsnotary_task_ex_async(
        self,
        request: bot_models.StartTlsnotaryTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.StartTlsnotaryTaskResponse:
        """
        Description: 触发tlsnotary文件认证任务
        Summary: 触发tlsnotary文件认证任务
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.StartTlsnotaryTaskResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.tlsnotary.task.start', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_tlsnotary_task(
        self,
        request: bot_models.QueryTlsnotaryTaskRequest,
    ) -> bot_models.QueryTlsnotaryTaskResponse:
        """
        Description: 查询tlsnotary文件认证任务结果
        Summary: 查询tlsnotary文件认证任务结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_tlsnotary_task_ex(request, headers, runtime)

    async def query_tlsnotary_task_async(
        self,
        request: bot_models.QueryTlsnotaryTaskRequest,
    ) -> bot_models.QueryTlsnotaryTaskResponse:
        """
        Description: 查询tlsnotary文件认证任务结果
        Summary: 查询tlsnotary文件认证任务结果
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_tlsnotary_task_ex_async(request, headers, runtime)

    def query_tlsnotary_task_ex(
        self,
        request: bot_models.QueryTlsnotaryTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTlsnotaryTaskResponse:
        """
        Description: 查询tlsnotary文件认证任务结果
        Summary: 查询tlsnotary文件认证任务结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTlsnotaryTaskResponse(),
            self.do_request('1.0', 'blockchain.bot.tlsnotary.task.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_tlsnotary_task_ex_async(
        self,
        request: bot_models.QueryTlsnotaryTaskRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.QueryTlsnotaryTaskResponse:
        """
        Description: 查询tlsnotary文件认证任务结果
        Summary: 查询tlsnotary文件认证任务结果
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.QueryTlsnotaryTaskResponse(),
            await self.do_request_async('1.0', 'blockchain.bot.tlsnotary.task.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_antcloud_gatewayx_file_upload(
        self,
        request: bot_models.CreateAntcloudGatewayxFileUploadRequest,
    ) -> bot_models.CreateAntcloudGatewayxFileUploadResponse:
        """
        Description: 创建HTTP PUT提交的文件上传
        Summary: 文件上传创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_antcloud_gatewayx_file_upload_ex(request, headers, runtime)

    async def create_antcloud_gatewayx_file_upload_async(
        self,
        request: bot_models.CreateAntcloudGatewayxFileUploadRequest,
    ) -> bot_models.CreateAntcloudGatewayxFileUploadResponse:
        """
        Description: 创建HTTP PUT提交的文件上传
        Summary: 文件上传创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_antcloud_gatewayx_file_upload_ex_async(request, headers, runtime)

    def create_antcloud_gatewayx_file_upload_ex(
        self,
        request: bot_models.CreateAntcloudGatewayxFileUploadRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateAntcloudGatewayxFileUploadResponse:
        """
        Description: 创建HTTP PUT提交的文件上传
        Summary: 文件上传创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateAntcloudGatewayxFileUploadResponse(),
            self.do_request('1.0', 'antcloud.gatewayx.file.upload.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_antcloud_gatewayx_file_upload_ex_async(
        self,
        request: bot_models.CreateAntcloudGatewayxFileUploadRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> bot_models.CreateAntcloudGatewayxFileUploadResponse:
        """
        Description: 创建HTTP PUT提交的文件上传
        Summary: 文件上传创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            bot_models.CreateAntcloudGatewayxFileUploadResponse(),
            await self.do_request_async('1.0', 'antcloud.gatewayx.file.upload.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )
