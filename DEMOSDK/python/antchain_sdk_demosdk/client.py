# -*- coding: utf-8 -*-
# This file is auto-generated, don't edit it. Thanks.
import time

from Tea.exceptions import TeaException, UnretryableException
from Tea.request import TeaRequest
from Tea.core import TeaCore
from antchain_alipay_util.antchain_utils import AntchainUtils
from typing import Dict

from antchain_sdk_demosdk import models as demosdk_models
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
        config: demosdk_models.Config,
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
            # test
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
                    'sdk_version': '1.3.77',
                    '_prod_code': 'DEMOSDK',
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
            # test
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
                    'sdk_version': '1.3.77',
                    '_prod_code': 'DEMOSDK',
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

    def query_alltest_api(
        self,
        request: demosdk_models.QueryAlltestApiRequest,
    ) -> demosdk_models.QueryAlltestApiResponse:
        """
        Description: a
        Summary: a
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_alltest_api_ex(request, headers, runtime)

    async def query_alltest_api_async(
        self,
        request: demosdk_models.QueryAlltestApiRequest,
    ) -> demosdk_models.QueryAlltestApiResponse:
        """
        Description: a
        Summary: a
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_alltest_api_ex_async(request, headers, runtime)

    def query_alltest_api_ex(
        self,
        request: demosdk_models.QueryAlltestApiRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryAlltestApiResponse:
        """
        Description: a
        Summary: a
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryAlltestApiResponse(),
            self.do_request('1.0', 'antchain.demosdk.alltest.api.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_alltest_api_ex_async(
        self,
        request: demosdk_models.QueryAlltestApiRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryAlltestApiResponse:
        """
        Description: a
        Summary: a
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryAlltestApiResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.alltest.api.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def type_mcp_response(
        self,
        request: demosdk_models.TypeMcpResponseRequest,
    ) -> demosdk_models.TypeMcpResponseResponse:
        """
        Description: mcp入参类型验证
        Summary: mcp入参类型验证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.type_mcp_response_ex(request, headers, runtime)

    async def type_mcp_response_async(
        self,
        request: demosdk_models.TypeMcpResponseRequest,
    ) -> demosdk_models.TypeMcpResponseResponse:
        """
        Description: mcp入参类型验证
        Summary: mcp入参类型验证
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.type_mcp_response_ex_async(request, headers, runtime)

    def type_mcp_response_ex(
        self,
        request: demosdk_models.TypeMcpResponseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.TypeMcpResponseResponse:
        """
        Description: mcp入参类型验证
        Summary: mcp入参类型验证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.TypeMcpResponseResponse(),
            self.do_request('1.0', 'antchain.demosdk.mcp.response.type', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def type_mcp_response_ex_async(
        self,
        request: demosdk_models.TypeMcpResponseRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.TypeMcpResponseResponse:
        """
        Description: mcp入参类型验证
        Summary: mcp入参类型验证
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.TypeMcpResponseResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.mcp.response.type', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def dfff_axxx_ddcc(
        self,
        request: demosdk_models.DfffAxxxDdccRequest,
    ) -> demosdk_models.DfffAxxxDdccResponse:
        """
        Description: 未发布的接口订正L4
        Summary: 未发布的接口订正L4
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.dfff_axxx_ddcc_ex(request, headers, runtime)

    async def dfff_axxx_ddcc_async(
        self,
        request: demosdk_models.DfffAxxxDdccRequest,
    ) -> demosdk_models.DfffAxxxDdccResponse:
        """
        Description: 未发布的接口订正L4
        Summary: 未发布的接口订正L4
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.dfff_axxx_ddcc_ex_async(request, headers, runtime)

    def dfff_axxx_ddcc_ex(
        self,
        request: demosdk_models.DfffAxxxDdccRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.DfffAxxxDdccResponse:
        """
        Description: 未发布的接口订正L4
        Summary: 未发布的接口订正L4
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.DfffAxxxDdccResponse(),
            self.do_request('1.0', 'antchain.demosdk.axxx.ddcc.dfff', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def dfff_axxx_ddcc_ex_async(
        self,
        request: demosdk_models.DfffAxxxDdccRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.DfffAxxxDdccResponse:
        """
        Description: 未发布的接口订正L4
        Summary: 未发布的接口订正L4
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.DfffAxxxDdccResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.axxx.ddcc.dfff', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def apia_plugin_create(
        self,
        request: demosdk_models.ApiaPluginCreateRequest,
    ) -> demosdk_models.ApiaPluginCreateResponse:
        """
        Description: 这是plugin创建的接口A
        Summary: 这是plugin创建的接口A
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.apia_plugin_create_ex(request, headers, runtime)

    async def apia_plugin_create_async(
        self,
        request: demosdk_models.ApiaPluginCreateRequest,
    ) -> demosdk_models.ApiaPluginCreateResponse:
        """
        Description: 这是plugin创建的接口A
        Summary: 这是plugin创建的接口A
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.apia_plugin_create_ex_async(request, headers, runtime)

    def apia_plugin_create_ex(
        self,
        request: demosdk_models.ApiaPluginCreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ApiaPluginCreateResponse:
        """
        Description: 这是plugin创建的接口A
        Summary: 这是plugin创建的接口A
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ApiaPluginCreateResponse(),
            self.do_request('1.0', 'antchain.demosdk.plugin.create.apia', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def apia_plugin_create_ex_async(
        self,
        request: demosdk_models.ApiaPluginCreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ApiaPluginCreateResponse:
        """
        Description: 这是plugin创建的接口A
        Summary: 这是plugin创建的接口A
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ApiaPluginCreateResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.plugin.create.apia', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def apib_plugin_create(
        self,
        request: demosdk_models.ApibPluginCreateRequest,
    ) -> demosdk_models.ApibPluginCreateResponse:
        """
        Description: 这是plugin创建的接口B
        Summary: 这是plugin创建的接口B
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.apib_plugin_create_ex(request, headers, runtime)

    async def apib_plugin_create_async(
        self,
        request: demosdk_models.ApibPluginCreateRequest,
    ) -> demosdk_models.ApibPluginCreateResponse:
        """
        Description: 这是plugin创建的接口B
        Summary: 这是plugin创建的接口B
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.apib_plugin_create_ex_async(request, headers, runtime)

    def apib_plugin_create_ex(
        self,
        request: demosdk_models.ApibPluginCreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ApibPluginCreateResponse:
        """
        Description: 这是plugin创建的接口B
        Summary: 这是plugin创建的接口B
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = demosdk_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antchain.demosdk.plugin.create.apib',
                file_name=request.file_object_name
            )
            upload_resp = self.create_antcloud_gatewayx_file_upload_ex(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                apib_plugin_create_response = demosdk_models.ApibPluginCreateResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return apib_plugin_create_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            AntchainUtils.put_object(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ApibPluginCreateResponse(),
            self.do_request('1.0', 'antchain.demosdk.plugin.create.apib', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def apib_plugin_create_ex_async(
        self,
        request: demosdk_models.ApibPluginCreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ApibPluginCreateResponse:
        """
        Description: 这是plugin创建的接口B
        Summary: 这是plugin创建的接口B
        """
        if not UtilClient.is_unset(request.file_object):
            upload_req = demosdk_models.CreateAntcloudGatewayxFileUploadRequest(
                auth_token=request.auth_token,
                api_code='antchain.demosdk.plugin.create.apib',
                file_name=request.file_object_name
            )
            upload_resp = await self.create_antcloud_gatewayx_file_upload_ex_async(upload_req, headers, runtime)
            if not AntchainUtils.is_success(upload_resp.result_code, 'ok'):
                apib_plugin_create_response = demosdk_models.ApibPluginCreateResponse(
                    req_msg_id=upload_resp.req_msg_id,
                    result_code=upload_resp.result_code,
                    result_msg=upload_resp.result_msg
                )
                return apib_plugin_create_response
            upload_headers = AntchainUtils.parse_upload_headers(upload_resp.upload_headers)
            await AntchainUtils.put_object_async(request.file_object, upload_headers, upload_resp.upload_url)
            request.file_id = upload_resp.file_id
            request.file_object = None
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ApibPluginCreateResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.plugin.create.apib', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def apic_plugin_create(
        self,
        request: demosdk_models.ApicPluginCreateRequest,
    ) -> demosdk_models.ApicPluginCreateResponse:
        """
        Description: plugin创建接口C
        Summary: plugin创建接口C
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.apic_plugin_create_ex(request, headers, runtime)

    async def apic_plugin_create_async(
        self,
        request: demosdk_models.ApicPluginCreateRequest,
    ) -> demosdk_models.ApicPluginCreateResponse:
        """
        Description: plugin创建接口C
        Summary: plugin创建接口C
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.apic_plugin_create_ex_async(request, headers, runtime)

    def apic_plugin_create_ex(
        self,
        request: demosdk_models.ApicPluginCreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ApicPluginCreateResponse:
        """
        Description: plugin创建接口C
        Summary: plugin创建接口C
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ApicPluginCreateResponse(),
            self.do_request('1.0', 'antchain.demosdk.plugin.create.apic', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def apic_plugin_create_ex_async(
        self,
        request: demosdk_models.ApicPluginCreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ApicPluginCreateResponse:
        """
        Description: plugin创建接口C
        Summary: plugin创建接口C
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ApicPluginCreateResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.plugin.create.apic', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def asd_asdw_ddf(
        self,
        request: demosdk_models.AsdAsdwDdfRequest,
    ) -> demosdk_models.AsdAsdwDdfResponse:
        """
        Description: aaa
        Summary: aaa
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.asd_asdw_ddf_ex(request, headers, runtime)

    async def asd_asdw_ddf_async(
        self,
        request: demosdk_models.AsdAsdwDdfRequest,
    ) -> demosdk_models.AsdAsdwDdfResponse:
        """
        Description: aaa
        Summary: aaa
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.asd_asdw_ddf_ex_async(request, headers, runtime)

    def asd_asdw_ddf_ex(
        self,
        request: demosdk_models.AsdAsdwDdfRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.AsdAsdwDdfResponse:
        """
        Description: aaa
        Summary: aaa
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.AsdAsdwDdfResponse(),
            self.do_request('1.0', 'antchain.demosdk.asdw.ddf.asd', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def asd_asdw_ddf_ex_async(
        self,
        request: demosdk_models.AsdAsdwDdfRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.AsdAsdwDdfResponse:
        """
        Description: aaa
        Summary: aaa
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.AsdAsdwDdfResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.asdw.ddf.asd', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def business_deployed_edit(
        self,
        request: demosdk_models.BusinessDeployedEditRequest,
    ) -> demosdk_models.BusinessDeployedEditResponse:
        """
        Description: 已部署的接口订正L4
        Summary: 已部署的接口订正L4
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.business_deployed_edit_ex(request, headers, runtime)

    async def business_deployed_edit_async(
        self,
        request: demosdk_models.BusinessDeployedEditRequest,
    ) -> demosdk_models.BusinessDeployedEditResponse:
        """
        Description: 已部署的接口订正L4
        Summary: 已部署的接口订正L4
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.business_deployed_edit_ex_async(request, headers, runtime)

    def business_deployed_edit_ex(
        self,
        request: demosdk_models.BusinessDeployedEditRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.BusinessDeployedEditResponse:
        """
        Description: 已部署的接口订正L4
        Summary: 已部署的接口订正L4
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.BusinessDeployedEditResponse(),
            self.do_request('1.0', 'antchain.demosdk.deployed.edit.business', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def business_deployed_edit_ex_async(
        self,
        request: demosdk_models.BusinessDeployedEditRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.BusinessDeployedEditResponse:
        """
        Description: 已部署的接口订正L4
        Summary: 已部署的接口订正L4
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.BusinessDeployedEditResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.deployed.edit.business', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def ssd_aaa_ssdf(
        self,
        request: demosdk_models.SsdAaaSsdfRequest,
    ) -> demosdk_models.SsdAaaSsdfResponse:
        """
        Description: aaa
        Summary: aaa
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.ssd_aaa_ssdf_ex(request, headers, runtime)

    async def ssd_aaa_ssdf_async(
        self,
        request: demosdk_models.SsdAaaSsdfRequest,
    ) -> demosdk_models.SsdAaaSsdfResponse:
        """
        Description: aaa
        Summary: aaa
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.ssd_aaa_ssdf_ex_async(request, headers, runtime)

    def ssd_aaa_ssdf_ex(
        self,
        request: demosdk_models.SsdAaaSsdfRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.SsdAaaSsdfResponse:
        """
        Description: aaa
        Summary: aaa
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.SsdAaaSsdfResponse(),
            self.do_request('1.0', 'antchain.demosdk.aaa.ssdf.ssd', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def ssd_aaa_ssdf_ex_async(
        self,
        request: demosdk_models.SsdAaaSsdfRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.SsdAaaSsdfResponse:
        """
        Description: aaa
        Summary: aaa
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.SsdAaaSsdfResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.aaa.ssdf.ssd', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def coding_eidt_business(
        self,
        request: demosdk_models.CodingEidtBusinessRequest,
    ) -> demosdk_models.CodingEidtBusinessResponse:
        """
        Description: 未部署的接口订正L4
        Summary: 未部署的接口订正L4
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.coding_eidt_business_ex(request, headers, runtime)

    async def coding_eidt_business_async(
        self,
        request: demosdk_models.CodingEidtBusinessRequest,
    ) -> demosdk_models.CodingEidtBusinessResponse:
        """
        Description: 未部署的接口订正L4
        Summary: 未部署的接口订正L4
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.coding_eidt_business_ex_async(request, headers, runtime)

    def coding_eidt_business_ex(
        self,
        request: demosdk_models.CodingEidtBusinessRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.CodingEidtBusinessResponse:
        """
        Description: 未部署的接口订正L4
        Summary: 未部署的接口订正L4
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.CodingEidtBusinessResponse(),
            self.do_request('1.0', 'antchain.demosdk.eidt.business.coding', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def coding_eidt_business_ex_async(
        self,
        request: demosdk_models.CodingEidtBusinessRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.CodingEidtBusinessResponse:
        """
        Description: 未部署的接口订正L4
        Summary: 未部署的接口订正L4
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.CodingEidtBusinessResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.eidt.business.coding', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def test_struct_online(
        self,
        request: demosdk_models.TestStructOnlineRequest,
    ) -> demosdk_models.TestStructOnlineResponse:
        """
        Description: 用于结构体上线测试
        Summary: 用于结构体上线测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.test_struct_online_ex(request, headers, runtime)

    async def test_struct_online_async(
        self,
        request: demosdk_models.TestStructOnlineRequest,
    ) -> demosdk_models.TestStructOnlineResponse:
        """
        Description: 用于结构体上线测试
        Summary: 用于结构体上线测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.test_struct_online_ex_async(request, headers, runtime)

    def test_struct_online_ex(
        self,
        request: demosdk_models.TestStructOnlineRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.TestStructOnlineResponse:
        """
        Description: 用于结构体上线测试
        Summary: 用于结构体上线测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.TestStructOnlineResponse(),
            self.do_request('1.0', 'antchain.demosdk.struct.online.test', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def test_struct_online_ex_async(
        self,
        request: demosdk_models.TestStructOnlineRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.TestStructOnlineResponse:
        """
        Description: 用于结构体上线测试
        Summary: 用于结构体上线测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.TestStructOnlineResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.struct.online.test', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def testa_struct_create(
        self,
        request: demosdk_models.TestaStructCreateRequest,
    ) -> demosdk_models.TestaStructCreateResponse:
        """
        Description: 结构体测试·edit for test18
        Summary: 结构体测试·edit for test18
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.testa_struct_create_ex(request, headers, runtime)

    async def testa_struct_create_async(
        self,
        request: demosdk_models.TestaStructCreateRequest,
    ) -> demosdk_models.TestaStructCreateResponse:
        """
        Description: 结构体测试·edit for test18
        Summary: 结构体测试·edit for test18
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.testa_struct_create_ex_async(request, headers, runtime)

    def testa_struct_create_ex(
        self,
        request: demosdk_models.TestaStructCreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.TestaStructCreateResponse:
        """
        Description: 结构体测试·edit for test18
        Summary: 结构体测试·edit for test18
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.TestaStructCreateResponse(),
            self.do_request('1.0', 'antchain.demosdk.struct.create.testa', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def testa_struct_create_ex_async(
        self,
        request: demosdk_models.TestaStructCreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.TestaStructCreateResponse:
        """
        Description: 结构体测试·edit for test18
        Summary: 结构体测试·edit for test18
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.TestaStructCreateResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.struct.create.testa', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_aaa_sdk(
        self,
        request: demosdk_models.QueryAaaSdkRequest,
    ) -> demosdk_models.QueryAaaSdkResponse:
        """
        Description: 这是测试的
        Summary: 这是测试的
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_aaa_sdk_ex(request, headers, runtime)

    async def query_aaa_sdk_async(
        self,
        request: demosdk_models.QueryAaaSdkRequest,
    ) -> demosdk_models.QueryAaaSdkResponse:
        """
        Description: 这是测试的
        Summary: 这是测试的
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_aaa_sdk_ex_async(request, headers, runtime)

    def query_aaa_sdk_ex(
        self,
        request: demosdk_models.QueryAaaSdkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryAaaSdkResponse:
        """
        Description: 这是测试的
        Summary: 这是测试的
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryAaaSdkResponse(),
            self.do_request('1.0', 'antchain.demosdk.aaa.sdk.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_aaa_sdk_ex_async(
        self,
        request: demosdk_models.QueryAaaSdkRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryAaaSdkResponse:
        """
        Description: 这是测试的
        Summary: 这是测试的
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryAaaSdkResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.aaa.sdk.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_multi_cciu(
        self,
        request: demosdk_models.QueryMultiCciuRequest,
    ) -> demosdk_models.QueryMultiCciuResponse:
        """
        Description: 已发布的接口订正L4
        Summary: 已发布的接口订正L4
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_multi_cciu_ex(request, headers, runtime)

    async def query_multi_cciu_async(
        self,
        request: demosdk_models.QueryMultiCciuRequest,
    ) -> demosdk_models.QueryMultiCciuResponse:
        """
        Description: 已发布的接口订正L4
        Summary: 已发布的接口订正L4
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_multi_cciu_ex_async(request, headers, runtime)

    def query_multi_cciu_ex(
        self,
        request: demosdk_models.QueryMultiCciuRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryMultiCciuResponse:
        """
        Description: 已发布的接口订正L4
        Summary: 已发布的接口订正L4
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryMultiCciuResponse(),
            self.do_request('1.0', 'antchain.demosdk.multi.cciu.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_multi_cciu_ex_async(
        self,
        request: demosdk_models.QueryMultiCciuRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryMultiCciuResponse:
        """
        Description: 已发布的接口订正L4
        Summary: 已发布的接口订正L4
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryMultiCciuResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.multi.cciu.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iam_test(
        self,
        request: demosdk_models.QueryIamTestRequest,
    ) -> demosdk_models.QueryIamTestResponse:
        """
        Description: a
        Summary: a
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iam_test_ex(request, headers, runtime)

    async def query_iam_test_async(
        self,
        request: demosdk_models.QueryIamTestRequest,
    ) -> demosdk_models.QueryIamTestResponse:
        """
        Description: a
        Summary: a
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iam_test_ex_async(request, headers, runtime)

    def query_iam_test_ex(
        self,
        request: demosdk_models.QueryIamTestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryIamTestResponse:
        """
        Description: a
        Summary: a
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryIamTestResponse(),
            self.do_request('1.0', 'antchain.demosdk.iam.test.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iam_test_ex_async(
        self,
        request: demosdk_models.QueryIamTestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryIamTestResponse:
        """
        Description: a
        Summary: a
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryIamTestResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.iam.test.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def test_iam_synchronous(
        self,
        request: demosdk_models.TestIamSynchronousRequest,
    ) -> demosdk_models.TestIamSynchronousResponse:
        """
        Description: iam同步测试
        Summary: iam同步测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.test_iam_synchronous_ex(request, headers, runtime)

    async def test_iam_synchronous_async(
        self,
        request: demosdk_models.TestIamSynchronousRequest,
    ) -> demosdk_models.TestIamSynchronousResponse:
        """
        Description: iam同步测试
        Summary: iam同步测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.test_iam_synchronous_ex_async(request, headers, runtime)

    def test_iam_synchronous_ex(
        self,
        request: demosdk_models.TestIamSynchronousRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.TestIamSynchronousResponse:
        """
        Description: iam同步测试
        Summary: iam同步测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.TestIamSynchronousResponse(),
            self.do_request('1.0', 'antchain.demosdk.iam.synchronous.test', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def test_iam_synchronous_ex_async(
        self,
        request: demosdk_models.TestIamSynchronousRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.TestIamSynchronousResponse:
        """
        Description: iam同步测试
        Summary: iam同步测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.TestIamSynchronousResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.iam.synchronous.test', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def iam_iam_iam(
        self,
        request: demosdk_models.IamIamIamRequest,
    ) -> demosdk_models.IamIamIamResponse:
        """
        Description: iam同步测试
        Summary: iam同步测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.iam_iam_iam_ex(request, headers, runtime)

    async def iam_iam_iam_async(
        self,
        request: demosdk_models.IamIamIamRequest,
    ) -> demosdk_models.IamIamIamResponse:
        """
        Description: iam同步测试
        Summary: iam同步测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.iam_iam_iam_ex_async(request, headers, runtime)

    def iam_iam_iam_ex(
        self,
        request: demosdk_models.IamIamIamRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.IamIamIamResponse:
        """
        Description: iam同步测试
        Summary: iam同步测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.IamIamIamResponse(),
            self.do_request('1.0', 'antchain.demosdk.iam.iam.iam', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def iam_iam_iam_ex_async(
        self,
        request: demosdk_models.IamIamIamRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.IamIamIamResponse:
        """
        Description: iam同步测试
        Summary: iam同步测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.IamIamIamResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.iam.iam.iam', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def test_iam_push(
        self,
        request: demosdk_models.TestIamPushRequest,
    ) -> demosdk_models.TestIamPushResponse:
        """
        Description: iam推送测试
        Summary: iam推送测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.test_iam_push_ex(request, headers, runtime)

    async def test_iam_push_async(
        self,
        request: demosdk_models.TestIamPushRequest,
    ) -> demosdk_models.TestIamPushResponse:
        """
        Description: iam推送测试
        Summary: iam推送测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.test_iam_push_ex_async(request, headers, runtime)

    def test_iam_push_ex(
        self,
        request: demosdk_models.TestIamPushRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.TestIamPushResponse:
        """
        Description: iam推送测试
        Summary: iam推送测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.TestIamPushResponse(),
            self.do_request('1.0', 'antchain.demosdk.iam.push.test', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def test_iam_push_ex_async(
        self,
        request: demosdk_models.TestIamPushRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.TestIamPushResponse:
        """
        Description: iam推送测试
        Summary: iam推送测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.TestIamPushResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.iam.push.test', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_iam_push(
        self,
        request: demosdk_models.QueryIamPushRequest,
    ) -> demosdk_models.QueryIamPushResponse:
        """
        Description: test
        Summary: test
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_iam_push_ex(request, headers, runtime)

    async def query_iam_push_async(
        self,
        request: demosdk_models.QueryIamPushRequest,
    ) -> demosdk_models.QueryIamPushResponse:
        """
        Description: test
        Summary: test
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_iam_push_ex_async(request, headers, runtime)

    def query_iam_push_ex(
        self,
        request: demosdk_models.QueryIamPushRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryIamPushResponse:
        """
        Description: test
        Summary: test
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryIamPushResponse(),
            self.do_request('1.0', 'antchain.demosdk.iam.push.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_iam_push_ex_async(
        self,
        request: demosdk_models.QueryIamPushRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryIamPushResponse:
        """
        Description: test
        Summary: test
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryIamPushResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.iam.push.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def iam_apipush_for(
        self,
        request: demosdk_models.IamApipushForRequest,
    ) -> demosdk_models.IamApipushForResponse:
        """
        Description: test
        Summary: test
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.iam_apipush_for_ex(request, headers, runtime)

    async def iam_apipush_for_async(
        self,
        request: demosdk_models.IamApipushForRequest,
    ) -> demosdk_models.IamApipushForResponse:
        """
        Description: test
        Summary: test
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.iam_apipush_for_ex_async(request, headers, runtime)

    def iam_apipush_for_ex(
        self,
        request: demosdk_models.IamApipushForRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.IamApipushForResponse:
        """
        Description: test
        Summary: test
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.IamApipushForResponse(),
            self.do_request('1.0', 'antchain.demosdk.apipush.for.iam', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def iam_apipush_for_ex_async(
        self,
        request: demosdk_models.IamApipushForRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.IamApipushForResponse:
        """
        Description: test
        Summary: test
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.IamApipushForResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.apipush.for.iam', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def config_query_api(
        self,
        request: demosdk_models.ConfigQueryApiRequest,
    ) -> demosdk_models.ConfigQueryApiResponse:
        """
        Description: queryApiConfig接口优化
        Summary: queryApiConfig接口优化
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.config_query_api_ex(request, headers, runtime)

    async def config_query_api_async(
        self,
        request: demosdk_models.ConfigQueryApiRequest,
    ) -> demosdk_models.ConfigQueryApiResponse:
        """
        Description: queryApiConfig接口优化
        Summary: queryApiConfig接口优化
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.config_query_api_ex_async(request, headers, runtime)

    def config_query_api_ex(
        self,
        request: demosdk_models.ConfigQueryApiRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ConfigQueryApiResponse:
        """
        Description: queryApiConfig接口优化
        Summary: queryApiConfig接口优化
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ConfigQueryApiResponse(),
            self.do_request('1.0', 'antchain.demosdk.query.api.config', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def config_query_api_ex_async(
        self,
        request: demosdk_models.ConfigQueryApiRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ConfigQueryApiResponse:
        """
        Description: queryApiConfig接口优化
        Summary: queryApiConfig接口优化
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ConfigQueryApiResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.query.api.config', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def ssss_qaads_wwwd(
        self,
        request: demosdk_models.SsssQaadsWwwdRequest,
    ) -> demosdk_models.SsssQaadsWwwdResponse:
        """
        Description: test
        Summary: test
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.ssss_qaads_wwwd_ex(request, headers, runtime)

    async def ssss_qaads_wwwd_async(
        self,
        request: demosdk_models.SsssQaadsWwwdRequest,
    ) -> demosdk_models.SsssQaadsWwwdResponse:
        """
        Description: test
        Summary: test
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.ssss_qaads_wwwd_ex_async(request, headers, runtime)

    def ssss_qaads_wwwd_ex(
        self,
        request: demosdk_models.SsssQaadsWwwdRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.SsssQaadsWwwdResponse:
        """
        Description: test
        Summary: test
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.SsssQaadsWwwdResponse(),
            self.do_request('1.0', 'antchain.demosdk.qaads.wwwd.ssss', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def ssss_qaads_wwwd_ex_async(
        self,
        request: demosdk_models.SsssQaadsWwwdRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.SsssQaadsWwwdResponse:
        """
        Description: test
        Summary: test
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.SsssQaadsWwwdResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.qaads.wwwd.ssss', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def apia_cli_autocreate(
        self,
        request: demosdk_models.ApiaCliAutocreateRequest,
    ) -> demosdk_models.ApiaCliAutocreateResponse:
        """
        Description: 这是cli自动创建的接口
        Summary: 这是cli自动创建的接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.apia_cli_autocreate_ex(request, headers, runtime)

    async def apia_cli_autocreate_async(
        self,
        request: demosdk_models.ApiaCliAutocreateRequest,
    ) -> demosdk_models.ApiaCliAutocreateResponse:
        """
        Description: 这是cli自动创建的接口
        Summary: 这是cli自动创建的接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.apia_cli_autocreate_ex_async(request, headers, runtime)

    def apia_cli_autocreate_ex(
        self,
        request: demosdk_models.ApiaCliAutocreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ApiaCliAutocreateResponse:
        """
        Description: 这是cli自动创建的接口
        Summary: 这是cli自动创建的接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ApiaCliAutocreateResponse(),
            self.do_request('1.0', 'antchain.demosdk.cli.autocreate.apia', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def apia_cli_autocreate_ex_async(
        self,
        request: demosdk_models.ApiaCliAutocreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ApiaCliAutocreateResponse:
        """
        Description: 这是cli自动创建的接口
        Summary: 这是cli自动创建的接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ApiaCliAutocreateResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.cli.autocreate.apia', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def apia_aci_create(
        self,
        request: demosdk_models.ApiaAciCreateRequest,
    ) -> demosdk_models.ApiaAciCreateResponse:
        """
        Description: 自动化创建接口a
        Summary: 自动化创建接口a
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.apia_aci_create_ex(request, headers, runtime)

    async def apia_aci_create_async(
        self,
        request: demosdk_models.ApiaAciCreateRequest,
    ) -> demosdk_models.ApiaAciCreateResponse:
        """
        Description: 自动化创建接口a
        Summary: 自动化创建接口a
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.apia_aci_create_ex_async(request, headers, runtime)

    def apia_aci_create_ex(
        self,
        request: demosdk_models.ApiaAciCreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ApiaAciCreateResponse:
        """
        Description: 自动化创建接口a
        Summary: 自动化创建接口a
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ApiaAciCreateResponse(),
            self.do_request('1.0', 'antchain.demosdk.aci.create.apia', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def apia_aci_create_ex_async(
        self,
        request: demosdk_models.ApiaAciCreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ApiaAciCreateResponse:
        """
        Description: 自动化创建接口a
        Summary: 自动化创建接口a
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ApiaAciCreateResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.aci.create.apia', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def bind_aaa_bbb_ccc(
        self,
        request: demosdk_models.BindAaaBbbCccRequest,
    ) -> demosdk_models.BindAaaBbbCccResponse:
        """
        Description: 自动化测试创建test，请勿修改、删除
        Summary: 自动化测试创建test，请勿修改、删除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.bind_aaa_bbb_ccc_ex(request, headers, runtime)

    async def bind_aaa_bbb_ccc_async(
        self,
        request: demosdk_models.BindAaaBbbCccRequest,
    ) -> demosdk_models.BindAaaBbbCccResponse:
        """
        Description: 自动化测试创建test，请勿修改、删除
        Summary: 自动化测试创建test，请勿修改、删除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.bind_aaa_bbb_ccc_ex_async(request, headers, runtime)

    def bind_aaa_bbb_ccc_ex(
        self,
        request: demosdk_models.BindAaaBbbCccRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.BindAaaBbbCccResponse:
        """
        Description: 自动化测试创建test，请勿修改、删除
        Summary: 自动化测试创建test，请勿修改、删除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.BindAaaBbbCccResponse(),
            self.do_request('1.0', 'antchain.demosdk.aaa.bbb.ccc.bind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def bind_aaa_bbb_ccc_ex_async(
        self,
        request: demosdk_models.BindAaaBbbCccRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.BindAaaBbbCccResponse:
        """
        Description: 自动化测试创建test，请勿修改、删除
        Summary: 自动化测试创建test，请勿修改、删除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.BindAaaBbbCccResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.aaa.bbb.ccc.bind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_aaa_ccd(
        self,
        request: demosdk_models.QueryAaaCcdRequest,
    ) -> demosdk_models.QueryAaaCcdResponse:
        """
        Description: 自动化测试创建test，请勿修改、删除
        Summary: 自动化测试创建test，请勿修改、删除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_aaa_ccd_ex(request, headers, runtime)

    async def query_aaa_ccd_async(
        self,
        request: demosdk_models.QueryAaaCcdRequest,
    ) -> demosdk_models.QueryAaaCcdResponse:
        """
        Description: 自动化测试创建test，请勿修改、删除
        Summary: 自动化测试创建test，请勿修改、删除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_aaa_ccd_ex_async(request, headers, runtime)

    def query_aaa_ccd_ex(
        self,
        request: demosdk_models.QueryAaaCcdRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryAaaCcdResponse:
        """
        Description: 自动化测试创建test，请勿修改、删除
        Summary: 自动化测试创建test，请勿修改、删除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryAaaCcdResponse(),
            self.do_request('1.0', 'antchain.demosdk.aaa.ccd.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_aaa_ccd_ex_async(
        self,
        request: demosdk_models.QueryAaaCcdRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryAaaCcdResponse:
        """
        Description: 自动化测试创建test，请勿修改、删除
        Summary: 自动化测试创建test，请勿修改、删除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryAaaCcdResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.aaa.ccd.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def bind_xxx(
        self,
        request: demosdk_models.BindXxxRequest,
    ) -> demosdk_models.BindXxxResponse:
        """
        Description: 自动化测试创建test，请勿修改、删除
        Summary: 自动化测试创建test，请勿修改、删除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.bind_xxx_ex(request, headers, runtime)

    async def bind_xxx_async(
        self,
        request: demosdk_models.BindXxxRequest,
    ) -> demosdk_models.BindXxxResponse:
        """
        Description: 自动化测试创建test，请勿修改、删除
        Summary: 自动化测试创建test，请勿修改、删除
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.bind_xxx_ex_async(request, headers, runtime)

    def bind_xxx_ex(
        self,
        request: demosdk_models.BindXxxRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.BindXxxResponse:
        """
        Description: 自动化测试创建test，请勿修改、删除
        Summary: 自动化测试创建test，请勿修改、删除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.BindXxxResponse(),
            self.do_request('1.0', 'antchain.demosdk.xxx.bind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def bind_xxx_ex_async(
        self,
        request: demosdk_models.BindXxxRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.BindXxxResponse:
        """
        Description: 自动化测试创建test，请勿修改、删除
        Summary: 自动化测试创建test，请勿修改、删除
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.BindXxxResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.xxx.bind', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_txt(
        self,
        request: demosdk_models.QueryTxtRequest,
    ) -> demosdk_models.QueryTxtResponse:
        """
        Description: 测试api流程
        Summary: 测试api流程
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_txt_ex(request, headers, runtime)

    async def query_txt_async(
        self,
        request: demosdk_models.QueryTxtRequest,
    ) -> demosdk_models.QueryTxtResponse:
        """
        Description: 测试api流程
        Summary: 测试api流程
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_txt_ex_async(request, headers, runtime)

    def query_txt_ex(
        self,
        request: demosdk_models.QueryTxtRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryTxtResponse:
        """
        Description: 测试api流程
        Summary: 测试api流程
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryTxtResponse(),
            self.do_request('1.0', 'antchain.demosdk.txt.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_txt_ex_async(
        self,
        request: demosdk_models.QueryTxtRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryTxtResponse:
        """
        Description: 测试api流程
        Summary: 测试api流程
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryTxtResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.txt.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def list_txt(
        self,
        request: demosdk_models.ListTxtRequest,
    ) -> demosdk_models.ListTxtResponse:
        """
        Description: desc
        Summary: desc
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.list_txt_ex(request, headers, runtime)

    async def list_txt_async(
        self,
        request: demosdk_models.ListTxtRequest,
    ) -> demosdk_models.ListTxtResponse:
        """
        Description: desc
        Summary: desc
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.list_txt_ex_async(request, headers, runtime)

    def list_txt_ex(
        self,
        request: demosdk_models.ListTxtRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ListTxtResponse:
        """
        Description: desc
        Summary: desc
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ListTxtResponse(),
            self.do_request('1.0', 'antchain.demosdk.txt.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def list_txt_ex_async(
        self,
        request: demosdk_models.ListTxtRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ListTxtResponse:
        """
        Description: desc
        Summary: desc
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ListTxtResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.txt.list', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_workbench_test(
        self,
        request: demosdk_models.QueryWorkbenchTestRequest,
    ) -> demosdk_models.QueryWorkbenchTestResponse:
        """
        Description: 用于个人工作台二期测试使用测试test
        Summary: 用于个人工作台二期测试使用测试test
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_workbench_test_ex(request, headers, runtime)

    async def query_workbench_test_async(
        self,
        request: demosdk_models.QueryWorkbenchTestRequest,
    ) -> demosdk_models.QueryWorkbenchTestResponse:
        """
        Description: 用于个人工作台二期测试使用测试test
        Summary: 用于个人工作台二期测试使用测试test
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_workbench_test_ex_async(request, headers, runtime)

    def query_workbench_test_ex(
        self,
        request: demosdk_models.QueryWorkbenchTestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryWorkbenchTestResponse:
        """
        Description: 用于个人工作台二期测试使用测试test
        Summary: 用于个人工作台二期测试使用测试test
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryWorkbenchTestResponse(),
            self.do_request('1.0', 'antchain.demosdk.workbench.test.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_workbench_test_ex_async(
        self,
        request: demosdk_models.QueryWorkbenchTestRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryWorkbenchTestResponse:
        """
        Description: 用于个人工作台二期测试使用测试test
        Summary: 用于个人工作台二期测试使用测试test
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryWorkbenchTestResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.workbench.test.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_abcd_one(
        self,
        request: demosdk_models.ImportAbcdOneRequest,
    ) -> demosdk_models.ImportAbcdOneResponse:
        """
        Description: 个人工作台二期测试接口
        Summary: 个人工作台二期测试接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_abcd_one_ex(request, headers, runtime)

    async def import_abcd_one_async(
        self,
        request: demosdk_models.ImportAbcdOneRequest,
    ) -> demosdk_models.ImportAbcdOneResponse:
        """
        Description: 个人工作台二期测试接口
        Summary: 个人工作台二期测试接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_abcd_one_ex_async(request, headers, runtime)

    def import_abcd_one_ex(
        self,
        request: demosdk_models.ImportAbcdOneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ImportAbcdOneResponse:
        """
        Description: 个人工作台二期测试接口
        Summary: 个人工作台二期测试接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ImportAbcdOneResponse(),
            self.do_request('1.0', 'antchain.demosdk.abcd.one.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_abcd_one_ex_async(
        self,
        request: demosdk_models.ImportAbcdOneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ImportAbcdOneResponse:
        """
        Description: 个人工作台二期测试接口
        Summary: 个人工作台二期测试接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ImportAbcdOneResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.abcd.one.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def publish_workbench_one(
        self,
        request: demosdk_models.PublishWorkbenchOneRequest,
    ) -> demosdk_models.PublishWorkbenchOneResponse:
        """
        Description: 个人工作台测试使用
        Summary: 个人工作台测试使用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.publish_workbench_one_ex(request, headers, runtime)

    async def publish_workbench_one_async(
        self,
        request: demosdk_models.PublishWorkbenchOneRequest,
    ) -> demosdk_models.PublishWorkbenchOneResponse:
        """
        Description: 个人工作台测试使用
        Summary: 个人工作台测试使用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.publish_workbench_one_ex_async(request, headers, runtime)

    def publish_workbench_one_ex(
        self,
        request: demosdk_models.PublishWorkbenchOneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.PublishWorkbenchOneResponse:
        """
        Description: 个人工作台测试使用
        Summary: 个人工作台测试使用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.PublishWorkbenchOneResponse(),
            self.do_request('1.0', 'antchain.demosdk.workbench.one.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def publish_workbench_one_ex_async(
        self,
        request: demosdk_models.PublishWorkbenchOneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.PublishWorkbenchOneResponse:
        """
        Description: 个人工作台测试使用
        Summary: 个人工作台测试使用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.PublishWorkbenchOneResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.workbench.one.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def publish_workbench_two(
        self,
        request: demosdk_models.PublishWorkbenchTwoRequest,
    ) -> demosdk_models.PublishWorkbenchTwoResponse:
        """
        Description: 个人工作台测试
        Summary: 个人工作台测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.publish_workbench_two_ex(request, headers, runtime)

    async def publish_workbench_two_async(
        self,
        request: demosdk_models.PublishWorkbenchTwoRequest,
    ) -> demosdk_models.PublishWorkbenchTwoResponse:
        """
        Description: 个人工作台测试
        Summary: 个人工作台测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.publish_workbench_two_ex_async(request, headers, runtime)

    def publish_workbench_two_ex(
        self,
        request: demosdk_models.PublishWorkbenchTwoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.PublishWorkbenchTwoResponse:
        """
        Description: 个人工作台测试
        Summary: 个人工作台测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.PublishWorkbenchTwoResponse(),
            self.do_request('1.0', 'antchain.demosdk.workbench.two.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def publish_workbench_two_ex_async(
        self,
        request: demosdk_models.PublishWorkbenchTwoRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.PublishWorkbenchTwoResponse:
        """
        Description: 个人工作台测试
        Summary: 个人工作台测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.PublishWorkbenchTwoResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.workbench.two.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def publish_twice_one(
        self,
        request: demosdk_models.PublishTwiceOneRequest,
    ) -> demosdk_models.PublishTwiceOneResponse:
        """
        Description: 个人工作台二期预发测试1
        Summary: 个人工作台二期预发测试1
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.publish_twice_one_ex(request, headers, runtime)

    async def publish_twice_one_async(
        self,
        request: demosdk_models.PublishTwiceOneRequest,
    ) -> demosdk_models.PublishTwiceOneResponse:
        """
        Description: 个人工作台二期预发测试1
        Summary: 个人工作台二期预发测试1
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.publish_twice_one_ex_async(request, headers, runtime)

    def publish_twice_one_ex(
        self,
        request: demosdk_models.PublishTwiceOneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.PublishTwiceOneResponse:
        """
        Description: 个人工作台二期预发测试1
        Summary: 个人工作台二期预发测试1
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.PublishTwiceOneResponse(),
            self.do_request('1.0', 'antchain.demosdk.twice.one.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def publish_twice_one_ex_async(
        self,
        request: demosdk_models.PublishTwiceOneRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.PublishTwiceOneResponse:
        """
        Description: 个人工作台二期预发测试1
        Summary: 个人工作台二期预发测试1
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.PublishTwiceOneResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.twice.one.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def import_twice_three(
        self,
        request: demosdk_models.ImportTwiceThreeRequest,
    ) -> demosdk_models.ImportTwiceThreeResponse:
        """
        Description: 个人工作台二期预发测试
        Summary: 个人工作台二期预发测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.import_twice_three_ex(request, headers, runtime)

    async def import_twice_three_async(
        self,
        request: demosdk_models.ImportTwiceThreeRequest,
    ) -> demosdk_models.ImportTwiceThreeResponse:
        """
        Description: 个人工作台二期预发测试
        Summary: 个人工作台二期预发测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.import_twice_three_ex_async(request, headers, runtime)

    def import_twice_three_ex(
        self,
        request: demosdk_models.ImportTwiceThreeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ImportTwiceThreeResponse:
        """
        Description: 个人工作台二期预发测试
        Summary: 个人工作台二期预发测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ImportTwiceThreeResponse(),
            self.do_request('1.0', 'antchain.demosdk.twice.three.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def import_twice_three_ex_async(
        self,
        request: demosdk_models.ImportTwiceThreeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ImportTwiceThreeResponse:
        """
        Description: 个人工作台二期预发测试
        Summary: 个人工作台二期预发测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ImportTwiceThreeResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.twice.three.import', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def publish_workbench_three(
        self,
        request: demosdk_models.PublishWorkbenchThreeRequest,
    ) -> demosdk_models.PublishWorkbenchThreeResponse:
        """
        Description: 个人工作台测试使用
        Summary: 个人工作台测试使用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.publish_workbench_three_ex(request, headers, runtime)

    async def publish_workbench_three_async(
        self,
        request: demosdk_models.PublishWorkbenchThreeRequest,
    ) -> demosdk_models.PublishWorkbenchThreeResponse:
        """
        Description: 个人工作台测试使用
        Summary: 个人工作台测试使用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.publish_workbench_three_ex_async(request, headers, runtime)

    def publish_workbench_three_ex(
        self,
        request: demosdk_models.PublishWorkbenchThreeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.PublishWorkbenchThreeResponse:
        """
        Description: 个人工作台测试使用
        Summary: 个人工作台测试使用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.PublishWorkbenchThreeResponse(),
            self.do_request('1.0', 'antchain.demosdk.workbench.three.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def publish_workbench_three_ex_async(
        self,
        request: demosdk_models.PublishWorkbenchThreeRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.PublishWorkbenchThreeResponse:
        """
        Description: 个人工作台测试使用
        Summary: 个人工作台测试使用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.PublishWorkbenchThreeResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.workbench.three.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def publish_workbench_four(
        self,
        request: demosdk_models.PublishWorkbenchFourRequest,
    ) -> demosdk_models.PublishWorkbenchFourResponse:
        """
        Description: 个人工作台测试使用
        Summary: 个人工作台测试使用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.publish_workbench_four_ex(request, headers, runtime)

    async def publish_workbench_four_async(
        self,
        request: demosdk_models.PublishWorkbenchFourRequest,
    ) -> demosdk_models.PublishWorkbenchFourResponse:
        """
        Description: 个人工作台测试使用
        Summary: 个人工作台测试使用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.publish_workbench_four_ex_async(request, headers, runtime)

    def publish_workbench_four_ex(
        self,
        request: demosdk_models.PublishWorkbenchFourRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.PublishWorkbenchFourResponse:
        """
        Description: 个人工作台测试使用
        Summary: 个人工作台测试使用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.PublishWorkbenchFourResponse(),
            self.do_request('1.0', 'antchain.demosdk.workbench.four.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def publish_workbench_four_ex_async(
        self,
        request: demosdk_models.PublishWorkbenchFourRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.PublishWorkbenchFourResponse:
        """
        Description: 个人工作台测试使用
        Summary: 个人工作台测试使用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.PublishWorkbenchFourResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.workbench.four.publish', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_aaa_qqq(
        self,
        request: demosdk_models.QueryAaaQqqRequest,
    ) -> demosdk_models.QueryAaaQqqResponse:
        """
        Description: AAAA
        Summary: AAAA
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_aaa_qqq_ex(request, headers, runtime)

    async def query_aaa_qqq_async(
        self,
        request: demosdk_models.QueryAaaQqqRequest,
    ) -> demosdk_models.QueryAaaQqqResponse:
        """
        Description: AAAA
        Summary: AAAA
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_aaa_qqq_ex_async(request, headers, runtime)

    def query_aaa_qqq_ex(
        self,
        request: demosdk_models.QueryAaaQqqRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryAaaQqqResponse:
        """
        Description: AAAA
        Summary: AAAA
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryAaaQqqResponse(),
            self.do_request('1.0', 'antchain.demosdk.aaa.qqq.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_aaa_qqq_ex_async(
        self,
        request: demosdk_models.QueryAaaQqqRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.QueryAaaQqqResponse:
        """
        Description: AAAA
        Summary: AAAA
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.QueryAaaQqqResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.aaa.qqq.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def c_ab(
        self,
        request: demosdk_models.CABRequest,
    ) -> demosdk_models.CABResponse:
        """
        Description: a
        Summary: a
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.c_abex(request, headers, runtime)

    async def c_ab_async(
        self,
        request: demosdk_models.CABRequest,
    ) -> demosdk_models.CABResponse:
        """
        Description: a
        Summary: a
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.c_abex_async(request, headers, runtime)

    def c_abex(
        self,
        request: demosdk_models.CABRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.CABResponse:
        """
        Description: a
        Summary: a
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.CABResponse(),
            self.do_request('1.0', 'antchain.demosdk.a.b.c', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def c_abex_async(
        self,
        request: demosdk_models.CABRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.CABResponse:
        """
        Description: a
        Summary: a
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.CABResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.a.b.c', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def a_aa(
        self,
        request: demosdk_models.AAARequest,
    ) -> demosdk_models.AAAResponse:
        """
        Description: 测试
        Summary: 测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.a_aaex(request, headers, runtime)

    async def a_aa_async(
        self,
        request: demosdk_models.AAARequest,
    ) -> demosdk_models.AAAResponse:
        """
        Description: 测试
        Summary: 测试
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.a_aaex_async(request, headers, runtime)

    def a_aaex(
        self,
        request: demosdk_models.AAARequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.AAAResponse:
        """
        Description: 测试
        Summary: 测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.AAAResponse(),
            self.do_request('1.0', 'antchain.demosdk.a.a.a', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def a_aaex_async(
        self,
        request: demosdk_models.AAARequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.AAAResponse:
        """
        Description: 测试
        Summary: 测试
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.AAAResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.a.a.a', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def api_autotest_create(
        self,
        request: demosdk_models.ApiAutotestCreateRequest,
    ) -> demosdk_models.ApiAutotestCreateResponse:
        """
        Description: 自动化测试使用
        Summary: 自动化测试使用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.api_autotest_create_ex(request, headers, runtime)

    async def api_autotest_create_async(
        self,
        request: demosdk_models.ApiAutotestCreateRequest,
    ) -> demosdk_models.ApiAutotestCreateResponse:
        """
        Description: 自动化测试使用
        Summary: 自动化测试使用
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.api_autotest_create_ex_async(request, headers, runtime)

    def api_autotest_create_ex(
        self,
        request: demosdk_models.ApiAutotestCreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ApiAutotestCreateResponse:
        """
        Description: 自动化测试使用
        Summary: 自动化测试使用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ApiAutotestCreateResponse(),
            self.do_request('1.0', 'antchain.demosdk.autotest.create.api', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def api_autotest_create_ex_async(
        self,
        request: demosdk_models.ApiAutotestCreateRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ApiAutotestCreateResponse:
        """
        Description: 自动化测试使用
        Summary: 自动化测试使用
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ApiAutotestCreateResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.autotest.create.api', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def zhongyipretestb_zhongyipretestb_zhongyipretestb(
        self,
        request: demosdk_models.ZhongyipretestbZhongyipretestbZhongyipretestbRequest,
    ) -> demosdk_models.ZhongyipretestbZhongyipretestbZhongyipretestbResponse:
        """
        Description: 这是编辑后的描述
        Summary: 这是编辑后的描述
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.zhongyipretestb_zhongyipretestb_zhongyipretestb_ex(request, headers, runtime)

    async def zhongyipretestb_zhongyipretestb_zhongyipretestb_async(
        self,
        request: demosdk_models.ZhongyipretestbZhongyipretestbZhongyipretestbRequest,
    ) -> demosdk_models.ZhongyipretestbZhongyipretestbZhongyipretestbResponse:
        """
        Description: 这是编辑后的描述
        Summary: 这是编辑后的描述
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.zhongyipretestb_zhongyipretestb_zhongyipretestb_ex_async(request, headers, runtime)

    def zhongyipretestb_zhongyipretestb_zhongyipretestb_ex(
        self,
        request: demosdk_models.ZhongyipretestbZhongyipretestbZhongyipretestbRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ZhongyipretestbZhongyipretestbZhongyipretestbResponse:
        """
        Description: 这是编辑后的描述
        Summary: 这是编辑后的描述
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ZhongyipretestbZhongyipretestbZhongyipretestbResponse(),
            self.do_request('1.0', 'antchain.demosdk.zhongyipretestb.zhongyipretestb.zhongyipretestb', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def zhongyipretestb_zhongyipretestb_zhongyipretestb_ex_async(
        self,
        request: demosdk_models.ZhongyipretestbZhongyipretestbZhongyipretestbRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.ZhongyipretestbZhongyipretestbZhongyipretestbResponse:
        """
        Description: 这是编辑后的描述
        Summary: 这是编辑后的描述
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.ZhongyipretestbZhongyipretestbZhongyipretestbResponse(),
            await self.do_request_async('1.0', 'antchain.demosdk.zhongyipretestb.zhongyipretestb.zhongyipretestb', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def create_antcloud_gatewayx_file_upload(
        self,
        request: demosdk_models.CreateAntcloudGatewayxFileUploadRequest,
    ) -> demosdk_models.CreateAntcloudGatewayxFileUploadResponse:
        """
        Description: 创建HTTP PUT提交的文件上传
        Summary: 文件上传创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.create_antcloud_gatewayx_file_upload_ex(request, headers, runtime)

    async def create_antcloud_gatewayx_file_upload_async(
        self,
        request: demosdk_models.CreateAntcloudGatewayxFileUploadRequest,
    ) -> demosdk_models.CreateAntcloudGatewayxFileUploadResponse:
        """
        Description: 创建HTTP PUT提交的文件上传
        Summary: 文件上传创建
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.create_antcloud_gatewayx_file_upload_ex_async(request, headers, runtime)

    def create_antcloud_gatewayx_file_upload_ex(
        self,
        request: demosdk_models.CreateAntcloudGatewayxFileUploadRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.CreateAntcloudGatewayxFileUploadResponse:
        """
        Description: 创建HTTP PUT提交的文件上传
        Summary: 文件上传创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.CreateAntcloudGatewayxFileUploadResponse(),
            self.do_request('1.0', 'antcloud.gatewayx.file.upload.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def create_antcloud_gatewayx_file_upload_ex_async(
        self,
        request: demosdk_models.CreateAntcloudGatewayxFileUploadRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> demosdk_models.CreateAntcloudGatewayxFileUploadResponse:
        """
        Description: 创建HTTP PUT提交的文件上传
        Summary: 文件上传创建
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            demosdk_models.CreateAntcloudGatewayxFileUploadResponse(),
            await self.do_request_async('1.0', 'antcloud.gatewayx.file.upload.create', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )
