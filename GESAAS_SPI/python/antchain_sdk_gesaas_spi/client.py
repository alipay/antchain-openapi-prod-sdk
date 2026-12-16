# -*- coding: utf-8 -*-
# This file is auto-generated, don't edit it. Thanks.
import time

from Tea.exceptions import TeaException, UnretryableException
from Tea.request import TeaRequest
from Tea.core import TeaCore
from antchain_alipay_util.antchain_utils import AntchainUtils
from typing import Dict

from antchain_sdk_gesaas_spi import models as gesaas__spi_models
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
        config: gesaas__spi_models.Config,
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
            # 失败订单详情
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
                    'sdk_version': '1.2.0',
                    '_prod_code': 'GESAAS_SPI',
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
            # 失败订单详情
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
                    'sdk_version': '1.2.0',
                    '_prod_code': 'GESAAS_SPI',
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

    def callback_order_settlement(
        self,
        request: gesaas__spi_models.CallbackOrderSettlementRequest,
    ) -> gesaas__spi_models.CallbackOrderSettlementResponse:
        """
        Description: 分账结果通知第三方(废弃)
        Summary: 分账结果通知第三方(废弃)
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.callback_order_settlement_ex(request, headers, runtime)

    async def callback_order_settlement_async(
        self,
        request: gesaas__spi_models.CallbackOrderSettlementRequest,
    ) -> gesaas__spi_models.CallbackOrderSettlementResponse:
        """
        Description: 分账结果通知第三方(废弃)
        Summary: 分账结果通知第三方(废弃)
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.callback_order_settlement_ex_async(request, headers, runtime)

    def callback_order_settlement_ex(
        self,
        request: gesaas__spi_models.CallbackOrderSettlementRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.CallbackOrderSettlementResponse:
        """
        Description: 分账结果通知第三方(废弃)
        Summary: 分账结果通知第三方(废弃)
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.CallbackOrderSettlementResponse(),
            self.do_request('1.0', 'antdigital.gesaasspi.order.settlement.callback', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def callback_order_settlement_ex_async(
        self,
        request: gesaas__spi_models.CallbackOrderSettlementRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.CallbackOrderSettlementResponse:
        """
        Description: 分账结果通知第三方(废弃)
        Summary: 分账结果通知第三方(废弃)
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.CallbackOrderSettlementResponse(),
            await self.do_request_async('1.0', 'antdigital.gesaasspi.order.settlement.callback', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def callback_gesaas_order(
        self,
        request: gesaas__spi_models.CallbackGesaasOrderRequest,
    ) -> gesaas__spi_models.CallbackGesaasOrderResponse:
        """
        Description: 权益SaaS-订单回调通知SPI
        Summary: 权益SaaS-订单回调通知SPI
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.callback_gesaas_order_ex(request, headers, runtime)

    async def callback_gesaas_order_async(
        self,
        request: gesaas__spi_models.CallbackGesaasOrderRequest,
    ) -> gesaas__spi_models.CallbackGesaasOrderResponse:
        """
        Description: 权益SaaS-订单回调通知SPI
        Summary: 权益SaaS-订单回调通知SPI
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.callback_gesaas_order_ex_async(request, headers, runtime)

    def callback_gesaas_order_ex(
        self,
        request: gesaas__spi_models.CallbackGesaasOrderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.CallbackGesaasOrderResponse:
        """
        Description: 权益SaaS-订单回调通知SPI
        Summary: 权益SaaS-订单回调通知SPI
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.CallbackGesaasOrderResponse(),
            self.do_request('1.0', 'antdigital.gesaasspi.gesaas.order.callback', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def callback_gesaas_order_ex_async(
        self,
        request: gesaas__spi_models.CallbackGesaasOrderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.CallbackGesaasOrderResponse:
        """
        Description: 权益SaaS-订单回调通知SPI
        Summary: 权益SaaS-订单回调通知SPI
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.CallbackGesaasOrderResponse(),
            await self.do_request_async('1.0', 'antdigital.gesaasspi.gesaas.order.callback', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def sync_omng_parkingorder(
        self,
        request: gesaas__spi_models.SyncOmngParkingorderRequest,
    ) -> gesaas__spi_models.SyncOmngParkingorderResponse:
        """
        Description: 停车缴费订单同步外部商家
        Summary: 停车缴费订单同步外部商家
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.sync_omng_parkingorder_ex(request, headers, runtime)

    async def sync_omng_parkingorder_async(
        self,
        request: gesaas__spi_models.SyncOmngParkingorderRequest,
    ) -> gesaas__spi_models.SyncOmngParkingorderResponse:
        """
        Description: 停车缴费订单同步外部商家
        Summary: 停车缴费订单同步外部商家
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.sync_omng_parkingorder_ex_async(request, headers, runtime)

    def sync_omng_parkingorder_ex(
        self,
        request: gesaas__spi_models.SyncOmngParkingorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.SyncOmngParkingorderResponse:
        """
        Description: 停车缴费订单同步外部商家
        Summary: 停车缴费订单同步外部商家
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.SyncOmngParkingorderResponse(),
            self.do_request('1.0', 'antdigital.gesaasspi.omng.parkingorder.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def sync_omng_parkingorder_ex_async(
        self,
        request: gesaas__spi_models.SyncOmngParkingorderRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.SyncOmngParkingorderResponse:
        """
        Description: 停车缴费订单同步外部商家
        Summary: 停车缴费订单同步外部商家
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.SyncOmngParkingorderResponse(),
            await self.do_request_async('1.0', 'antdigital.gesaasspi.omng.parkingorder.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def sync_omng_parkingstatus(
        self,
        request: gesaas__spi_models.SyncOmngParkingstatusRequest,
    ) -> gesaas__spi_models.SyncOmngParkingstatusResponse:
        """
        Description: 停车缴费订单状态同步
        Summary: 停车缴费订单状态同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.sync_omng_parkingstatus_ex(request, headers, runtime)

    async def sync_omng_parkingstatus_async(
        self,
        request: gesaas__spi_models.SyncOmngParkingstatusRequest,
    ) -> gesaas__spi_models.SyncOmngParkingstatusResponse:
        """
        Description: 停车缴费订单状态同步
        Summary: 停车缴费订单状态同步
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.sync_omng_parkingstatus_ex_async(request, headers, runtime)

    def sync_omng_parkingstatus_ex(
        self,
        request: gesaas__spi_models.SyncOmngParkingstatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.SyncOmngParkingstatusResponse:
        """
        Description: 停车缴费订单状态同步
        Summary: 停车缴费订单状态同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.SyncOmngParkingstatusResponse(),
            self.do_request('1.0', 'antdigital.gesaasspi.omng.parkingstatus.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def sync_omng_parkingstatus_ex_async(
        self,
        request: gesaas__spi_models.SyncOmngParkingstatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.SyncOmngParkingstatusResponse:
        """
        Description: 停车缴费订单状态同步
        Summary: 停车缴费订单状态同步
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.SyncOmngParkingstatusResponse(),
            await self.do_request_async('1.0', 'antdigital.gesaasspi.omng.parkingstatus.sync', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_rightsprod_voucher(
        self,
        request: gesaas__spi_models.PushRightsprodVoucherRequest,
    ) -> gesaas__spi_models.PushRightsprodVoucherResponse:
        """
        Description: 权益中心权益券状态推送
        Summary: 券状态推送
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_rightsprod_voucher_ex(request, headers, runtime)

    async def push_rightsprod_voucher_async(
        self,
        request: gesaas__spi_models.PushRightsprodVoucherRequest,
    ) -> gesaas__spi_models.PushRightsprodVoucherResponse:
        """
        Description: 权益中心权益券状态推送
        Summary: 券状态推送
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_rightsprod_voucher_ex_async(request, headers, runtime)

    def push_rightsprod_voucher_ex(
        self,
        request: gesaas__spi_models.PushRightsprodVoucherRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.PushRightsprodVoucherResponse:
        """
        Description: 权益中心权益券状态推送
        Summary: 券状态推送
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.PushRightsprodVoucherResponse(),
            self.do_request('1.0', 'antdigital.gesaasspi.rightsprod.voucher.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_rightsprod_voucher_ex_async(
        self,
        request: gesaas__spi_models.PushRightsprodVoucherRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.PushRightsprodVoucherResponse:
        """
        Description: 权益中心权益券状态推送
        Summary: 券状态推送
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.PushRightsprodVoucherResponse(),
            await self.do_request_async('1.0', 'antdigital.gesaasspi.rightsprod.voucher.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def callback_rightsprod_status(
        self,
        request: gesaas__spi_models.CallbackRightsprodStatusRequest,
    ) -> gesaas__spi_models.CallbackRightsprodStatusResponse:
        """
        Description: 权益中心券状态变更回调通知
        Summary: 权益中心券状态变更回调通知
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.callback_rightsprod_status_ex(request, headers, runtime)

    async def callback_rightsprod_status_async(
        self,
        request: gesaas__spi_models.CallbackRightsprodStatusRequest,
    ) -> gesaas__spi_models.CallbackRightsprodStatusResponse:
        """
        Description: 权益中心券状态变更回调通知
        Summary: 权益中心券状态变更回调通知
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.callback_rightsprod_status_ex_async(request, headers, runtime)

    def callback_rightsprod_status_ex(
        self,
        request: gesaas__spi_models.CallbackRightsprodStatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.CallbackRightsprodStatusResponse:
        """
        Description: 权益中心券状态变更回调通知
        Summary: 权益中心券状态变更回调通知
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.CallbackRightsprodStatusResponse(),
            self.do_request('1.0', 'antdigital.gesaasspi.rightsprod.status.callback', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def callback_rightsprod_status_ex_async(
        self,
        request: gesaas__spi_models.CallbackRightsprodStatusRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.CallbackRightsprodStatusResponse:
        """
        Description: 权益中心券状态变更回调通知
        Summary: 权益中心券状态变更回调通知
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.CallbackRightsprodStatusResponse(),
            await self.do_request_async('1.0', 'antdigital.gesaasspi.rightsprod.status.callback', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def callback_rightsprod_operation(
        self,
        request: gesaas__spi_models.CallbackRightsprodOperationRequest,
    ) -> gesaas__spi_models.CallbackRightsprodOperationResponse:
        """
        Description: 券操作回调通知
        Summary: 券操作回调通知
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.callback_rightsprod_operation_ex(request, headers, runtime)

    async def callback_rightsprod_operation_async(
        self,
        request: gesaas__spi_models.CallbackRightsprodOperationRequest,
    ) -> gesaas__spi_models.CallbackRightsprodOperationResponse:
        """
        Description: 券操作回调通知
        Summary: 券操作回调通知
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.callback_rightsprod_operation_ex_async(request, headers, runtime)

    def callback_rightsprod_operation_ex(
        self,
        request: gesaas__spi_models.CallbackRightsprodOperationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.CallbackRightsprodOperationResponse:
        """
        Description: 券操作回调通知
        Summary: 券操作回调通知
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.CallbackRightsprodOperationResponse(),
            self.do_request('1.0', 'antdigital.gesaasspi.rightsprod.operation.callback', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def callback_rightsprod_operation_ex_async(
        self,
        request: gesaas__spi_models.CallbackRightsprodOperationRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.CallbackRightsprodOperationResponse:
        """
        Description: 券操作回调通知
        Summary: 券操作回调通知
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.CallbackRightsprodOperationResponse(),
            await self.do_request_async('1.0', 'antdigital.gesaasspi.rightsprod.operation.callback', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def push_rightsprod_grantrights(
        self,
        request: gesaas__spi_models.PushRightsprodGrantrightsRequest,
    ) -> gesaas__spi_models.PushRightsprodGrantrightsResponse:
        """
        Description: 权益供应商权益发放spi
        Summary: 权益供应商权益发放spi
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.push_rightsprod_grantrights_ex(request, headers, runtime)

    async def push_rightsprod_grantrights_async(
        self,
        request: gesaas__spi_models.PushRightsprodGrantrightsRequest,
    ) -> gesaas__spi_models.PushRightsprodGrantrightsResponse:
        """
        Description: 权益供应商权益发放spi
        Summary: 权益供应商权益发放spi
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.push_rightsprod_grantrights_ex_async(request, headers, runtime)

    def push_rightsprod_grantrights_ex(
        self,
        request: gesaas__spi_models.PushRightsprodGrantrightsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.PushRightsprodGrantrightsResponse:
        """
        Description: 权益供应商权益发放spi
        Summary: 权益供应商权益发放spi
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.PushRightsprodGrantrightsResponse(),
            self.do_request('1.0', 'antdigital.gesaasspi.rightsprod.grantrights.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def push_rightsprod_grantrights_ex_async(
        self,
        request: gesaas__spi_models.PushRightsprodGrantrightsRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.PushRightsprodGrantrightsResponse:
        """
        Description: 权益供应商权益发放spi
        Summary: 权益供应商权益发放spi
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.PushRightsprodGrantrightsResponse(),
            await self.do_request_async('1.0', 'antdigital.gesaasspi.rightsprod.grantrights.push', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_rightsprod_config(
        self,
        request: gesaas__spi_models.QueryRightsprodConfigRequest,
    ) -> gesaas__spi_models.QueryRightsprodConfigResponse:
        """
        Description: 权益供应商 权益配置基本信息查询接口
        Summary: 权益供应商 权益配置基本信息查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_rightsprod_config_ex(request, headers, runtime)

    async def query_rightsprod_config_async(
        self,
        request: gesaas__spi_models.QueryRightsprodConfigRequest,
    ) -> gesaas__spi_models.QueryRightsprodConfigResponse:
        """
        Description: 权益供应商 权益配置基本信息查询接口
        Summary: 权益供应商 权益配置基本信息查询接口
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_rightsprod_config_ex_async(request, headers, runtime)

    def query_rightsprod_config_ex(
        self,
        request: gesaas__spi_models.QueryRightsprodConfigRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.QueryRightsprodConfigResponse:
        """
        Description: 权益供应商 权益配置基本信息查询接口
        Summary: 权益供应商 权益配置基本信息查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.QueryRightsprodConfigResponse(),
            self.do_request('1.0', 'antdigital.gesaasspi.rightsprod.config.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_rightsprod_config_ex_async(
        self,
        request: gesaas__spi_models.QueryRightsprodConfigRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.QueryRightsprodConfigResponse:
        """
        Description: 权益供应商 权益配置基本信息查询接口
        Summary: 权益供应商 权益配置基本信息查询接口
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.QueryRightsprodConfigResponse(),
            await self.do_request_async('1.0', 'antdigital.gesaasspi.rightsprod.config.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    def query_rightsprod_voucher(
        self,
        request: gesaas__spi_models.QueryRightsprodVoucherRequest,
    ) -> gesaas__spi_models.QueryRightsprodVoucherResponse:
        """
        Description: 获取具体权益实例的实时状态与基本信息
        Summary: 获取具体权益实例的实时状态与基本信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return self.query_rightsprod_voucher_ex(request, headers, runtime)

    async def query_rightsprod_voucher_async(
        self,
        request: gesaas__spi_models.QueryRightsprodVoucherRequest,
    ) -> gesaas__spi_models.QueryRightsprodVoucherResponse:
        """
        Description: 获取具体权益实例的实时状态与基本信息
        Summary: 获取具体权益实例的实时状态与基本信息
        """
        runtime = util_models.RuntimeOptions()
        headers = {}
        return await self.query_rightsprod_voucher_ex_async(request, headers, runtime)

    def query_rightsprod_voucher_ex(
        self,
        request: gesaas__spi_models.QueryRightsprodVoucherRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.QueryRightsprodVoucherResponse:
        """
        Description: 获取具体权益实例的实时状态与基本信息
        Summary: 获取具体权益实例的实时状态与基本信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.QueryRightsprodVoucherResponse(),
            self.do_request('1.0', 'antdigital.gesaasspi.rightsprod.voucher.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )

    async def query_rightsprod_voucher_ex_async(
        self,
        request: gesaas__spi_models.QueryRightsprodVoucherRequest,
        headers: Dict[str, str],
        runtime: util_models.RuntimeOptions,
    ) -> gesaas__spi_models.QueryRightsprodVoucherResponse:
        """
        Description: 获取具体权益实例的实时状态与基本信息
        Summary: 获取具体权益实例的实时状态与基本信息
        """
        UtilClient.validate_model(request)
        return TeaCore.from_map(
            gesaas__spi_models.QueryRightsprodVoucherResponse(),
            await self.do_request_async('1.0', 'antdigital.gesaasspi.rightsprod.voucher.query', 'HTTPS', 'POST', f'/gateway.do', TeaCore.to_map(request), headers, runtime)
        )
