# -*- coding: utf-8 -*-
# This file is auto-generated, don't edit it. Thanks.
from Tea.model import TeaModel
from typing import List, BinaryIO


class Config(TeaModel):
    """
    Model for initing client
    """
    def __init__(
        self,
        access_key_id: str = None,
        access_key_secret: str = None,
        security_token: str = None,
        protocol: str = None,
        read_timeout: int = None,
        connect_timeout: int = None,
        http_proxy: str = None,
        https_proxy: str = None,
        endpoint: str = None,
        no_proxy: str = None,
        max_idle_conns: int = None,
        user_agent: str = None,
        socks_5proxy: str = None,
        socks_5net_work: str = None,
        max_idle_time_millis: int = None,
        keep_alive_duration_millis: int = None,
        max_requests: int = None,
        max_requests_per_host: int = None,
    ):
        # accesskey id
        self.access_key_id = access_key_id
        # accesskey secret
        self.access_key_secret = access_key_secret
        # security token
        self.security_token = security_token
        # http protocol
        self.protocol = protocol
        # read timeout
        self.read_timeout = read_timeout
        # connect timeout
        self.connect_timeout = connect_timeout
        # http proxy
        self.http_proxy = http_proxy
        # https proxy
        self.https_proxy = https_proxy
        # endpoint
        self.endpoint = endpoint
        # proxy white list
        self.no_proxy = no_proxy
        # max idle conns
        self.max_idle_conns = max_idle_conns
        # user agent
        self.user_agent = user_agent
        # socks5 proxy
        self.socks_5proxy = socks_5proxy
        # socks5 network
        self.socks_5net_work = socks_5net_work
        # 长链接最大空闲时长
        self.max_idle_time_millis = max_idle_time_millis
        # 长链接最大连接时长
        self.keep_alive_duration_millis = keep_alive_duration_millis
        # 最大连接数（长链接最大总数）
        self.max_requests = max_requests
        # 每个目标主机的最大连接数（分主机域名的长链接最大总数
        self.max_requests_per_host = max_requests_per_host

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.access_key_id is not None:
            result['accessKeyId'] = self.access_key_id
        if self.access_key_secret is not None:
            result['accessKeySecret'] = self.access_key_secret
        if self.security_token is not None:
            result['securityToken'] = self.security_token
        if self.protocol is not None:
            result['protocol'] = self.protocol
        if self.read_timeout is not None:
            result['readTimeout'] = self.read_timeout
        if self.connect_timeout is not None:
            result['connectTimeout'] = self.connect_timeout
        if self.http_proxy is not None:
            result['httpProxy'] = self.http_proxy
        if self.https_proxy is not None:
            result['httpsProxy'] = self.https_proxy
        if self.endpoint is not None:
            result['endpoint'] = self.endpoint
        if self.no_proxy is not None:
            result['noProxy'] = self.no_proxy
        if self.max_idle_conns is not None:
            result['maxIdleConns'] = self.max_idle_conns
        if self.user_agent is not None:
            result['userAgent'] = self.user_agent
        if self.socks_5proxy is not None:
            result['socks5Proxy'] = self.socks_5proxy
        if self.socks_5net_work is not None:
            result['socks5NetWork'] = self.socks_5net_work
        if self.max_idle_time_millis is not None:
            result['maxIdleTimeMillis'] = self.max_idle_time_millis
        if self.keep_alive_duration_millis is not None:
            result['keepAliveDurationMillis'] = self.keep_alive_duration_millis
        if self.max_requests is not None:
            result['maxRequests'] = self.max_requests
        if self.max_requests_per_host is not None:
            result['maxRequestsPerHost'] = self.max_requests_per_host
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('accessKeyId') is not None:
            self.access_key_id = m.get('accessKeyId')
        if m.get('accessKeySecret') is not None:
            self.access_key_secret = m.get('accessKeySecret')
        if m.get('securityToken') is not None:
            self.security_token = m.get('securityToken')
        if m.get('protocol') is not None:
            self.protocol = m.get('protocol')
        if m.get('readTimeout') is not None:
            self.read_timeout = m.get('readTimeout')
        if m.get('connectTimeout') is not None:
            self.connect_timeout = m.get('connectTimeout')
        if m.get('httpProxy') is not None:
            self.http_proxy = m.get('httpProxy')
        if m.get('httpsProxy') is not None:
            self.https_proxy = m.get('httpsProxy')
        if m.get('endpoint') is not None:
            self.endpoint = m.get('endpoint')
        if m.get('noProxy') is not None:
            self.no_proxy = m.get('noProxy')
        if m.get('maxIdleConns') is not None:
            self.max_idle_conns = m.get('maxIdleConns')
        if m.get('userAgent') is not None:
            self.user_agent = m.get('userAgent')
        if m.get('socks5Proxy') is not None:
            self.socks_5proxy = m.get('socks5Proxy')
        if m.get('socks5NetWork') is not None:
            self.socks_5net_work = m.get('socks5NetWork')
        if m.get('maxIdleTimeMillis') is not None:
            self.max_idle_time_millis = m.get('maxIdleTimeMillis')
        if m.get('keepAliveDurationMillis') is not None:
            self.keep_alive_duration_millis = m.get('keepAliveDurationMillis')
        if m.get('maxRequests') is not None:
            self.max_requests = m.get('maxRequests')
        if m.get('maxRequestsPerHost') is not None:
            self.max_requests_per_host = m.get('maxRequestsPerHost')
        return self


class TemplateContext(TeaModel):
    def __init__(
        self,
        head_name: str = None,
        remark: str = None,
        require_type: str = None,
    ):
        # 模版header头
        self.head_name = head_name
        # 字段描述
        self.remark = remark
        # 是否为必填:REQUIRED,ONE_OF
        self.require_type = require_type

    def validate(self):
        self.validate_required(self.head_name, 'head_name')
        self.validate_required(self.require_type, 'require_type')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.head_name is not None:
            result['head_name'] = self.head_name
        if self.remark is not None:
            result['remark'] = self.remark
        if self.require_type is not None:
            result['require_type'] = self.require_type
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('head_name') is not None:
            self.head_name = m.get('head_name')
        if m.get('remark') is not None:
            self.remark = m.get('remark')
        if m.get('require_type') is not None:
            self.require_type = m.get('require_type')
        return self


class BestModelReport(TeaModel):
    def __init__(
        self,
        ks: str = None,
        auc: str = None,
        lift: str = None,
    ):
        # ks信息
        self.ks = ks
        # auc指标
        self.auc = auc
        # lift指标
        self.lift = lift

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.ks is not None:
            result['ks'] = self.ks
        if self.auc is not None:
            result['auc'] = self.auc
        if self.lift is not None:
            result['lift'] = self.lift
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('ks') is not None:
            self.ks = m.get('ks')
        if m.get('auc') is not None:
            self.auc = m.get('auc')
        if m.get('lift') is not None:
            self.lift = m.get('lift')
        return self


class IvInfo(TeaModel):
    def __init__(
        self,
        round: str = None,
        feature_report: str = None,
    ):
        # 轮次
        self.round = round
        # oss下载链接
        self.feature_report = feature_report

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.round is not None:
            result['round'] = self.round
        if self.feature_report is not None:
            result['feature_report'] = self.feature_report
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('round') is not None:
            self.round = m.get('round')
        if m.get('feature_report') is not None:
            self.feature_report = m.get('feature_report')
        return self


class ProductContext(TeaModel):
    def __init__(
        self,
        product_code: str = None,
        template_code: str = None,
        template_context: List[TemplateContext] = None,
        score_fields: List[str] = None,
    ):
        # 产品code
        self.product_code = product_code
        # 模版code
        self.template_code = template_code
        # 模版内容,数组
        self.template_context = template_context
        # 产品模型结果字段
        self.score_fields = score_fields

    def validate(self):
        self.validate_required(self.product_code, 'product_code')
        self.validate_required(self.template_code, 'template_code')
        self.validate_required(self.template_context, 'template_context')
        if self.template_context:
            for k in self.template_context:
                if k:
                    k.validate()
        self.validate_required(self.score_fields, 'score_fields')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.product_code is not None:
            result['product_code'] = self.product_code
        if self.template_code is not None:
            result['template_code'] = self.template_code
        result['template_context'] = []
        if self.template_context is not None:
            for k in self.template_context:
                result['template_context'].append(k.to_map() if k else None)
        if self.score_fields is not None:
            result['score_fields'] = self.score_fields
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('product_code') is not None:
            self.product_code = m.get('product_code')
        if m.get('template_code') is not None:
            self.template_code = m.get('template_code')
        self.template_context = []
        if m.get('template_context') is not None:
            for k in m.get('template_context'):
                temp_model = TemplateContext()
                self.template_context.append(temp_model.from_map(k))
        if m.get('score_fields') is not None:
            self.score_fields = m.get('score_fields')
        return self


class ProductExtContext(TeaModel):
    def __init__(
        self,
        product_code: str = None,
        product_name: str = None,
        template_code: str = None,
        template_context: List[TemplateContext] = None,
        score_fields: List[str] = None,
        template_file_down_url: str = None,
    ):
        # 产品code
        self.product_code = product_code
        # 产品名
        self.product_name = product_name
        # 模版code
        self.template_code = template_code
        # 模版内容,数组
        self.template_context = template_context
        # 产品模型结果字段
        self.score_fields = score_fields
        # 返回样本模版文件下载url
        self.template_file_down_url = template_file_down_url

    def validate(self):
        self.validate_required(self.product_code, 'product_code')
        self.validate_required(self.product_name, 'product_name')
        self.validate_required(self.template_code, 'template_code')
        self.validate_required(self.template_context, 'template_context')
        if self.template_context:
            for k in self.template_context:
                if k:
                    k.validate()
        self.validate_required(self.score_fields, 'score_fields')
        self.validate_required(self.template_file_down_url, 'template_file_down_url')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.product_code is not None:
            result['product_code'] = self.product_code
        if self.product_name is not None:
            result['product_name'] = self.product_name
        if self.template_code is not None:
            result['template_code'] = self.template_code
        result['template_context'] = []
        if self.template_context is not None:
            for k in self.template_context:
                result['template_context'].append(k.to_map() if k else None)
        if self.score_fields is not None:
            result['score_fields'] = self.score_fields
        if self.template_file_down_url is not None:
            result['template_file_down_url'] = self.template_file_down_url
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('product_code') is not None:
            self.product_code = m.get('product_code')
        if m.get('product_name') is not None:
            self.product_name = m.get('product_name')
        if m.get('template_code') is not None:
            self.template_code = m.get('template_code')
        self.template_context = []
        if m.get('template_context') is not None:
            for k in m.get('template_context'):
                temp_model = TemplateContext()
                self.template_context.append(temp_model.from_map(k))
        if m.get('score_fields') is not None:
            self.score_fields = m.get('score_fields')
        if m.get('template_file_down_url') is not None:
            self.template_file_down_url = m.get('template_file_down_url')
        return self


class ResultContext(TeaModel):
    def __init__(
        self,
        product_code: str = None,
        file_name: str = None,
        file_url: str = None,
    ):
        # 产品码
        self.product_code = product_code
        # 结果文件名
        self.file_name = file_name
        # 结果文件下载地址
        self.file_url = file_url

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.product_code is not None:
            result['product_code'] = self.product_code
        if self.file_name is not None:
            result['file_name'] = self.file_name
        if self.file_url is not None:
            result['file_url'] = self.file_url
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('product_code') is not None:
            self.product_code = m.get('product_code')
        if m.get('file_name') is not None:
            self.file_name = m.get('file_name')
        if m.get('file_url') is not None:
            self.file_url = m.get('file_url')
        return self


class XNameValuePair(TeaModel):
    def __init__(
        self,
        name: str = None,
        value: str = None,
    ):
        # 键名
        self.name = name
        # 键值
        self.value = value

    def validate(self):
        self.validate_required(self.name, 'name')
        self.validate_required(self.value, 'value')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.name is not None:
            result['name'] = self.name
        if self.value is not None:
            result['value'] = self.value
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('name') is not None:
            self.name = m.get('name')
        if m.get('value') is not None:
            self.value = m.get('value')
        return self


class RecognizeModelRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        biz_id: str = None,
        domain_code: str = None,
        status: str = None,
        model_uuid: str = None,
        input_context: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部业务唯一标识id
        self.biz_id = biz_id
        # 业务域
        self.domain_code = domain_code
        # 模型状态
        self.status = status
        # 待计算的模型uuid
        self.model_uuid = model_uuid
        # map的映射的json字符串
        self.input_context = input_context

    def validate(self):
        self.validate_required(self.biz_id, 'biz_id')
        self.validate_required(self.domain_code, 'domain_code')
        self.validate_required(self.status, 'status')
        self.validate_required(self.model_uuid, 'model_uuid')
        self.validate_required(self.input_context, 'input_context')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.biz_id is not None:
            result['biz_id'] = self.biz_id
        if self.domain_code is not None:
            result['domain_code'] = self.domain_code
        if self.status is not None:
            result['status'] = self.status
        if self.model_uuid is not None:
            result['model_uuid'] = self.model_uuid
        if self.input_context is not None:
            result['input_context'] = self.input_context
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('biz_id') is not None:
            self.biz_id = m.get('biz_id')
        if m.get('domain_code') is not None:
            self.domain_code = m.get('domain_code')
        if m.get('status') is not None:
            self.status = m.get('status')
        if m.get('model_uuid') is not None:
            self.model_uuid = m.get('model_uuid')
        if m.get('input_context') is not None:
            self.input_context = m.get('input_context')
        return self


class RecognizeModelResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        success: bool = None,
        response_code: str = None,
        data: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 操作成功结果
        self.success = success
        # 业务码
        self.response_code = response_code
        # 数据对象结构体字符串
        self.data = data

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.req_msg_id is not None:
            result['req_msg_id'] = self.req_msg_id
        if self.result_code is not None:
            result['result_code'] = self.result_code
        if self.result_msg is not None:
            result['result_msg'] = self.result_msg
        if self.success is not None:
            result['success'] = self.success
        if self.response_code is not None:
            result['response_code'] = self.response_code
        if self.data is not None:
            result['data'] = self.data
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('success') is not None:
            self.success = m.get('success')
        if m.get('response_code') is not None:
            self.response_code = m.get('response_code')
        if m.get('data') is not None:
            self.data = m.get('data')
        return self


class AddModelTaskRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        customer_id: str = None,
        receipt_no: str = None,
        model_name: str = None,
        model_file_oss_path: str = None,
        validate_file_oss_path: str = None,
        model_output_lable_name: str = None,
        csv_output_lable_name: str = None,
        sign_info: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 客户号
        self.customer_id = customer_id
        # 回执单号
        self.receipt_no = receipt_no
        # 模型名称
        self.model_name = model_name
        # 模型文件的路径
        self.model_file_oss_path = model_file_oss_path
        # 验证文件的oss路径
        self.validate_file_oss_path = validate_file_oss_path
        # 模型输出参数名称
        self.model_output_lable_name = model_output_lable_name
        # 验证文件的输出列名
        self.csv_output_lable_name = csv_output_lable_name
        # 验签字段
        self.sign_info = sign_info

    def validate(self):
        self.validate_required(self.customer_id, 'customer_id')
        self.validate_required(self.receipt_no, 'receipt_no')
        self.validate_required(self.model_name, 'model_name')
        self.validate_required(self.model_file_oss_path, 'model_file_oss_path')
        self.validate_required(self.validate_file_oss_path, 'validate_file_oss_path')
        self.validate_required(self.model_output_lable_name, 'model_output_lable_name')
        self.validate_required(self.csv_output_lable_name, 'csv_output_lable_name')
        self.validate_required(self.sign_info, 'sign_info')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.customer_id is not None:
            result['customer_id'] = self.customer_id
        if self.receipt_no is not None:
            result['receipt_no'] = self.receipt_no
        if self.model_name is not None:
            result['model_name'] = self.model_name
        if self.model_file_oss_path is not None:
            result['model_file_oss_path'] = self.model_file_oss_path
        if self.validate_file_oss_path is not None:
            result['validate_file_oss_path'] = self.validate_file_oss_path
        if self.model_output_lable_name is not None:
            result['model_output_lable_name'] = self.model_output_lable_name
        if self.csv_output_lable_name is not None:
            result['csv_output_lable_name'] = self.csv_output_lable_name
        if self.sign_info is not None:
            result['sign_info'] = self.sign_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('customer_id') is not None:
            self.customer_id = m.get('customer_id')
        if m.get('receipt_no') is not None:
            self.receipt_no = m.get('receipt_no')
        if m.get('model_name') is not None:
            self.model_name = m.get('model_name')
        if m.get('model_file_oss_path') is not None:
            self.model_file_oss_path = m.get('model_file_oss_path')
        if m.get('validate_file_oss_path') is not None:
            self.validate_file_oss_path = m.get('validate_file_oss_path')
        if m.get('model_output_lable_name') is not None:
            self.model_output_lable_name = m.get('model_output_lable_name')
        if m.get('csv_output_lable_name') is not None:
            self.csv_output_lable_name = m.get('csv_output_lable_name')
        if m.get('sign_info') is not None:
            self.sign_info = m.get('sign_info')
        return self


class AddModelTaskResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
        error_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 生成的任务id
        self.task_id = task_id
        # 执行的状态
        self.status = status
        # 错误信息
        self.error_info = error_info

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.req_msg_id is not None:
            result['req_msg_id'] = self.req_msg_id
        if self.result_code is not None:
            result['result_code'] = self.result_code
        if self.result_msg is not None:
            result['result_msg'] = self.result_msg
        if self.task_id is not None:
            result['task_id'] = self.task_id
        if self.status is not None:
            result['status'] = self.status
        if self.error_info is not None:
            result['error_info'] = self.error_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        if m.get('error_info') is not None:
            self.error_info = m.get('error_info')
        return self


class CreateModelbackTaskRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        product_codes: List[str] = None,
        sample_file_name: str = None,
        key_type: str = None,
        unique_code: str = None,
        sub_tenant_name: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 文件唯一ID
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 创建任务时回溯的产品
        self.product_codes = product_codes
        # 样本记录名，不传为file_id
        self.sample_file_name = sample_file_name
        # 目前只支持MD5,SHA_256两种加密方式
        self.key_type = key_type
        # 客户方唯一code
        self.unique_code = unique_code
        # 添加二级租户字段，方便客户识别二级租户信息
        self.sub_tenant_name = sub_tenant_name

    def validate(self):
        self.validate_required(self.file_id, 'file_id')
        self.validate_required(self.product_codes, 'product_codes')
        self.validate_required(self.sample_file_name, 'sample_file_name')
        self.validate_required(self.key_type, 'key_type')
        self.validate_required(self.unique_code, 'unique_code')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.product_codes is not None:
            result['product_codes'] = self.product_codes
        if self.sample_file_name is not None:
            result['sample_file_name'] = self.sample_file_name
        if self.key_type is not None:
            result['key_type'] = self.key_type
        if self.unique_code is not None:
            result['unique_code'] = self.unique_code
        if self.sub_tenant_name is not None:
            result['sub_tenant_name'] = self.sub_tenant_name
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('product_codes') is not None:
            self.product_codes = m.get('product_codes')
        if m.get('sample_file_name') is not None:
            self.sample_file_name = m.get('sample_file_name')
        if m.get('key_type') is not None:
            self.key_type = m.get('key_type')
        if m.get('unique_code') is not None:
            self.unique_code = m.get('unique_code')
        if m.get('sub_tenant_name') is not None:
            self.sub_tenant_name = m.get('sub_tenant_name')
        return self


class CreateModelbackTaskResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        biz_code: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 任务唯一标识
        self.biz_code = biz_code
        # 任务状态：SUCCESS/RUNNING/FAIL
        self.status = status

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.req_msg_id is not None:
            result['req_msg_id'] = self.req_msg_id
        if self.result_code is not None:
            result['result_code'] = self.result_code
        if self.result_msg is not None:
            result['result_msg'] = self.result_msg
        if self.biz_code is not None:
            result['biz_code'] = self.biz_code
        if self.status is not None:
            result['status'] = self.status
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('biz_code') is not None:
            self.biz_code = m.get('biz_code')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class QueryModelbackTaskRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        biz_code: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 根据任务唯一id查询
        self.biz_code = biz_code

    def validate(self):
        self.validate_required(self.biz_code, 'biz_code')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.biz_code is not None:
            result['biz_code'] = self.biz_code
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('biz_code') is not None:
            self.biz_code = m.get('biz_code')
        return self


class QueryModelbackTaskResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        biz_code: str = None,
        status: str = None,
        result_contexts: List[ResultContext] = None,
        finish_time: str = None,
        error_code: str = None,
        error_msg: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 任务唯一id
        self.biz_code = biz_code
        # 任务状态
        self.status = status
        # 任务对应产品结果信息
        self.result_contexts = result_contexts
        # 任务完成时间
        self.finish_time = finish_time
        # 异步任务失败后，响应客户任务失败原因错误码，任务正常值为空
        self.error_code = error_code
        # 异步任务失败后，响应客户错误失败原因，任务正常值为空
        self.error_msg = error_msg

    def validate(self):
        if self.result_contexts:
            for k in self.result_contexts:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.req_msg_id is not None:
            result['req_msg_id'] = self.req_msg_id
        if self.result_code is not None:
            result['result_code'] = self.result_code
        if self.result_msg is not None:
            result['result_msg'] = self.result_msg
        if self.biz_code is not None:
            result['biz_code'] = self.biz_code
        if self.status is not None:
            result['status'] = self.status
        result['result_contexts'] = []
        if self.result_contexts is not None:
            for k in self.result_contexts:
                result['result_contexts'].append(k.to_map() if k else None)
        if self.finish_time is not None:
            result['finish_time'] = self.finish_time
        if self.error_code is not None:
            result['error_code'] = self.error_code
        if self.error_msg is not None:
            result['error_msg'] = self.error_msg
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('biz_code') is not None:
            self.biz_code = m.get('biz_code')
        if m.get('status') is not None:
            self.status = m.get('status')
        self.result_contexts = []
        if m.get('result_contexts') is not None:
            for k in m.get('result_contexts'):
                temp_model = ResultContext()
                self.result_contexts.append(temp_model.from_map(k))
        if m.get('finish_time') is not None:
            self.finish_time = m.get('finish_time')
        if m.get('error_code') is not None:
            self.error_code = m.get('error_code')
        if m.get('error_msg') is not None:
            self.error_msg = m.get('error_msg')
        return self


class QueryModelbackProductRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        product_codes: List[str] = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 产品码，数组形式
        self.product_codes = product_codes

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.product_codes is not None:
            result['product_codes'] = self.product_codes
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('product_codes') is not None:
            self.product_codes = m.get('product_codes')
        return self


class QueryModelbackProductResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        product_context: List[ProductContext] = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 产品模版信息
        self.product_context = product_context

    def validate(self):
        if self.product_context:
            for k in self.product_context:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.req_msg_id is not None:
            result['req_msg_id'] = self.req_msg_id
        if self.result_code is not None:
            result['result_code'] = self.result_code
        if self.result_msg is not None:
            result['result_msg'] = self.result_msg
        result['product_context'] = []
        if self.product_context is not None:
            for k in self.product_context:
                result['product_context'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        self.product_context = []
        if m.get('product_context') is not None:
            for k in m.get('product_context'):
                temp_model = ProductContext()
                self.product_context.append(temp_model.from_map(k))
        return self


class CreateFeatureminingPlanRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        data_source: str = None,
        risk_domain: str = None,
        risk_category: str = None,
        risk_scene: str = None,
        demand_detail: str = None,
        depend_tables: str = None,
        run_hours: int = None,
        run_minutes: int = None,
        feature_num: int = None,
        iv: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: int = None,
        customer_group: str = None,
        model_evaluate: bool = None,
        basic_model: str = None,
        base_line_ids: List[int] = None,
        direction: str = None,
        start_date: str = None,
        end_date: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 数据来源
        self.data_source = data_source
        # 业务领域
        self.risk_domain = risk_domain
        # 业务版块
        self.risk_category = risk_category
        # 业务场景
        self.risk_scene = risk_scene
        # agent目标导向
        self.demand_detail = demand_detail
        # 交易表/浏览表
        self.depend_tables = depend_tables
        # 运行小时数
        self.run_hours = run_hours
        # 15
        self.run_minutes = run_minutes
        # 100
        self.feature_num = feature_num
        # iv要求
        self.iv = iv
        # 1702
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 客群
        self.customer_group = customer_group
        # 是否进行模型评估
        self.model_evaluate = model_evaluate
        # 基模选择
        self.basic_model = basic_model
        # baseLine信息
        self.base_line_ids = base_line_ids
        # 结果判断，后期使用
        self.direction = direction
        # 计划开始时间
        self.start_date = start_date
        # 结束时间
        self.end_date = end_date

    def validate(self):
        self.validate_required(self.data_source, 'data_source')
        self.validate_required(self.risk_domain, 'risk_domain')
        self.validate_required(self.risk_category, 'risk_category')
        self.validate_required(self.risk_scene, 'risk_scene')
        self.validate_required(self.depend_tables, 'depend_tables')
        self.validate_required(self.run_hours, 'run_hours')
        self.validate_required(self.feature_num, 'feature_num')
        self.validate_required(self.file_id, 'file_id')
        self.validate_required(self.model_evaluate, 'model_evaluate')
        self.validate_required(self.basic_model, 'basic_model')
        self.validate_required(self.base_line_ids, 'base_line_ids')
        self.validate_required(self.start_date, 'start_date')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.data_source is not None:
            result['data_source'] = self.data_source
        if self.risk_domain is not None:
            result['risk_domain'] = self.risk_domain
        if self.risk_category is not None:
            result['risk_category'] = self.risk_category
        if self.risk_scene is not None:
            result['risk_scene'] = self.risk_scene
        if self.demand_detail is not None:
            result['demand_detail'] = self.demand_detail
        if self.depend_tables is not None:
            result['depend_tables'] = self.depend_tables
        if self.run_hours is not None:
            result['run_hours'] = self.run_hours
        if self.run_minutes is not None:
            result['run_minutes'] = self.run_minutes
        if self.feature_num is not None:
            result['feature_num'] = self.feature_num
        if self.iv is not None:
            result['iv'] = self.iv
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.customer_group is not None:
            result['customer_group'] = self.customer_group
        if self.model_evaluate is not None:
            result['model_evaluate'] = self.model_evaluate
        if self.basic_model is not None:
            result['basic_model'] = self.basic_model
        if self.base_line_ids is not None:
            result['base_line_ids'] = self.base_line_ids
        if self.direction is not None:
            result['direction'] = self.direction
        if self.start_date is not None:
            result['start_date'] = self.start_date
        if self.end_date is not None:
            result['end_date'] = self.end_date
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('data_source') is not None:
            self.data_source = m.get('data_source')
        if m.get('risk_domain') is not None:
            self.risk_domain = m.get('risk_domain')
        if m.get('risk_category') is not None:
            self.risk_category = m.get('risk_category')
        if m.get('risk_scene') is not None:
            self.risk_scene = m.get('risk_scene')
        if m.get('demand_detail') is not None:
            self.demand_detail = m.get('demand_detail')
        if m.get('depend_tables') is not None:
            self.depend_tables = m.get('depend_tables')
        if m.get('run_hours') is not None:
            self.run_hours = m.get('run_hours')
        if m.get('run_minutes') is not None:
            self.run_minutes = m.get('run_minutes')
        if m.get('feature_num') is not None:
            self.feature_num = m.get('feature_num')
        if m.get('iv') is not None:
            self.iv = m.get('iv')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('customer_group') is not None:
            self.customer_group = m.get('customer_group')
        if m.get('model_evaluate') is not None:
            self.model_evaluate = m.get('model_evaluate')
        if m.get('basic_model') is not None:
            self.basic_model = m.get('basic_model')
        if m.get('base_line_ids') is not None:
            self.base_line_ids = m.get('base_line_ids')
        if m.get('direction') is not None:
            self.direction = m.get('direction')
        if m.get('start_date') is not None:
            self.start_date = m.get('start_date')
        if m.get('end_date') is not None:
            self.end_date = m.get('end_date')
        return self


class CreateFeatureminingPlanResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        plan_no: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 计划ID
        self.plan_no = plan_no
        # RUNNING/SUCCESS/FAILED
        self.status = status

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.req_msg_id is not None:
            result['req_msg_id'] = self.req_msg_id
        if self.result_code is not None:
            result['result_code'] = self.result_code
        if self.result_msg is not None:
            result['result_msg'] = self.result_msg
        if self.plan_no is not None:
            result['plan_no'] = self.plan_no
        if self.status is not None:
            result['status'] = self.status
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('plan_no') is not None:
            self.plan_no = m.get('plan_no')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class QueryFeatureminingPlanRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        plan_no: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 特征计划任务ID
        self.plan_no = plan_no

    def validate(self):
        self.validate_required(self.plan_no, 'plan_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.plan_no is not None:
            result['plan_no'] = self.plan_no
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('plan_no') is not None:
            self.plan_no = m.get('plan_no')
        return self


class QueryFeatureminingPlanResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        iv_info: List[IvInfo] = None,
        best_model_report: BestModelReport = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # IV信息，包含每轮信息和特征挖掘报告下载链接
        self.iv_info = iv_info
        # 最好模型效果报告
        self.best_model_report = best_model_report

    def validate(self):
        if self.iv_info:
            for k in self.iv_info:
                if k:
                    k.validate()
        if self.best_model_report:
            self.best_model_report.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.req_msg_id is not None:
            result['req_msg_id'] = self.req_msg_id
        if self.result_code is not None:
            result['result_code'] = self.result_code
        if self.result_msg is not None:
            result['result_msg'] = self.result_msg
        result['iv_info'] = []
        if self.iv_info is not None:
            for k in self.iv_info:
                result['iv_info'].append(k.to_map() if k else None)
        if self.best_model_report is not None:
            result['best_model_report'] = self.best_model_report.to_map()
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        self.iv_info = []
        if m.get('iv_info') is not None:
            for k in m.get('iv_info'):
                temp_model = IvInfo()
                self.iv_info.append(temp_model.from_map(k))
        if m.get('best_model_report') is not None:
            temp_model = BestModelReport()
            self.best_model_report = temp_model.from_map(m['best_model_report'])
        return self


class QueryModelbackProductextRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        product_codes: List[str] = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 通过产品Code查询出相关产品的产品名、模版字段等信息
        self.product_codes = product_codes

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.product_codes is not None:
            result['product_codes'] = self.product_codes
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('product_codes') is not None:
            self.product_codes = m.get('product_codes')
        return self


class QueryModelbackProductextResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        product_context: List[ProductExtContext] = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 产品内容
        self.product_context = product_context

    def validate(self):
        if self.product_context:
            for k in self.product_context:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.req_msg_id is not None:
            result['req_msg_id'] = self.req_msg_id
        if self.result_code is not None:
            result['result_code'] = self.result_code
        if self.result_msg is not None:
            result['result_msg'] = self.result_msg
        result['product_context'] = []
        if self.product_context is not None:
            for k in self.product_context:
                result['product_context'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        self.product_context = []
        if m.get('product_context') is not None:
            for k in m.get('product_context'):
                temp_model = ProductExtContext()
                self.product_context.append(temp_model.from_map(k))
        return self


class QueryModelbackSubtenantRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        return self


class QueryModelbackSubtenantResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        channel_tenant: bool = None,
        sub_tenant_names: List[str] = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 用于判断是否为渠道租户，如果是渠道租户=true，如果是直客则返回false
        self.channel_tenant = channel_tenant
        # 返回的是该渠道租户下的二级租户信息
        self.sub_tenant_names = sub_tenant_names

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.req_msg_id is not None:
            result['req_msg_id'] = self.req_msg_id
        if self.result_code is not None:
            result['result_code'] = self.result_code
        if self.result_msg is not None:
            result['result_msg'] = self.result_msg
        if self.channel_tenant is not None:
            result['channel_tenant'] = self.channel_tenant
        if self.sub_tenant_names is not None:
            result['sub_tenant_names'] = self.sub_tenant_names
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('channel_tenant') is not None:
            self.channel_tenant = m.get('channel_tenant')
        if m.get('sub_tenant_names') is not None:
            self.sub_tenant_names = m.get('sub_tenant_names')
        return self


class QueryModelbackSubtenantnameRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        return self


class QueryModelbackSubtenantnameResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        channel_tenant: str = None,
        sub_tenant_names: List[str] = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 用于判断是否为渠道租户，如果是渠道租户=true，如果是直客则返回false
        self.channel_tenant = channel_tenant
        # 返回的是该渠道租户下的二级租户信息
        self.sub_tenant_names = sub_tenant_names

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.req_msg_id is not None:
            result['req_msg_id'] = self.req_msg_id
        if self.result_code is not None:
            result['result_code'] = self.result_code
        if self.result_msg is not None:
            result['result_msg'] = self.result_msg
        if self.channel_tenant is not None:
            result['channel_tenant'] = self.channel_tenant
        if self.sub_tenant_names is not None:
            result['sub_tenant_names'] = self.sub_tenant_names
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('channel_tenant') is not None:
            self.channel_tenant = m.get('channel_tenant')
        if m.get('sub_tenant_names') is not None:
            self.sub_tenant_names = m.get('sub_tenant_names')
        return self


class CreateAntcloudGatewayxFileUploadRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        api_code: str = None,
        file_label: str = None,
        file_metadata: str = None,
        file_name: str = None,
        mime_type: str = None,
        api_cluster: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 上传文件作用的openapi method
        self.api_code = api_code
        # 文件标签，多个标签;分割
        self.file_label = file_label
        # 自定义的文件元数据
        self.file_metadata = file_metadata
        # 文件名，不传则随机生成文件名
        self.file_name = file_name
        # 文件的多媒体类型
        self.mime_type = mime_type
        # 产品方的api归属集群，即productInstanceId
        self.api_cluster = api_cluster

    def validate(self):
        self.validate_required(self.api_code, 'api_code')
        if self.file_label is not None:
            self.validate_max_length(self.file_label, 'file_label', 100)
        if self.file_metadata is not None:
            self.validate_max_length(self.file_metadata, 'file_metadata', 1000)
        if self.file_name is not None:
            self.validate_max_length(self.file_name, 'file_name', 100)

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.api_code is not None:
            result['api_code'] = self.api_code
        if self.file_label is not None:
            result['file_label'] = self.file_label
        if self.file_metadata is not None:
            result['file_metadata'] = self.file_metadata
        if self.file_name is not None:
            result['file_name'] = self.file_name
        if self.mime_type is not None:
            result['mime_type'] = self.mime_type
        if self.api_cluster is not None:
            result['api_cluster'] = self.api_cluster
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('api_code') is not None:
            self.api_code = m.get('api_code')
        if m.get('file_label') is not None:
            self.file_label = m.get('file_label')
        if m.get('file_metadata') is not None:
            self.file_metadata = m.get('file_metadata')
        if m.get('file_name') is not None:
            self.file_name = m.get('file_name')
        if m.get('mime_type') is not None:
            self.mime_type = m.get('mime_type')
        if m.get('api_cluster') is not None:
            self.api_cluster = m.get('api_cluster')
        return self


class CreateAntcloudGatewayxFileUploadResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        expired_time: str = None,
        file_id: str = None,
        upload_headers: List[XNameValuePair] = None,
        upload_url: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 上传有效期
        self.expired_time = expired_time
        # 32位文件唯一id
        self.file_id = file_id
        # 放入http请求头里
        self.upload_headers = upload_headers
        # 文件上传地址
        self.upload_url = upload_url

    def validate(self):
        if self.expired_time is not None:
            self.validate_pattern(self.expired_time, 'expired_time', '\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})')
        if self.upload_headers:
            for k in self.upload_headers:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.req_msg_id is not None:
            result['req_msg_id'] = self.req_msg_id
        if self.result_code is not None:
            result['result_code'] = self.result_code
        if self.result_msg is not None:
            result['result_msg'] = self.result_msg
        if self.expired_time is not None:
            result['expired_time'] = self.expired_time
        if self.file_id is not None:
            result['file_id'] = self.file_id
        result['upload_headers'] = []
        if self.upload_headers is not None:
            for k in self.upload_headers:
                result['upload_headers'].append(k.to_map() if k else None)
        if self.upload_url is not None:
            result['upload_url'] = self.upload_url
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('expired_time') is not None:
            self.expired_time = m.get('expired_time')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        self.upload_headers = []
        if m.get('upload_headers') is not None:
            for k in m.get('upload_headers'):
                temp_model = XNameValuePair()
                self.upload_headers.append(temp_model.from_map(k))
        if m.get('upload_url') is not None:
            self.upload_url = m.get('upload_url')
        return self


