# -*- coding: utf-8 -*-
# This file is auto-generated, don't edit it. Thanks.
from Tea.model import TeaModel
from typing import List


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


class TestParamC(TeaModel):
    def __init__(
        self,
        string_param: str = None,
        number_param: int = None,
        boolean_param: bool = None,
        date_param: str = None,
        array_param: List[str] = None,
    ):
        # string_param
        self.string_param = string_param
        # number_param
        self.number_param = number_param
        # boolean_param
        self.boolean_param = boolean_param
        # date_param
        self.date_param = date_param
        # string
        self.array_param = array_param

    def validate(self):
        if self.date_param is not None:
            self.validate_pattern(self.date_param, 'date_param', '\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.string_param is not None:
            result['string_param'] = self.string_param
        if self.number_param is not None:
            result['number_param'] = self.number_param
        if self.boolean_param is not None:
            result['boolean_param'] = self.boolean_param
        if self.date_param is not None:
            result['date_param'] = self.date_param
        if self.array_param is not None:
            result['array_param'] = self.array_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('string_param') is not None:
            self.string_param = m.get('string_param')
        if m.get('number_param') is not None:
            self.number_param = m.get('number_param')
        if m.get('boolean_param') is not None:
            self.boolean_param = m.get('boolean_param')
        if m.get('date_param') is not None:
            self.date_param = m.get('date_param')
        if m.get('array_param') is not None:
            self.array_param = m.get('array_param')
        return self


class TestParamB(TeaModel):
    def __init__(
        self,
        string_param: str = None,
        number_param: int = None,
        boolean_param: bool = None,
        date_param: str = None,
        struct_param: TestParamC = None,
        struct_list_b: TestParamC = None,
    ):
        # string_param
        self.string_param = string_param
        # number_param
        self.number_param = number_param
        # boolean_param
        self.boolean_param = boolean_param
        # date_param
        self.date_param = date_param
        # struct_param
        self.struct_param = struct_param
        # aa
        self.struct_list_b = struct_list_b

    def validate(self):
        if self.date_param is not None:
            self.validate_pattern(self.date_param, 'date_param', '\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})')
        self.validate_required(self.struct_param, 'struct_param')
        if self.struct_param:
            self.struct_param.validate()
        if self.struct_list_b:
            self.struct_list_b.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.string_param is not None:
            result['string_param'] = self.string_param
        if self.number_param is not None:
            result['number_param'] = self.number_param
        if self.boolean_param is not None:
            result['boolean_param'] = self.boolean_param
        if self.date_param is not None:
            result['date_param'] = self.date_param
        if self.struct_param is not None:
            result['struct_param'] = self.struct_param.to_map()
        if self.struct_list_b is not None:
            result['struct_list_b'] = self.struct_list_b.to_map()
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('string_param') is not None:
            self.string_param = m.get('string_param')
        if m.get('number_param') is not None:
            self.number_param = m.get('number_param')
        if m.get('boolean_param') is not None:
            self.boolean_param = m.get('boolean_param')
        if m.get('date_param') is not None:
            self.date_param = m.get('date_param')
        if m.get('struct_param') is not None:
            temp_model = TestParamC()
            self.struct_param = temp_model.from_map(m['struct_param'])
        if m.get('struct_list_b') is not None:
            temp_model = TestParamC()
            self.struct_list_b = temp_model.from_map(m['struct_list_b'])
        return self


class ResultTest(TeaModel):
    def __init__(
        self,
        name: str = None,
    ):
        # 姓名
        self.name = name

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.name is not None:
            result['name'] = self.name
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('name') is not None:
            self.name = m.get('name')
        return self


class TestParamA(TeaModel):
    def __init__(
        self,
        string_param: str = None,
        number_param: int = None,
        boolean_param: bool = None,
        date_param: str = None,
        struct_parama: TestParamB = None,
        struct_list_a: List[TestParamB] = None,
    ):
        # string_param
        self.string_param = string_param
        # number_param
        self.number_param = number_param
        # boolean_param
        self.boolean_param = boolean_param
        # date_param
        self.date_param = date_param
        # struct_parama
        self.struct_parama = struct_parama
        # 结构体列表a
        self.struct_list_a = struct_list_a

    def validate(self):
        if self.date_param is not None:
            self.validate_pattern(self.date_param, 'date_param', '\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})')
        self.validate_required(self.struct_parama, 'struct_parama')
        if self.struct_parama:
            self.struct_parama.validate()
        if self.struct_list_a:
            for k in self.struct_list_a:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.string_param is not None:
            result['string_param'] = self.string_param
        if self.number_param is not None:
            result['number_param'] = self.number_param
        if self.boolean_param is not None:
            result['boolean_param'] = self.boolean_param
        if self.date_param is not None:
            result['date_param'] = self.date_param
        if self.struct_parama is not None:
            result['struct_parama'] = self.struct_parama.to_map()
        result['struct_list_a'] = []
        if self.struct_list_a is not None:
            for k in self.struct_list_a:
                result['struct_list_a'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('string_param') is not None:
            self.string_param = m.get('string_param')
        if m.get('number_param') is not None:
            self.number_param = m.get('number_param')
        if m.get('boolean_param') is not None:
            self.boolean_param = m.get('boolean_param')
        if m.get('date_param') is not None:
            self.date_param = m.get('date_param')
        if m.get('struct_parama') is not None:
            temp_model = TestParamB()
            self.struct_parama = temp_model.from_map(m['struct_parama'])
        self.struct_list_a = []
        if m.get('struct_list_a') is not None:
            for k in m.get('struct_list_a'):
                temp_model = TestParamB()
                self.struct_list_a.append(temp_model.from_map(k))
        return self


class TestParams(TeaModel):
    def __init__(
        self,
        parameter: TestParamA = None,
        string: str = None,
    ):
        # a
        self.parameter = parameter
        # string
        self.string = string

    def validate(self):
        if self.parameter:
            self.parameter.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.parameter is not None:
            result['parameter'] = self.parameter.to_map()
        if self.string is not None:
            result['string'] = self.string
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('parameter') is not None:
            temp_model = TestParamA()
            self.parameter = temp_model.from_map(m['parameter'])
        if m.get('string') is not None:
            self.string = m.get('string')
        return self


class OrderA(TeaModel):
    def __init__(
        self,
        aaa: str = None,
    ):
        # aa
        self.aaa = aaa

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.aaa is not None:
            result['aaa'] = self.aaa
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('aaa') is not None:
            self.aaa = m.get('aaa')
        return self


class McpTestStruct(TeaModel):
    def __init__(
        self,
        struct_string: str = None,
        struct_number: int = None,
        struct_boolean: bool = None,
        struct_date: str = None,
        struct_list: List[str] = None,
        struct_struct: ResultTest = None,
    ):
        # string入参
        self.struct_string = struct_string
        # number入参
        self.struct_number = struct_number
        # boolean入参
        self.struct_boolean = struct_boolean
        # date入参
        self.struct_date = struct_date
        # list_string入参
        self.struct_list = struct_list
        # struct入参
        self.struct_struct = struct_struct

    def validate(self):
        self.validate_required(self.struct_string, 'struct_string')
        self.validate_required(self.struct_number, 'struct_number')
        self.validate_required(self.struct_boolean, 'struct_boolean')
        self.validate_required(self.struct_date, 'struct_date')
        if self.struct_date is not None:
            self.validate_pattern(self.struct_date, 'struct_date', '\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})')
        self.validate_required(self.struct_list, 'struct_list')
        self.validate_required(self.struct_struct, 'struct_struct')
        if self.struct_struct:
            self.struct_struct.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.struct_string is not None:
            result['struct_string'] = self.struct_string
        if self.struct_number is not None:
            result['struct_number'] = self.struct_number
        if self.struct_boolean is not None:
            result['struct_boolean'] = self.struct_boolean
        if self.struct_date is not None:
            result['struct_date'] = self.struct_date
        if self.struct_list is not None:
            result['struct_list'] = self.struct_list
        if self.struct_struct is not None:
            result['struct_struct'] = self.struct_struct.to_map()
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('struct_string') is not None:
            self.struct_string = m.get('struct_string')
        if m.get('struct_number') is not None:
            self.struct_number = m.get('struct_number')
        if m.get('struct_boolean') is not None:
            self.struct_boolean = m.get('struct_boolean')
        if m.get('struct_date') is not None:
            self.struct_date = m.get('struct_date')
        if m.get('struct_list') is not None:
            self.struct_list = m.get('struct_list')
        if m.get('struct_struct') is not None:
            temp_model = ResultTest()
            self.struct_struct = temp_model.from_map(m['struct_struct'])
        return self


class CreateStructA(TeaModel):
    def __init__(
        self,
        timeouta: str = None,
    ):
        # 超时时间
        self.timeouta = timeouta

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.timeouta is not None:
            result['timeouta'] = self.timeouta
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('timeouta') is not None:
            self.timeouta = m.get('timeouta')
        return self


class InitPack(TeaModel):
    def __init__(
        self,
        time: str = None,
        operator: str = None,
        count: int = None,
    ):
        # 2022-11-07 14:48
        self.time = time
        # wanyi
        self.operator = operator
        # 1
        self.count = count

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.time is not None:
            result['time'] = self.time
        if self.operator is not None:
            result['operator'] = self.operator
        if self.count is not None:
            result['count'] = self.count
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('time') is not None:
            self.time = m.get('time')
        if m.get('operator') is not None:
            self.operator = m.get('operator')
        if m.get('count') is not None:
            self.count = m.get('count')
        return self


class SumBean(TeaModel):
    def __init__(
        self,
        a: int = None,
    ):
        # 1
        self.a = a

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.a is not None:
            result['a'] = self.a
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('a') is not None:
            self.a = m.get('a')
        return self


class TestDemo(TeaModel):
    def __init__(
        self,
        timeout: str = None,
    ):
        # a
        self.timeout = timeout

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.timeout is not None:
            result['timeout'] = self.timeout
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('timeout') is not None:
            self.timeout = m.get('timeout')
        return self


class DemoClass(TeaModel):
    def __init__(
        self,
        some_string: str = None,
        some_date: str = None,
        some_boolean: bool = None,
        some_int: int = None,
        some_list: List[str] = None,
    ):
        # 字符串测试
        self.some_string = some_string
        # 日期测试
        self.some_date = some_date
        # Boolean测试
        self.some_boolean = some_boolean
        # 整数测试
        self.some_int = some_int
        # 列表测试
        self.some_list = some_list

    def validate(self):
        self.validate_required(self.some_string, 'some_string')
        self.validate_required(self.some_date, 'some_date')
        if self.some_date is not None:
            self.validate_pattern(self.some_date, 'some_date', '\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})')
        self.validate_required(self.some_boolean, 'some_boolean')
        self.validate_required(self.some_int, 'some_int')
        if self.some_int is not None:
            self.validate_maximum(self.some_int, 'some_int', 2000)
            self.validate_minimum(self.some_int, 'some_int', 1)
        self.validate_required(self.some_list, 'some_list')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.some_string is not None:
            result['some_string'] = self.some_string
        if self.some_date is not None:
            result['some_date'] = self.some_date
        if self.some_boolean is not None:
            result['some_boolean'] = self.some_boolean
        if self.some_int is not None:
            result['some_int'] = self.some_int
        if self.some_list is not None:
            result['some_list'] = self.some_list
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('some_string') is not None:
            self.some_string = m.get('some_string')
        if m.get('some_date') is not None:
            self.some_date = m.get('some_date')
        if m.get('some_boolean') is not None:
            self.some_boolean = m.get('some_boolean')
        if m.get('some_int') is not None:
            self.some_int = m.get('some_int')
        if m.get('some_list') is not None:
            self.some_list = m.get('some_list')
        return self


class DemosdkStructA(TeaModel):
    def __init__(
        self,
        company_name: str = None,
        product_main_class: str = None,
        company_address: str = None,
        contact_name: str = None,
        contact_mobile: str = None,
    ):
        # 【公司名称】
        self.company_name = company_name
        # 【业务类型】
        self.product_main_class = product_main_class
        # 【公司地址】
        self.company_address = company_address
        # 【联系人】
        self.contact_name = contact_name
        # 【联系人手机号】
        self.contact_mobile = contact_mobile

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.company_name is not None:
            result['company_name'] = self.company_name
        if self.product_main_class is not None:
            result['product_main_class'] = self.product_main_class
        if self.company_address is not None:
            result['company_address'] = self.company_address
        if self.contact_name is not None:
            result['contact_name'] = self.contact_name
        if self.contact_mobile is not None:
            result['contact_mobile'] = self.contact_mobile
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('company_name') is not None:
            self.company_name = m.get('company_name')
        if m.get('product_main_class') is not None:
            self.product_main_class = m.get('product_main_class')
        if m.get('company_address') is not None:
            self.company_address = m.get('company_address')
        if m.get('contact_name') is not None:
            self.contact_name = m.get('contact_name')
        if m.get('contact_mobile') is not None:
            self.contact_mobile = m.get('contact_mobile')
        return self


class AsdAntchainDemosdkAsdwDdfRequest(TeaModel):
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


class AsdAntchainDemosdkAsdwDdfResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg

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
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        return self


