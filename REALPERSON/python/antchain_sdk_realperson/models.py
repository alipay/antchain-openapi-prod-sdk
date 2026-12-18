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


class OcrLocation(TeaModel):
    def __init__(
        self,
        top: str = None,
        left: str = None,
        width: str = None,
        height: str = None,
    ):
        # 表示定位位置的长方形左上顶点的垂直坐标
        self.top = top
        # 表示定位位置的长方形左上顶点的水平坐标
        self.left = left
        # 表示定位位置的长方形的宽度
        self.width = width
        # 表示定位位置的长方形的高度
        self.height = height

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.top is not None:
            result['top'] = self.top
        if self.left is not None:
            result['left'] = self.left
        if self.width is not None:
            result['width'] = self.width
        if self.height is not None:
            result['height'] = self.height
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('top') is not None:
            self.top = m.get('top')
        if m.get('left') is not None:
            self.left = m.get('left')
        if m.get('width') is not None:
            self.width = m.get('width')
        if m.get('height') is not None:
            self.height = m.get('height')
        return self


class CardQuality(TeaModel):
    def __init__(
        self,
        is_clear: str = None,
        is_clear_propobility: str = None,
        is_complete: str = None,
        is_complete_propobility: str = None,
        is_no_cover: str = None,
        is_no_cover_propobility: str = None,
    ):
        # 1-清晰
        # 0-不清晰
        # 
        self.is_clear = is_clear
        # 清晰度取值0-1，值越大表示图像质量越好，默认阈值0.5
        self.is_clear_propobility = is_clear_propobility
        # 1-边框/四角完整
        # 0-边框/四角不完整
        self.is_complete = is_complete
        # 取值0-1，值越大表示图像质量越好，默认阈值0.5
        self.is_complete_propobility = is_complete_propobility
        # 1-头像、关键字段无遮挡/马赛克
        # 0-头像、关键字段有遮挡/马赛克
        self.is_no_cover = is_no_cover
        # 有无遮挡propobility-取值0-1，值越大表示图像质量越好，默认阈值0.3
        self.is_no_cover_propobility = is_no_cover_propobility

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.is_clear is not None:
            result['is_clear'] = self.is_clear
        if self.is_clear_propobility is not None:
            result['is_clear_propobility'] = self.is_clear_propobility
        if self.is_complete is not None:
            result['is_complete'] = self.is_complete
        if self.is_complete_propobility is not None:
            result['is_complete_propobility'] = self.is_complete_propobility
        if self.is_no_cover is not None:
            result['is_no_cover'] = self.is_no_cover
        if self.is_no_cover_propobility is not None:
            result['is_no_cover_propobility'] = self.is_no_cover_propobility
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('is_clear') is not None:
            self.is_clear = m.get('is_clear')
        if m.get('is_clear_propobility') is not None:
            self.is_clear_propobility = m.get('is_clear_propobility')
        if m.get('is_complete') is not None:
            self.is_complete = m.get('is_complete')
        if m.get('is_complete_propobility') is not None:
            self.is_complete_propobility = m.get('is_complete_propobility')
        if m.get('is_no_cover') is not None:
            self.is_no_cover = m.get('is_no_cover')
        if m.get('is_no_cover_propobility') is not None:
            self.is_no_cover_propobility = m.get('is_no_cover_propobility')
        return self


class AudioMeta(TeaModel):
    def __init__(
        self,
        sample_freq: int = None,
        channels_num: int = None,
        bits: int = None,
        channel: int = None,
    ):
        # 采样率
        self.sample_freq = sample_freq
        # 音频道数
        self.channels_num = channels_num
        # 音频数据采样点所占位数
        self.bits = bits
        # 语音信道分离标识
        self.channel = channel

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.sample_freq is not None:
            result['sample_freq'] = self.sample_freq
        if self.channels_num is not None:
            result['channels_num'] = self.channels_num
        if self.bits is not None:
            result['bits'] = self.bits
        if self.channel is not None:
            result['channel'] = self.channel
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('sample_freq') is not None:
            self.sample_freq = m.get('sample_freq')
        if m.get('channels_num') is not None:
            self.channels_num = m.get('channels_num')
        if m.get('bits') is not None:
            self.bits = m.get('bits')
        if m.get('channel') is not None:
            self.channel = m.get('channel')
        return self


class Audio(TeaModel):
    def __init__(
        self,
        token: str = None,
        raw_data: str = None,
        audio_url: str = None,
    ):
        # 音频文件名称（单次请求保持唯一）
        self.token = token
        # 待认证的音频文件，base64编码格式
        self.raw_data = raw_data
        # 音频文件OSS地址
        self.audio_url = audio_url

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.token is not None:
            result['token'] = self.token
        if self.raw_data is not None:
            result['raw_data'] = self.raw_data
        if self.audio_url is not None:
            result['audio_url'] = self.audio_url
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('token') is not None:
            self.token = m.get('token')
        if m.get('raw_data') is not None:
            self.raw_data = m.get('raw_data')
        if m.get('audio_url') is not None:
            self.audio_url = m.get('audio_url')
        return self


class TransactionDetail(TeaModel):
    def __init__(
        self,
        trans_type: str = None,
        direction: str = None,
        ccy: str = None,
        amount: str = None,
        after_amount: str = None,
        creat_time: str = None,
        business_type: str = None,
    ):
        # 交易类型：RECHARGE 入金，TRANSFER 划拨 ，WITHDRAW 出金
        self.trans_type = trans_type
        # 余额方向：CR-贷款（收入）/ DR-借款（支出）
        self.direction = direction
        # 币种 CNY人民币
        self.ccy = ccy
        # 交易金额，单位：元，整数部分最长10位数，保留两位小数
        self.amount = amount
        # 交易后余额，单位：元，整数部分最长10位数，保留两位小数
        self.after_amount = after_amount
        # 创建时间，格式为：yyyy-MM-dd HH:mm:ss
        self.creat_time = creat_time
        # SHARE-分账
        # OFFSET_SHARE-差额分账
        # REFUND-退款
        # TRANSFER-转账
        # WITHDRAW-提现
        # CLEAR-资金清算
        # OTHER-其他
        # WITHDRAW_CANCEL-提现退回
        self.business_type = business_type

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.trans_type is not None:
            result['trans_type'] = self.trans_type
        if self.direction is not None:
            result['direction'] = self.direction
        if self.ccy is not None:
            result['ccy'] = self.ccy
        if self.amount is not None:
            result['amount'] = self.amount
        if self.after_amount is not None:
            result['after_amount'] = self.after_amount
        if self.creat_time is not None:
            result['creat_time'] = self.creat_time
        if self.business_type is not None:
            result['business_type'] = self.business_type
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('trans_type') is not None:
            self.trans_type = m.get('trans_type')
        if m.get('direction') is not None:
            self.direction = m.get('direction')
        if m.get('ccy') is not None:
            self.ccy = m.get('ccy')
        if m.get('amount') is not None:
            self.amount = m.get('amount')
        if m.get('after_amount') is not None:
            self.after_amount = m.get('after_amount')
        if m.get('creat_time') is not None:
            self.creat_time = m.get('creat_time')
        if m.get('business_type') is not None:
            self.business_type = m.get('business_type')
        return self


class DeviceInfo(TeaModel):
    def __init__(
        self,
        device_fingerprint: str = None,
        device_brand: str = None,
        device_model: str = None,
        os: str = None,
        os_version: str = None,
        rom_model: str = None,
        hard_disk: str = None,
        memory: str = None,
        camera_info: str = None,
        gateway_ip: str = None,
    ):
        # 设备指纹
        self.device_fingerprint = device_fingerprint
        # 设备制造商
        self.device_brand = device_brand
        # 设备具体型号
        self.device_model = device_model
        # 操作系统类型
        self.os = os
        # 操作系统版本
        self.os_version = os_version
        # 设备rom版本
        self.rom_model = rom_model
        # 设备硬盘信息
        self.hard_disk = hard_disk
        # 内存容量
        self.memory = memory
        # 设备网络ip
        self.camera_info = camera_info
        # 网关入口ip
        self.gateway_ip = gateway_ip

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.device_fingerprint is not None:
            result['device_fingerprint'] = self.device_fingerprint
        if self.device_brand is not None:
            result['device_brand'] = self.device_brand
        if self.device_model is not None:
            result['device_model'] = self.device_model
        if self.os is not None:
            result['os'] = self.os
        if self.os_version is not None:
            result['os_version'] = self.os_version
        if self.rom_model is not None:
            result['rom_model'] = self.rom_model
        if self.hard_disk is not None:
            result['hard_disk'] = self.hard_disk
        if self.memory is not None:
            result['memory'] = self.memory
        if self.camera_info is not None:
            result['camera_info'] = self.camera_info
        if self.gateway_ip is not None:
            result['gateway_ip'] = self.gateway_ip
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('device_fingerprint') is not None:
            self.device_fingerprint = m.get('device_fingerprint')
        if m.get('device_brand') is not None:
            self.device_brand = m.get('device_brand')
        if m.get('device_model') is not None:
            self.device_model = m.get('device_model')
        if m.get('os') is not None:
            self.os = m.get('os')
        if m.get('os_version') is not None:
            self.os_version = m.get('os_version')
        if m.get('rom_model') is not None:
            self.rom_model = m.get('rom_model')
        if m.get('hard_disk') is not None:
            self.hard_disk = m.get('hard_disk')
        if m.get('memory') is not None:
            self.memory = m.get('memory')
        if m.get('camera_info') is not None:
            self.camera_info = m.get('camera_info')
        if m.get('gateway_ip') is not None:
            self.gateway_ip = m.get('gateway_ip')
        return self


class Residency(TeaModel):
    def __init__(
        self,
        is_newest: str = None,
        is_losted: str = None,
        is_expired: str = None,
        residency_status: str = None,
    ):
        # 证件是否最新（1 最新、0非最新）
        self.is_newest = is_newest
        # 证件是否挂失（1 挂失、0非挂失）
        self.is_losted = is_losted
        # 证件是否过期（1 过期、0非过期）
        self.is_expired = is_expired
        # 户籍状态
        # 0 有效
        # 1 有效（户籍迁出，但未迁入）
        # 2 无效（死亡、失踪、迁出、服 兵役、出国境定居、消除重复登记人口、冻结户口、重载注销等）
        self.residency_status = residency_status

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.is_newest is not None:
            result['is_newest'] = self.is_newest
        if self.is_losted is not None:
            result['is_losted'] = self.is_losted
        if self.is_expired is not None:
            result['is_expired'] = self.is_expired
        if self.residency_status is not None:
            result['residency_status'] = self.residency_status
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('is_newest') is not None:
            self.is_newest = m.get('is_newest')
        if m.get('is_losted') is not None:
            self.is_losted = m.get('is_losted')
        if m.get('is_expired') is not None:
            self.is_expired = m.get('is_expired')
        if m.get('residency_status') is not None:
            self.residency_status = m.get('residency_status')
        return self


class CarInfoDetail(TeaModel):
    def __init__(
        self,
        clxh: str = None,
        engine_code: str = None,
        engine_model: str = None,
        production_time: str = None,
        brand_name: str = None,
        series_name: str = None,
        model_year: str = None,
        vehicle_name: str = None,
        guide_price: str = None,
        color: str = None,
        vehicle_level: str = None,
        vehicle_type: str = None,
        body_struct: str = None,
        fuel_type: str = None,
        drive_way: str = None,
        chassis_model: str = None,
        emission_standard: str = None,
        displacement: str = None,
        length: str = None,
        width: str = None,
        height: str = None,
        total_mass: str = None,
        curb_weight: str = None,
        tire_distance_before: str = None,
        tire_distance_after: str = None,
        axes_number: str = None,
        wheel_base: str = None,
        seating_capacity: str = None,
        approved_load: str = None,
        quasi_traction: str = None,
        tire_size: str = None,
        tire_number: str = None,
        transmission: str = None,
        power: str = None,
        fuel_consumption: str = None,
        environmental_standards: str = None,
    ):
        # 车辆型号
        self.clxh = clxh
        # 发动机号
        self.engine_code = engine_code
        # 发动机型号
        self.engine_model = engine_model
        # 生产时间
        self.production_time = production_time
        # 品牌名称
        self.brand_name = brand_name
        # 高尔夫(第七代,2014-)
        self.series_name = series_name
        # 年款
        self.model_year = model_year
        # 款型名称
        self.vehicle_name = vehicle_name
        # 指导价
        self.guide_price = guide_price
        # 车身颜色
        self.color = color
        # 车型级别
        self.vehicle_level = vehicle_level
        # 车型种类
        self.vehicle_type = vehicle_type
        # 车身结构
        self.body_struct = body_struct
        # 燃料种类
        self.fuel_type = fuel_type
        # 驱动方式
        self.drive_way = drive_way
        # 底盘型号-商用车用
        self.chassis_model = chassis_model
        # 排放标准
        self.emission_standard = emission_standard
        # 排量
        self.displacement = displacement
        # 长
        self.length = length
        # 宽
        self.width = width
        # 高
        self.height = height
        # 总质量
        self.total_mass = total_mass
        # 整备质量
        self.curb_weight = curb_weight
        # 前轮距
        self.tire_distance_before = tire_distance_before
        # 后轮距
        self.tire_distance_after = tire_distance_after
        # 轴数
        self.axes_number = axes_number
        # 轴距
        self.wheel_base = wheel_base
        # 座位数
        self.seating_capacity = seating_capacity
        # 核定载质量
        self.approved_load = approved_load
        # 准牵引总质量
        self.quasi_traction = quasi_traction
        # 轮胎规格
        self.tire_size = tire_size
        # 轮胎数
        self.tire_number = tire_number
        # 变速箱
        self.transmission = transmission
        # 功率
        self.power = power
        # 油耗
        self.fuel_consumption = fuel_consumption
        # 环保标准
        self.environmental_standards = environmental_standards

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.clxh is not None:
            result['clxh'] = self.clxh
        if self.engine_code is not None:
            result['engine_code'] = self.engine_code
        if self.engine_model is not None:
            result['engine_model'] = self.engine_model
        if self.production_time is not None:
            result['production_time'] = self.production_time
        if self.brand_name is not None:
            result['brand_name'] = self.brand_name
        if self.series_name is not None:
            result['series_name'] = self.series_name
        if self.model_year is not None:
            result['model_year'] = self.model_year
        if self.vehicle_name is not None:
            result['vehicle_name'] = self.vehicle_name
        if self.guide_price is not None:
            result['guide_price'] = self.guide_price
        if self.color is not None:
            result['color'] = self.color
        if self.vehicle_level is not None:
            result['vehicle_level'] = self.vehicle_level
        if self.vehicle_type is not None:
            result['vehicle_type'] = self.vehicle_type
        if self.body_struct is not None:
            result['body_struct'] = self.body_struct
        if self.fuel_type is not None:
            result['fuel_type'] = self.fuel_type
        if self.drive_way is not None:
            result['drive_way'] = self.drive_way
        if self.chassis_model is not None:
            result['chassis_model'] = self.chassis_model
        if self.emission_standard is not None:
            result['emission_standard'] = self.emission_standard
        if self.displacement is not None:
            result['displacement'] = self.displacement
        if self.length is not None:
            result['length'] = self.length
        if self.width is not None:
            result['width'] = self.width
        if self.height is not None:
            result['height'] = self.height
        if self.total_mass is not None:
            result['total_mass'] = self.total_mass
        if self.curb_weight is not None:
            result['curb_weight'] = self.curb_weight
        if self.tire_distance_before is not None:
            result['tire_distance_before'] = self.tire_distance_before
        if self.tire_distance_after is not None:
            result['tire_distance_after'] = self.tire_distance_after
        if self.axes_number is not None:
            result['axes_number'] = self.axes_number
        if self.wheel_base is not None:
            result['wheel_base'] = self.wheel_base
        if self.seating_capacity is not None:
            result['seating_capacity'] = self.seating_capacity
        if self.approved_load is not None:
            result['approved_load'] = self.approved_load
        if self.quasi_traction is not None:
            result['quasi_traction'] = self.quasi_traction
        if self.tire_size is not None:
            result['tire_size'] = self.tire_size
        if self.tire_number is not None:
            result['tire_number'] = self.tire_number
        if self.transmission is not None:
            result['transmission'] = self.transmission
        if self.power is not None:
            result['power'] = self.power
        if self.fuel_consumption is not None:
            result['fuel_consumption'] = self.fuel_consumption
        if self.environmental_standards is not None:
            result['environmental_standards'] = self.environmental_standards
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('clxh') is not None:
            self.clxh = m.get('clxh')
        if m.get('engine_code') is not None:
            self.engine_code = m.get('engine_code')
        if m.get('engine_model') is not None:
            self.engine_model = m.get('engine_model')
        if m.get('production_time') is not None:
            self.production_time = m.get('production_time')
        if m.get('brand_name') is not None:
            self.brand_name = m.get('brand_name')
        if m.get('series_name') is not None:
            self.series_name = m.get('series_name')
        if m.get('model_year') is not None:
            self.model_year = m.get('model_year')
        if m.get('vehicle_name') is not None:
            self.vehicle_name = m.get('vehicle_name')
        if m.get('guide_price') is not None:
            self.guide_price = m.get('guide_price')
        if m.get('color') is not None:
            self.color = m.get('color')
        if m.get('vehicle_level') is not None:
            self.vehicle_level = m.get('vehicle_level')
        if m.get('vehicle_type') is not None:
            self.vehicle_type = m.get('vehicle_type')
        if m.get('body_struct') is not None:
            self.body_struct = m.get('body_struct')
        if m.get('fuel_type') is not None:
            self.fuel_type = m.get('fuel_type')
        if m.get('drive_way') is not None:
            self.drive_way = m.get('drive_way')
        if m.get('chassis_model') is not None:
            self.chassis_model = m.get('chassis_model')
        if m.get('emission_standard') is not None:
            self.emission_standard = m.get('emission_standard')
        if m.get('displacement') is not None:
            self.displacement = m.get('displacement')
        if m.get('length') is not None:
            self.length = m.get('length')
        if m.get('width') is not None:
            self.width = m.get('width')
        if m.get('height') is not None:
            self.height = m.get('height')
        if m.get('total_mass') is not None:
            self.total_mass = m.get('total_mass')
        if m.get('curb_weight') is not None:
            self.curb_weight = m.get('curb_weight')
        if m.get('tire_distance_before') is not None:
            self.tire_distance_before = m.get('tire_distance_before')
        if m.get('tire_distance_after') is not None:
            self.tire_distance_after = m.get('tire_distance_after')
        if m.get('axes_number') is not None:
            self.axes_number = m.get('axes_number')
        if m.get('wheel_base') is not None:
            self.wheel_base = m.get('wheel_base')
        if m.get('seating_capacity') is not None:
            self.seating_capacity = m.get('seating_capacity')
        if m.get('approved_load') is not None:
            self.approved_load = m.get('approved_load')
        if m.get('quasi_traction') is not None:
            self.quasi_traction = m.get('quasi_traction')
        if m.get('tire_size') is not None:
            self.tire_size = m.get('tire_size')
        if m.get('tire_number') is not None:
            self.tire_number = m.get('tire_number')
        if m.get('transmission') is not None:
            self.transmission = m.get('transmission')
        if m.get('power') is not None:
            self.power = m.get('power')
        if m.get('fuel_consumption') is not None:
            self.fuel_consumption = m.get('fuel_consumption')
        if m.get('environmental_standards') is not None:
            self.environmental_standards = m.get('environmental_standards')
        return self


class AccInfo(TeaModel):
    def __init__(
        self,
        cert_no: str = None,
        cert_name: str = None,
        bank_card: str = None,
        mobile: str = None,
        card_type: str = None,
    ):
        # 身份证号
        self.cert_no = cert_no
        # 持卡人姓名
        self.cert_name = cert_name
        # 银行卡号
        self.bank_card = bank_card
        # 手机号
        self.mobile = mobile
        # 银行卡类型，
        # 0：借记卡
        # 1：信用卡
        self.card_type = card_type

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.bank_card is not None:
            result['bank_card'] = self.bank_card
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.card_type is not None:
            result['card_type'] = self.card_type
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('bank_card') is not None:
            self.bank_card = m.get('bank_card')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('card_type') is not None:
            self.card_type = m.get('card_type')
        return self


class AigcRiskResult(TeaModel):
    def __init__(
        self,
        aigc_risk_level: str = None,
        deepfake_score: str = None,
        deepfake_result: str = None,
        video_forgery_score: str = None,
        video_forgery_result: str = None,
    ):
        # AIGC风险检测评分
        self.aigc_risk_level = aigc_risk_level
        # 图像伪造分数
        self.deepfake_score = deepfake_score
        # 图像伪造结论
        self.deepfake_result = deepfake_result
        # 视频伪造分数
        self.video_forgery_score = video_forgery_score
        # 视频伪造结论
        self.video_forgery_result = video_forgery_result

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.aigc_risk_level is not None:
            result['aigc_risk_level'] = self.aigc_risk_level
        if self.deepfake_score is not None:
            result['deepfake_score'] = self.deepfake_score
        if self.deepfake_result is not None:
            result['deepfake_result'] = self.deepfake_result
        if self.video_forgery_score is not None:
            result['video_forgery_score'] = self.video_forgery_score
        if self.video_forgery_result is not None:
            result['video_forgery_result'] = self.video_forgery_result
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('aigc_risk_level') is not None:
            self.aigc_risk_level = m.get('aigc_risk_level')
        if m.get('deepfake_score') is not None:
            self.deepfake_score = m.get('deepfake_score')
        if m.get('deepfake_result') is not None:
            self.deepfake_result = m.get('deepfake_result')
        if m.get('video_forgery_score') is not None:
            self.video_forgery_score = m.get('video_forgery_score')
        if m.get('video_forgery_result') is not None:
            self.video_forgery_result = m.get('video_forgery_result')
        return self


class CarInfo(TeaModel):
    def __init__(
        self,
        high_frequency: str = None,
        value: str = None,
        type: str = None,
        time: str = None,
    ):
        # 是否高频使用，格式：YES/NO
        self.high_frequency = high_frequency
        # 车辆价值区间，格式：1，2，3...
        self.value = value
        # 车辆类型，格式：1，2，3
        self.type = type
        # 登记时间
        self.time = time

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.high_frequency is not None:
            result['high_frequency'] = self.high_frequency
        if self.value is not None:
            result['value'] = self.value
        if self.type is not None:
            result['type'] = self.type
        if self.time is not None:
            result['time'] = self.time
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('high_frequency') is not None:
            self.high_frequency = m.get('high_frequency')
        if m.get('value') is not None:
            self.value = m.get('value')
        if m.get('type') is not None:
            self.type = m.get('type')
        if m.get('time') is not None:
            self.time = m.get('time')
        return self


class DeviceRiskInfo(TeaModel):
    def __init__(
        self,
        is_device_rooted: bool = None,
        is_device_hooked: bool = None,
        is_custom_rom: bool = None,
        is_cloud_phone: bool = None,
        is_emulator: bool = None,
        has_virtual_camera: bool = None,
        is_using_virtual_camera: bool = None,
        has_repack_risk: bool = None,
        is_multi_instance: bool = None,
        is_fake_location: bool = None,
        has_other_injection: bool = None,
        has_atuomation_tools: bool = None,
        risk_sdk_json: str = None,
    ):
        # 设备是否root
        self.is_device_rooted = is_device_rooted
        # 设备是否hook
        self.is_device_hooked = is_device_hooked
        # 设备是否使用定制rom
        self.is_custom_rom = is_custom_rom
        # 设备是否是云手机
        self.is_cloud_phone = is_cloud_phone
        # 是否为模拟器
        self.is_emulator = is_emulator
        # 设备是否支持虚拟摄像头
        self.has_virtual_camera = has_virtual_camera
        # 设备是否使用虚拟摄像头
        self.is_using_virtual_camera = is_using_virtual_camera
        # 设备是否有重打包风险
        self.has_repack_risk = has_repack_risk
        # 设备是否多开
        self.is_multi_instance = is_multi_instance
        # 设备是否开启虚拟定位
        self.is_fake_location = is_fake_location
        # 有其他注入行为
        self.has_other_injection = has_other_injection
        # 设备是否有其他自动化工具
        self.has_atuomation_tools = has_atuomation_tools
        # 风险sdk的JSON格式数据
        self.risk_sdk_json = risk_sdk_json

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.is_device_rooted is not None:
            result['is_device_rooted'] = self.is_device_rooted
        if self.is_device_hooked is not None:
            result['is_device_hooked'] = self.is_device_hooked
        if self.is_custom_rom is not None:
            result['is_custom_rom'] = self.is_custom_rom
        if self.is_cloud_phone is not None:
            result['is_cloud_phone'] = self.is_cloud_phone
        if self.is_emulator is not None:
            result['is_emulator'] = self.is_emulator
        if self.has_virtual_camera is not None:
            result['has_virtual_camera'] = self.has_virtual_camera
        if self.is_using_virtual_camera is not None:
            result['is_using_virtual_camera'] = self.is_using_virtual_camera
        if self.has_repack_risk is not None:
            result['has_repack_risk'] = self.has_repack_risk
        if self.is_multi_instance is not None:
            result['is_multi_instance'] = self.is_multi_instance
        if self.is_fake_location is not None:
            result['is_fake_location'] = self.is_fake_location
        if self.has_other_injection is not None:
            result['has_other_injection'] = self.has_other_injection
        if self.has_atuomation_tools is not None:
            result['has_atuomation_tools'] = self.has_atuomation_tools
        if self.risk_sdk_json is not None:
            result['risk_sdk_json'] = self.risk_sdk_json
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('is_device_rooted') is not None:
            self.is_device_rooted = m.get('is_device_rooted')
        if m.get('is_device_hooked') is not None:
            self.is_device_hooked = m.get('is_device_hooked')
        if m.get('is_custom_rom') is not None:
            self.is_custom_rom = m.get('is_custom_rom')
        if m.get('is_cloud_phone') is not None:
            self.is_cloud_phone = m.get('is_cloud_phone')
        if m.get('is_emulator') is not None:
            self.is_emulator = m.get('is_emulator')
        if m.get('has_virtual_camera') is not None:
            self.has_virtual_camera = m.get('has_virtual_camera')
        if m.get('is_using_virtual_camera') is not None:
            self.is_using_virtual_camera = m.get('is_using_virtual_camera')
        if m.get('has_repack_risk') is not None:
            self.has_repack_risk = m.get('has_repack_risk')
        if m.get('is_multi_instance') is not None:
            self.is_multi_instance = m.get('is_multi_instance')
        if m.get('is_fake_location') is not None:
            self.is_fake_location = m.get('is_fake_location')
        if m.get('has_other_injection') is not None:
            self.has_other_injection = m.get('has_other_injection')
        if m.get('has_atuomation_tools') is not None:
            self.has_atuomation_tools = m.get('has_atuomation_tools')
        if m.get('risk_sdk_json') is not None:
            self.risk_sdk_json = m.get('risk_sdk_json')
        return self


class RiskInfo(TeaModel):
    def __init__(
        self,
        copy: str = None,
        reshoot: str = None,
        image_status: List[str] = None,
        risk_type: List[str] = None,
        card_quality: CardQuality = None,
        idcard_number_type: str = None,
    ):
        # 是否为复印件（仅身份证、银行卡含该字段）。0：否，1：是
        self.copy = copy
        # 是否翻拍（仅身份证含该字段）。0：否，1：是
        self.reshoot = reshoot
        # normal-识别正常
        # non_idcard-上传的图片中不包含身份证
        # blurred-身份证模糊
        # other_type_card-其他类型证照
        # over_exposure-身份证关键字段反光或过曝
        # over_dark-身份证欠曝（亮度过低）
        # unknown-未知状态
        self.image_status = image_status
        # 输入参数 risk_info_type=true 时，则返回该字段，判断身份证是否存在风险，返回值：
        # normal-正常身份证；
        # copy-复印件；
        # temporary-临时身份证；
        # screen-翻拍；
        # PS-被PS修改；
        # unknown-其他未知情况
        self.risk_type = risk_type
        # 图片质量
        self.card_quality = card_quality
        # 证件一致性
        self.idcard_number_type = idcard_number_type

    def validate(self):
        if self.card_quality:
            self.card_quality.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.copy is not None:
            result['copy'] = self.copy
        if self.reshoot is not None:
            result['reshoot'] = self.reshoot
        if self.image_status is not None:
            result['image_status'] = self.image_status
        if self.risk_type is not None:
            result['risk_type'] = self.risk_type
        if self.card_quality is not None:
            result['card_quality'] = self.card_quality.to_map()
        if self.idcard_number_type is not None:
            result['idcard_number_type'] = self.idcard_number_type
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('copy') is not None:
            self.copy = m.get('copy')
        if m.get('reshoot') is not None:
            self.reshoot = m.get('reshoot')
        if m.get('image_status') is not None:
            self.image_status = m.get('image_status')
        if m.get('risk_type') is not None:
            self.risk_type = m.get('risk_type')
        if m.get('card_quality') is not None:
            temp_model = CardQuality()
            self.card_quality = temp_model.from_map(m['card_quality'])
        if m.get('idcard_number_type') is not None:
            self.idcard_number_type = m.get('idcard_number_type')
        return self


class ShareRefundInfo(TeaModel):
    def __init__(
        self,
        merchant_id: str = None,
        amount: str = None,
    ):
        # 商户id
        self.merchant_id = merchant_id
        # 分账金额,整数、单位为分
        self.amount = amount

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.merchant_id is not None:
            result['merchant_id'] = self.merchant_id
        if self.amount is not None:
            result['amount'] = self.amount
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('merchant_id') is not None:
            self.merchant_id = m.get('merchant_id')
        if m.get('amount') is not None:
            self.amount = m.get('amount')
        return self


class ShareInfo(TeaModel):
    def __init__(
        self,
        merchant_id: str = None,
        amount: str = None,
    ):
        # 商户id
        self.merchant_id = merchant_id
        # 分账金额,整数、单位为分
        self.amount = amount

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.merchant_id is not None:
            result['merchant_id'] = self.merchant_id
        if self.amount is not None:
            result['amount'] = self.amount
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('merchant_id') is not None:
            self.merchant_id = m.get('merchant_id')
        if m.get('amount') is not None:
            self.amount = m.get('amount')
        return self


class OcrInfo(TeaModel):
    def __init__(
        self,
        side: str = None,
        photo: str = None,
        photo_location: OcrLocation = None,
        card_image: str = None,
        card_location: OcrLocation = None,
        name: str = None,
        sex: str = None,
        nationality: str = None,
        birth: str = None,
        address: str = None,
        num: str = None,
        start_date: str = None,
        end_date: str = None,
        issue: str = None,
        bank_card_type: str = None,
        bank_name: str = None,
        card_number: str = None,
        valid_to_date: str = None,
        title: str = None,
        date_of_expiry: str = None,
        change_num: str = None,
        first_issue: str = None,
        driver_class: str = None,
        doc_num: str = None,
        issue_time: str = None,
        current_time: str = None,
        bar_code: str = None,
        points: str = None,
        remark: str = None,
        status: str = None,
        vehicle: str = None,
        model: str = None,
        type: str = None,
        useage: str = None,
        eng_num: str = None,
        plate: str = None,
        inspec_record: str = None,
        load: str = None,
        curb_mass: str = None,
        overall_dimension: str = None,
        seating: str = None,
        gross_mass: str = None,
        fuel: str = None,
        traction_mass: str = None,
        chip_num: str = None,
        passport_type: str = None,
        surname: str = None,
        given_name: str = None,
        passport_number: str = None,
        name_en: str = None,
        birth_place_en: str = None,
        birth_place: str = None,
        country: str = None,
        birth_date: str = None,
        birth_date_ymd: str = None,
        issue_date_ymd: str = None,
        issue_place_en: str = None,
        issue_place: str = None,
        issue_authority_en: str = None,
        issue_authority: str = None,
        id_number: str = None,
        mrz_line_1: str = None,
        mrz_line_2: str = None,
        permit_type: str = None,
        name_cn: str = None,
        valid_period: str = None,
        permit_number: str = None,
        mrz_code: str = None,
    ):
        # 当识别到身份证是人像面时返回FACE，国徽面时返回BACK
        self.side = side
        # 当请求参数 return_photo = true时返回，头像切图的 base64 编码（无编码头，需自行处理）
        # *当服务降级时，返回null
        self.photo = photo
        # {}	当请求参数 return_photo = true时返回，头像的位置信息（坐标0点为左上角）
        # *当服务降级时，返回null
        self.photo_location = photo_location
        # 当请求参数 return_card = true时返回，身份证裁剪切图的 base64 编码（无编码头，需自行处理）
        # *当服务降级时，返回null
        self.card_image = card_image
        # 当请求参数 return_card = true时返回，身份证裁剪切图的位置信息（坐标0点为左上角）
        # *当服务降级时，返回null
        self.card_location = card_location
        # 姓名
        self.name = name
        # 性别
        self.sex = sex
        # 民族
        self.nationality = nationality
        # 出生日期（yyyyMMdd格式）
        self.birth = birth
        # 住址
        self.address = address
        # 身份证号
        self.num = num
        # 发证日期（yyyyMMdd格式）
        self.start_date = start_date
        # 到期日（yyyyMMdd格式）。
        # 如果是长期身份证，该字段内容为“长期”（不含引号）。
        self.end_date = end_date
        # 签发机关
        self.issue = issue
        # 银行卡类型（CC（贷记卡），SCC（准贷记卡），DCC（存贷合一卡），DC（储蓄卡），PC（预付卡））
        self.bank_card_type = bank_card_type
        # 银行名，不能识别时为空
        self.bank_name = bank_name
        # 银行卡号
        self.card_number = card_number
        # 有效期至
        self.valid_to_date = valid_to_date
        # 证件类别
        self.title = title
        # 有效期限(yyyy.MM.dd-yyyy.MM.dd格式)
        self.date_of_expiry = date_of_expiry
        # 换证次数
        self.change_num = change_num
        # 初次领证日期
        self.first_issue = first_issue
        # 准驾车型
        self.driver_class = driver_class
        # 档案编号
        self.doc_num = doc_num
        # 电子驾驶证生成时间
        self.issue_time = issue_time
        # 当前时间
        self.current_time = current_time
        # 条形码编号
        self.bar_code = bar_code
        # 累计记分
        self.points = points
        # 记录
        self.remark = remark
        # 状态
        self.status = status
        # 车辆识别代号
        self.vehicle = vehicle
        # 品牌型号
        self.model = model
        # 车辆类型
        self.type = type
        # 使用性质
        self.useage = useage
        # 发动机号码
        self.eng_num = eng_num
        # 车牌号码
        self.plate = plate
        # 检验记录
        self.inspec_record = inspec_record
        # 核定载质量
        self.load = load
        # 整备质量
        self.curb_mass = curb_mass
        # 外廓尺寸
        self.overall_dimension = overall_dimension
        # 核定载人数
        self.seating = seating
        # 总质量
        self.gross_mass = gross_mass
        # 燃油类型
        self.fuel = fuel
        # 准牵引总质量
        self.traction_mass = traction_mass
        # 证芯编号
        self.chip_num = chip_num
        # 证件类别
        self.passport_type = passport_type
        # 姓
        self.surname = surname
        # 名
        self.given_name = given_name
        # 护照号码
        self.passport_number = passport_number
        # 英文姓名
        self.name_en = name_en
        # 英文出生地
        self.birth_place_en = birth_place_en
        # 非英文出生地
        self.birth_place = birth_place
        # 国籍
        self.country = country
        # 出生日期
        self.birth_date = birth_date
        # 出生日期（年月日）
        self.birth_date_ymd = birth_date_ymd
        # 签发日期
        self.issue_date_ymd = issue_date_ymd
        # 签发地
        self.issue_place_en = issue_place_en
        # 非英文签发地
        self.issue_place = issue_place
        # 签发机关
        self.issue_authority_en = issue_authority_en
        # 中华人民共和国国家移民管理局
        self.issue_authority = issue_authority
        # 身份号
        self.id_number = id_number
        # 机读码一
        self.mrz_line_1 = mrz_line_1
        # 机读码二
        self.mrz_line_2 = mrz_line_2
        # 证件类别
        self.permit_type = permit_type
        # 中文姓名
        self.name_cn = name_cn
        # 有效期限 (yyyy.MM.dd-yyyy.MM.dd)
        self.valid_period = valid_period
        # 证件号码
        self.permit_number = permit_number
        # 机读码
        self.mrz_code = mrz_code

    def validate(self):
        if self.photo_location:
            self.photo_location.validate()
        if self.card_location:
            self.card_location.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.side is not None:
            result['side'] = self.side
        if self.photo is not None:
            result['photo'] = self.photo
        if self.photo_location is not None:
            result['photo_location'] = self.photo_location.to_map()
        if self.card_image is not None:
            result['card_image'] = self.card_image
        if self.card_location is not None:
            result['card_location'] = self.card_location.to_map()
        if self.name is not None:
            result['name'] = self.name
        if self.sex is not None:
            result['sex'] = self.sex
        if self.nationality is not None:
            result['nationality'] = self.nationality
        if self.birth is not None:
            result['birth'] = self.birth
        if self.address is not None:
            result['address'] = self.address
        if self.num is not None:
            result['num'] = self.num
        if self.start_date is not None:
            result['start_date'] = self.start_date
        if self.end_date is not None:
            result['end_date'] = self.end_date
        if self.issue is not None:
            result['issue'] = self.issue
        if self.bank_card_type is not None:
            result['bank_card_type'] = self.bank_card_type
        if self.bank_name is not None:
            result['bank_name'] = self.bank_name
        if self.card_number is not None:
            result['card_number'] = self.card_number
        if self.valid_to_date is not None:
            result['valid_to_date'] = self.valid_to_date
        if self.title is not None:
            result['title'] = self.title
        if self.date_of_expiry is not None:
            result['date_of_expiry'] = self.date_of_expiry
        if self.change_num is not None:
            result['change_num'] = self.change_num
        if self.first_issue is not None:
            result['first_issue'] = self.first_issue
        if self.driver_class is not None:
            result['driver_class'] = self.driver_class
        if self.doc_num is not None:
            result['doc_num'] = self.doc_num
        if self.issue_time is not None:
            result['issue_time'] = self.issue_time
        if self.current_time is not None:
            result['current_time'] = self.current_time
        if self.bar_code is not None:
            result['bar_code'] = self.bar_code
        if self.points is not None:
            result['points'] = self.points
        if self.remark is not None:
            result['remark'] = self.remark
        if self.status is not None:
            result['status'] = self.status
        if self.vehicle is not None:
            result['vehicle'] = self.vehicle
        if self.model is not None:
            result['model'] = self.model
        if self.type is not None:
            result['type'] = self.type
        if self.useage is not None:
            result['useage'] = self.useage
        if self.eng_num is not None:
            result['eng_num'] = self.eng_num
        if self.plate is not None:
            result['plate'] = self.plate
        if self.inspec_record is not None:
            result['inspec_record'] = self.inspec_record
        if self.load is not None:
            result['load'] = self.load
        if self.curb_mass is not None:
            result['curb_mass'] = self.curb_mass
        if self.overall_dimension is not None:
            result['overall_dimension'] = self.overall_dimension
        if self.seating is not None:
            result['seating'] = self.seating
        if self.gross_mass is not None:
            result['gross_mass'] = self.gross_mass
        if self.fuel is not None:
            result['fuel'] = self.fuel
        if self.traction_mass is not None:
            result['traction_mass'] = self.traction_mass
        if self.chip_num is not None:
            result['chip_num'] = self.chip_num
        if self.passport_type is not None:
            result['passport_type'] = self.passport_type
        if self.surname is not None:
            result['surname'] = self.surname
        if self.given_name is not None:
            result['given_name'] = self.given_name
        if self.passport_number is not None:
            result['passport_number'] = self.passport_number
        if self.name_en is not None:
            result['name_en'] = self.name_en
        if self.birth_place_en is not None:
            result['birth_place_en'] = self.birth_place_en
        if self.birth_place is not None:
            result['birth_place'] = self.birth_place
        if self.country is not None:
            result['country'] = self.country
        if self.birth_date is not None:
            result['birth_date'] = self.birth_date
        if self.birth_date_ymd is not None:
            result['birth_date_ymd'] = self.birth_date_ymd
        if self.issue_date_ymd is not None:
            result['issue_date_ymd'] = self.issue_date_ymd
        if self.issue_place_en is not None:
            result['issue_place_en'] = self.issue_place_en
        if self.issue_place is not None:
            result['issue_place'] = self.issue_place
        if self.issue_authority_en is not None:
            result['issue_authority_en'] = self.issue_authority_en
        if self.issue_authority is not None:
            result['issue_authority'] = self.issue_authority
        if self.id_number is not None:
            result['id_number'] = self.id_number
        if self.mrz_line_1 is not None:
            result['mrz_line1'] = self.mrz_line_1
        if self.mrz_line_2 is not None:
            result['mrz_line2'] = self.mrz_line_2
        if self.permit_type is not None:
            result['permit_type'] = self.permit_type
        if self.name_cn is not None:
            result['name_cn'] = self.name_cn
        if self.valid_period is not None:
            result['valid_period'] = self.valid_period
        if self.permit_number is not None:
            result['permit_number'] = self.permit_number
        if self.mrz_code is not None:
            result['mrz_code'] = self.mrz_code
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('side') is not None:
            self.side = m.get('side')
        if m.get('photo') is not None:
            self.photo = m.get('photo')
        if m.get('photo_location') is not None:
            temp_model = OcrLocation()
            self.photo_location = temp_model.from_map(m['photo_location'])
        if m.get('card_image') is not None:
            self.card_image = m.get('card_image')
        if m.get('card_location') is not None:
            temp_model = OcrLocation()
            self.card_location = temp_model.from_map(m['card_location'])
        if m.get('name') is not None:
            self.name = m.get('name')
        if m.get('sex') is not None:
            self.sex = m.get('sex')
        if m.get('nationality') is not None:
            self.nationality = m.get('nationality')
        if m.get('birth') is not None:
            self.birth = m.get('birth')
        if m.get('address') is not None:
            self.address = m.get('address')
        if m.get('num') is not None:
            self.num = m.get('num')
        if m.get('start_date') is not None:
            self.start_date = m.get('start_date')
        if m.get('end_date') is not None:
            self.end_date = m.get('end_date')
        if m.get('issue') is not None:
            self.issue = m.get('issue')
        if m.get('bank_card_type') is not None:
            self.bank_card_type = m.get('bank_card_type')
        if m.get('bank_name') is not None:
            self.bank_name = m.get('bank_name')
        if m.get('card_number') is not None:
            self.card_number = m.get('card_number')
        if m.get('valid_to_date') is not None:
            self.valid_to_date = m.get('valid_to_date')
        if m.get('title') is not None:
            self.title = m.get('title')
        if m.get('date_of_expiry') is not None:
            self.date_of_expiry = m.get('date_of_expiry')
        if m.get('change_num') is not None:
            self.change_num = m.get('change_num')
        if m.get('first_issue') is not None:
            self.first_issue = m.get('first_issue')
        if m.get('driver_class') is not None:
            self.driver_class = m.get('driver_class')
        if m.get('doc_num') is not None:
            self.doc_num = m.get('doc_num')
        if m.get('issue_time') is not None:
            self.issue_time = m.get('issue_time')
        if m.get('current_time') is not None:
            self.current_time = m.get('current_time')
        if m.get('bar_code') is not None:
            self.bar_code = m.get('bar_code')
        if m.get('points') is not None:
            self.points = m.get('points')
        if m.get('remark') is not None:
            self.remark = m.get('remark')
        if m.get('status') is not None:
            self.status = m.get('status')
        if m.get('vehicle') is not None:
            self.vehicle = m.get('vehicle')
        if m.get('model') is not None:
            self.model = m.get('model')
        if m.get('type') is not None:
            self.type = m.get('type')
        if m.get('useage') is not None:
            self.useage = m.get('useage')
        if m.get('eng_num') is not None:
            self.eng_num = m.get('eng_num')
        if m.get('plate') is not None:
            self.plate = m.get('plate')
        if m.get('inspec_record') is not None:
            self.inspec_record = m.get('inspec_record')
        if m.get('load') is not None:
            self.load = m.get('load')
        if m.get('curb_mass') is not None:
            self.curb_mass = m.get('curb_mass')
        if m.get('overall_dimension') is not None:
            self.overall_dimension = m.get('overall_dimension')
        if m.get('seating') is not None:
            self.seating = m.get('seating')
        if m.get('gross_mass') is not None:
            self.gross_mass = m.get('gross_mass')
        if m.get('fuel') is not None:
            self.fuel = m.get('fuel')
        if m.get('traction_mass') is not None:
            self.traction_mass = m.get('traction_mass')
        if m.get('chip_num') is not None:
            self.chip_num = m.get('chip_num')
        if m.get('passport_type') is not None:
            self.passport_type = m.get('passport_type')
        if m.get('surname') is not None:
            self.surname = m.get('surname')
        if m.get('given_name') is not None:
            self.given_name = m.get('given_name')
        if m.get('passport_number') is not None:
            self.passport_number = m.get('passport_number')
        if m.get('name_en') is not None:
            self.name_en = m.get('name_en')
        if m.get('birth_place_en') is not None:
            self.birth_place_en = m.get('birth_place_en')
        if m.get('birth_place') is not None:
            self.birth_place = m.get('birth_place')
        if m.get('country') is not None:
            self.country = m.get('country')
        if m.get('birth_date') is not None:
            self.birth_date = m.get('birth_date')
        if m.get('birth_date_ymd') is not None:
            self.birth_date_ymd = m.get('birth_date_ymd')
        if m.get('issue_date_ymd') is not None:
            self.issue_date_ymd = m.get('issue_date_ymd')
        if m.get('issue_place_en') is not None:
            self.issue_place_en = m.get('issue_place_en')
        if m.get('issue_place') is not None:
            self.issue_place = m.get('issue_place')
        if m.get('issue_authority_en') is not None:
            self.issue_authority_en = m.get('issue_authority_en')
        if m.get('issue_authority') is not None:
            self.issue_authority = m.get('issue_authority')
        if m.get('id_number') is not None:
            self.id_number = m.get('id_number')
        if m.get('mrz_line1') is not None:
            self.mrz_line_1 = m.get('mrz_line1')
        if m.get('mrz_line2') is not None:
            self.mrz_line_2 = m.get('mrz_line2')
        if m.get('permit_type') is not None:
            self.permit_type = m.get('permit_type')
        if m.get('name_cn') is not None:
            self.name_cn = m.get('name_cn')
        if m.get('valid_period') is not None:
            self.valid_period = m.get('valid_period')
        if m.get('permit_number') is not None:
            self.permit_number = m.get('permit_number')
        if m.get('mrz_code') is not None:
            self.mrz_code = m.get('mrz_code')
        return self


class CarInfoPlus(TeaModel):
    def __init__(
        self,
        plate_no: str = None,
        model: str = None,
        color: str = None,
    ):
        # 车牌号
        self.plate_no = plate_no
        # 车辆型号，格式：1，2，3...
        self.model = model
        # 车辆颜色，格式：1，2，3
        self.color = color

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.plate_no is not None:
            result['plate_no'] = self.plate_no
        if self.model is not None:
            result['model'] = self.model
        if self.color is not None:
            result['color'] = self.color
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('plate_no') is not None:
            self.plate_no = m.get('plate_no')
        if m.get('model') is not None:
            self.model = m.get('model')
        if m.get('color') is not None:
            self.color = m.get('color')
        return self


class CarInfoBrief(TeaModel):
    def __init__(
        self,
        production_time: str = None,
        brand_name: str = None,
        series_name: str = None,
        fuel_type: str = None,
        axes_number: str = None,
        wheel_base: str = None,
        engine_describe: str = None,
        color: str = None,
        year_pattern: str = None,
        manufacturer_name: str = None,
        publish_date: str = None,
        sale_code: str = None,
        drive_form: str = None,
        import_flag: str = None,
        tire_distance_after: str = None,
        displacement: str = None,
        emission_standard: str = None,
        power: str = None,
        gearbox: str = None,
        vehicle_type: str = None,
        engine_model: str = None,
        tire_count: str = None,
        rated_passengers: str = None,
        guided_price: str = None,
        length: str = None,
        width: str = None,
        height: str = None,
        curb_weight: str = None,
        total_weight: str = None,
        tire_distance_before: str = None,
        rated_plyload: str = None,
        trailer_weight: str = None,
    ):
        # 生产时间
        self.production_time = production_time
        # 品牌名称
        self.brand_name = brand_name
        # 车系名称
        self.series_name = series_name
        # 燃料种类
        self.fuel_type = fuel_type
        # 轴数
        self.axes_number = axes_number
        # 轴距
        self.wheel_base = wheel_base
        # 排量描述
        self.engine_describe = engine_describe
        # 车身颜色
        self.color = color
        # 年款
        self.year_pattern = year_pattern
        # 生产厂商
        self.manufacturer_name = manufacturer_name
        # 发布年月
        self.publish_date = publish_date
        # 款型
        self.sale_code = sale_code
        # 驱动形式
        self.drive_form = drive_form
        # 国产/进口/合资
        self.import_flag = import_flag
        # 后轮距
        self.tire_distance_after = tire_distance_after
        # 排量
        self.displacement = displacement
        # 排放标准
        self.emission_standard = emission_standard
        # 功率
        self.power = power
        # 变速箱类型
        self.gearbox = gearbox
        # 车辆类型
        self.vehicle_type = vehicle_type
        # 发动机型号
        self.engine_model = engine_model
        # 轮胎数
        self.tire_count = tire_count
        # 座位数
        self.rated_passengers = rated_passengers
        # 指导价
        self.guided_price = guided_price
        # 车长
        self.length = length
        # 车宽
        self.width = width
        # 车高
        self.height = height
        # 整备质量
        self.curb_weight = curb_weight
        # 总质量
        self.total_weight = total_weight
        # 前轮距
        self.tire_distance_before = tire_distance_before
        # 额定载重量
        self.rated_plyload = rated_plyload
        # 牵引总质量
        self.trailer_weight = trailer_weight

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.production_time is not None:
            result['production_time'] = self.production_time
        if self.brand_name is not None:
            result['brand_name'] = self.brand_name
        if self.series_name is not None:
            result['series_name'] = self.series_name
        if self.fuel_type is not None:
            result['fuel_type'] = self.fuel_type
        if self.axes_number is not None:
            result['axes_number'] = self.axes_number
        if self.wheel_base is not None:
            result['wheel_base'] = self.wheel_base
        if self.engine_describe is not None:
            result['engine_describe'] = self.engine_describe
        if self.color is not None:
            result['color'] = self.color
        if self.year_pattern is not None:
            result['year_pattern'] = self.year_pattern
        if self.manufacturer_name is not None:
            result['manufacturer_name'] = self.manufacturer_name
        if self.publish_date is not None:
            result['publish_date'] = self.publish_date
        if self.sale_code is not None:
            result['sale_code'] = self.sale_code
        if self.drive_form is not None:
            result['drive_form'] = self.drive_form
        if self.import_flag is not None:
            result['import_flag'] = self.import_flag
        if self.tire_distance_after is not None:
            result['tire_distance_after'] = self.tire_distance_after
        if self.displacement is not None:
            result['displacement'] = self.displacement
        if self.emission_standard is not None:
            result['emission_standard'] = self.emission_standard
        if self.power is not None:
            result['power'] = self.power
        if self.gearbox is not None:
            result['gearbox'] = self.gearbox
        if self.vehicle_type is not None:
            result['vehicle_type'] = self.vehicle_type
        if self.engine_model is not None:
            result['engine_model'] = self.engine_model
        if self.tire_count is not None:
            result['tire_count'] = self.tire_count
        if self.rated_passengers is not None:
            result['rated_passengers'] = self.rated_passengers
        if self.guided_price is not None:
            result['guided_price'] = self.guided_price
        if self.length is not None:
            result['length'] = self.length
        if self.width is not None:
            result['width'] = self.width
        if self.height is not None:
            result['height'] = self.height
        if self.curb_weight is not None:
            result['curb_weight'] = self.curb_weight
        if self.total_weight is not None:
            result['total_weight'] = self.total_weight
        if self.tire_distance_before is not None:
            result['tire_distance_before'] = self.tire_distance_before
        if self.rated_plyload is not None:
            result['rated_plyload'] = self.rated_plyload
        if self.trailer_weight is not None:
            result['trailer_weight'] = self.trailer_weight
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('production_time') is not None:
            self.production_time = m.get('production_time')
        if m.get('brand_name') is not None:
            self.brand_name = m.get('brand_name')
        if m.get('series_name') is not None:
            self.series_name = m.get('series_name')
        if m.get('fuel_type') is not None:
            self.fuel_type = m.get('fuel_type')
        if m.get('axes_number') is not None:
            self.axes_number = m.get('axes_number')
        if m.get('wheel_base') is not None:
            self.wheel_base = m.get('wheel_base')
        if m.get('engine_describe') is not None:
            self.engine_describe = m.get('engine_describe')
        if m.get('color') is not None:
            self.color = m.get('color')
        if m.get('year_pattern') is not None:
            self.year_pattern = m.get('year_pattern')
        if m.get('manufacturer_name') is not None:
            self.manufacturer_name = m.get('manufacturer_name')
        if m.get('publish_date') is not None:
            self.publish_date = m.get('publish_date')
        if m.get('sale_code') is not None:
            self.sale_code = m.get('sale_code')
        if m.get('drive_form') is not None:
            self.drive_form = m.get('drive_form')
        if m.get('import_flag') is not None:
            self.import_flag = m.get('import_flag')
        if m.get('tire_distance_after') is not None:
            self.tire_distance_after = m.get('tire_distance_after')
        if m.get('displacement') is not None:
            self.displacement = m.get('displacement')
        if m.get('emission_standard') is not None:
            self.emission_standard = m.get('emission_standard')
        if m.get('power') is not None:
            self.power = m.get('power')
        if m.get('gearbox') is not None:
            self.gearbox = m.get('gearbox')
        if m.get('vehicle_type') is not None:
            self.vehicle_type = m.get('vehicle_type')
        if m.get('engine_model') is not None:
            self.engine_model = m.get('engine_model')
        if m.get('tire_count') is not None:
            self.tire_count = m.get('tire_count')
        if m.get('rated_passengers') is not None:
            self.rated_passengers = m.get('rated_passengers')
        if m.get('guided_price') is not None:
            self.guided_price = m.get('guided_price')
        if m.get('length') is not None:
            self.length = m.get('length')
        if m.get('width') is not None:
            self.width = m.get('width')
        if m.get('height') is not None:
            self.height = m.get('height')
        if m.get('curb_weight') is not None:
            self.curb_weight = m.get('curb_weight')
        if m.get('total_weight') is not None:
            self.total_weight = m.get('total_weight')
        if m.get('tire_distance_before') is not None:
            self.tire_distance_before = m.get('tire_distance_before')
        if m.get('rated_plyload') is not None:
            self.rated_plyload = m.get('rated_plyload')
        if m.get('trailer_weight') is not None:
            self.trailer_weight = m.get('trailer_weight')
        return self


class RiskResult(TeaModel):
    def __init__(
        self,
        image_labels: str = None,
        device_risk_level: str = None,
        device_risk_labels: str = None,
        behavior_risk_level: str = None,
        behavior_risk_labels: str = None,
        is_correlate: bool = None,
    ):
        # 活体检测标签
        self.image_labels = image_labels
        # 设备风险等级
        self.device_risk_level = device_risk_level
        # 设备风险标签
        self.device_risk_labels = device_risk_labels
        # 行为风险等级
        self.behavior_risk_level = behavior_risk_level
        # 行为风险标签
        self.behavior_risk_labels = behavior_risk_labels
        # 是否关联攻击
        self.is_correlate = is_correlate

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.image_labels is not None:
            result['image_labels'] = self.image_labels
        if self.device_risk_level is not None:
            result['device_risk_level'] = self.device_risk_level
        if self.device_risk_labels is not None:
            result['device_risk_labels'] = self.device_risk_labels
        if self.behavior_risk_level is not None:
            result['behavior_risk_level'] = self.behavior_risk_level
        if self.behavior_risk_labels is not None:
            result['behavior_risk_labels'] = self.behavior_risk_labels
        if self.is_correlate is not None:
            result['is_correlate'] = self.is_correlate
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('image_labels') is not None:
            self.image_labels = m.get('image_labels')
        if m.get('device_risk_level') is not None:
            self.device_risk_level = m.get('device_risk_level')
        if m.get('device_risk_labels') is not None:
            self.device_risk_labels = m.get('device_risk_labels')
        if m.get('behavior_risk_level') is not None:
            self.behavior_risk_level = m.get('behavior_risk_level')
        if m.get('behavior_risk_labels') is not None:
            self.behavior_risk_labels = m.get('behavior_risk_labels')
        if m.get('is_correlate') is not None:
            self.is_correlate = m.get('is_correlate')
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


class QueryFacevrfServerRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        certify_id: str = None,
        extern_param: str = None,
        material_hash: str = None,
        outer_order_no: str = None,
        scene_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 实人认证唯一标识
        self.certify_id = certify_id
        # 预留扩展业务参数
        self.extern_param = extern_param
        # 认证材料（如人脸图像）的哈希
        self.material_hash = material_hash
        # 外部唯一标识。用于定位。
        # 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 场景ID
        self.scene_id = scene_id

    def validate(self):
        self.validate_required(self.certify_id, 'certify_id')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.scene_id, 'scene_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.material_hash is not None:
            result['material_hash'] = self.material_hash
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('material_hash') is not None:
            self.material_hash = m.get('material_hash')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        return self


class QueryFacevrfServerResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        identity_info: str = None,
        material_info: str = None,
        material_matched: str = None,
        passed: str = None,
        reason: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 认证的主体信息，一般的认证场景返回为空
        self.identity_info = identity_info
        # 认证主体附件信息，一般的认证场景都是返回空
        self.material_info = material_info
        # 认证材料哈希是否匹配
        self.material_matched = material_matched
        # 是否通过，通过为T，不通过为F
        self.passed = passed
        # 业务失败原因
        self.reason = reason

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
        if self.identity_info is not None:
            result['identity_info'] = self.identity_info
        if self.material_info is not None:
            result['material_info'] = self.material_info
        if self.material_matched is not None:
            result['material_matched'] = self.material_matched
        if self.passed is not None:
            result['passed'] = self.passed
        if self.reason is not None:
            result['reason'] = self.reason
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('identity_info') is not None:
            self.identity_info = m.get('identity_info')
        if m.get('material_info') is not None:
            self.material_info = m.get('material_info')
        if m.get('material_matched') is not None:
            self.material_matched = m.get('material_matched')
        if m.get('passed') is not None:
            self.passed = m.get('passed')
        if m.get('reason') is not None:
            self.reason = m.get('reason')
        return self


class CreateFacevrfServerRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        biz_code: str = None,
        callback_url: str = None,
        cert_name: str = None,
        cert_no: str = None,
        enc_type: str = None,
        cert_type: str = None,
        extern_param: str = None,
        facial_picture_ref: str = None,
        identity_type: str = None,
        meta_info: str = None,
        outer_order_no: str = None,
        return_url: str = None,
        scene_id: str = None,
        user_id: str = None,
        user_ip: str = None,
        user_mobile: str = None,
        callback_need_retry: bool = None,
        model: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 认证模式码
        self.biz_code = biz_code
        # h5认证完成后，服务端回调此地址通知商户认证结果
        self.callback_url = callback_url
        # 真实姓名
        self.cert_name = cert_name
        # 证件号码
        self.cert_no = cert_no
        # cert_name、cert_no两个字段的传入模式。0：明文1：密文
        self.enc_type = enc_type
        # 证件类型，如身份证
        self.cert_type = cert_type
        # 预留扩展参数
        self.extern_param = extern_param
        # 自定义比对源人脸图像，base64编码格式
        self.facial_picture_ref = facial_picture_ref
        # 身份信息来源类型，如证件
        self.identity_type = identity_type
        # metainfo 环境参数，需要通过客户端 SDK 获取
        self.meta_info = meta_info
        # 外部唯一标识。用于定位。
        # 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 回跳地址
        self.return_url = return_url
        # 场景ID
        self.scene_id = scene_id
        # 商户自定义的用户ID
        self.user_id = user_id
        # 用户的IP
        self.user_ip = user_ip
        # 用户的手机号
        self.user_mobile = user_mobile
        # callbackUrl回调时是否需要重试，默认false(不需要重试)
        self.callback_need_retry = callback_need_retry
        # 活体检测的类型
        self.model = model

    def validate(self):
        self.validate_required(self.biz_code, 'biz_code')
        self.validate_required(self.identity_type, 'identity_type')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.scene_id, 'scene_id')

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
        if self.callback_url is not None:
            result['callback_url'] = self.callback_url
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.enc_type is not None:
            result['enc_type'] = self.enc_type
        if self.cert_type is not None:
            result['cert_type'] = self.cert_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.facial_picture_ref is not None:
            result['facial_picture_ref'] = self.facial_picture_ref
        if self.identity_type is not None:
            result['identity_type'] = self.identity_type
        if self.meta_info is not None:
            result['meta_info'] = self.meta_info
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.return_url is not None:
            result['return_url'] = self.return_url
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.user_ip is not None:
            result['user_ip'] = self.user_ip
        if self.user_mobile is not None:
            result['user_mobile'] = self.user_mobile
        if self.callback_need_retry is not None:
            result['callback_need_retry'] = self.callback_need_retry
        if self.model is not None:
            result['model'] = self.model
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('biz_code') is not None:
            self.biz_code = m.get('biz_code')
        if m.get('callback_url') is not None:
            self.callback_url = m.get('callback_url')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('enc_type') is not None:
            self.enc_type = m.get('enc_type')
        if m.get('cert_type') is not None:
            self.cert_type = m.get('cert_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('facial_picture_ref') is not None:
            self.facial_picture_ref = m.get('facial_picture_ref')
        if m.get('identity_type') is not None:
            self.identity_type = m.get('identity_type')
        if m.get('meta_info') is not None:
            self.meta_info = m.get('meta_info')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('return_url') is not None:
            self.return_url = m.get('return_url')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('user_ip') is not None:
            self.user_ip = m.get('user_ip')
        if m.get('user_mobile') is not None:
            self.user_mobile = m.get('user_mobile')
        if m.get('callback_need_retry') is not None:
            self.callback_need_retry = m.get('callback_need_retry')
        if m.get('model') is not None:
            self.model = m.get('model')
        return self


class CreateFacevrfServerResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        certify_id: str = None,
        certify_url: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 实人认证唯一标识
        self.certify_id = certify_id
        # 认证地址。只在特定场景返回。
        self.certify_url = certify_url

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
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.certify_url is not None:
            result['certify_url'] = self.certify_url
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('certify_url') is not None:
            self.certify_url = m.get('certify_url')
        return self


class ExecFacevrfServerRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        cert_name: str = None,
        cert_no: str = None,
        enc_type: str = None,
        cert_type: str = None,
        extern_param: str = None,
        facial_picture_ref: str = None,
        identity_type: str = None,
        outer_order_no: str = None,
        scene_id: str = None,
        user_id: str = None,
        user_ip: str = None,
        user_mobile: str = None,
        facial_picture_auth: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 真实姓名
        self.cert_name = cert_name
        # 证件号码
        self.cert_no = cert_no
        # cert_name、cert_no两个字段的传入模式0：明文1：密文
        self.enc_type = enc_type
        # 证件类型，如身份证
        self.cert_type = cert_type
        # 预留扩展参数
        self.extern_param = extern_param
        # 自定义比对源人脸图像，base64编码格式
        self.facial_picture_ref = facial_picture_ref
        # 身份信息来源类型，如证件
        self.identity_type = identity_type
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 场景ID
        self.scene_id = scene_id
        # 商户自定义的用户ID
        self.user_id = user_id
        # 用户的IP
        self.user_ip = user_ip
        # 用户的手机号（或其哈希值）
        self.user_mobile = user_mobile
        # 待认证的人脸图像，base64编码格式
        self.facial_picture_auth = facial_picture_auth

    def validate(self):
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.cert_type, 'cert_type')
        self.validate_required(self.identity_type, 'identity_type')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.scene_id, 'scene_id')
        self.validate_required(self.facial_picture_auth, 'facial_picture_auth')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.enc_type is not None:
            result['enc_type'] = self.enc_type
        if self.cert_type is not None:
            result['cert_type'] = self.cert_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.facial_picture_ref is not None:
            result['facial_picture_ref'] = self.facial_picture_ref
        if self.identity_type is not None:
            result['identity_type'] = self.identity_type
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.user_ip is not None:
            result['user_ip'] = self.user_ip
        if self.user_mobile is not None:
            result['user_mobile'] = self.user_mobile
        if self.facial_picture_auth is not None:
            result['facial_picture_auth'] = self.facial_picture_auth
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('enc_type') is not None:
            self.enc_type = m.get('enc_type')
        if m.get('cert_type') is not None:
            self.cert_type = m.get('cert_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('facial_picture_ref') is not None:
            self.facial_picture_ref = m.get('facial_picture_ref')
        if m.get('identity_type') is not None:
            self.identity_type = m.get('identity_type')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('user_ip') is not None:
            self.user_ip = m.get('user_ip')
        if m.get('user_mobile') is not None:
            self.user_mobile = m.get('user_mobile')
        if m.get('facial_picture_auth') is not None:
            self.facial_picture_auth = m.get('facial_picture_auth')
        return self


class ExecFacevrfServerResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        certify_id: str = None,
        passed: str = None,
        reason: str = None,
        material_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 认证ID
        self.certify_id = certify_id
        # 是否通过，通过为T，不通过为F
        self.passed = passed
        # 业务失败原因
        self.reason = reason
        # 认证主体附件信息，包含共计类型等
        self.material_info = material_info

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
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.passed is not None:
            result['passed'] = self.passed
        if self.reason is not None:
            result['reason'] = self.reason
        if self.material_info is not None:
            result['material_info'] = self.material_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('passed') is not None:
            self.passed = m.get('passed')
        if m.get('reason') is not None:
            self.reason = m.get('reason')
        if m.get('material_info') is not None:
            self.material_info = m.get('material_info')
        return self


class GetFacevrfEvidenceRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        certify_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 某次刷脸的certifyId
        self.certify_id = certify_id

    def validate(self):
        self.validate_required(self.certify_id, 'certify_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        return self


class GetFacevrfEvidenceResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        certify_id: str = None,
        onchain_id: str = None,
        onchain_status: str = None,
        pdf_expired: bool = None,
        pdf_content: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 刷脸的certifyId，原样返回
        self.certify_id = certify_id
        # 统一证据ID，非SUCCESS状态为null，可在控制台中持统一证据ID验证pdf文件的正确性，法院方也可用此统一证据ID在司法链控制台进行核验pdf文件的正确性。
        self.onchain_id = onchain_id
        # 上链状态，`SUCCESS`表示成功、`INIT`表示正在上链
        self.onchain_status = onchain_status
        # pdf存证是否已经过期，不支持超过6个月的存证获取
        self.pdf_expired = pdf_expired
        # 存证pdf文件内容的base64
        self.pdf_content = pdf_content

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
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.onchain_id is not None:
            result['onchain_id'] = self.onchain_id
        if self.onchain_status is not None:
            result['onchain_status'] = self.onchain_status
        if self.pdf_expired is not None:
            result['pdf_expired'] = self.pdf_expired
        if self.pdf_content is not None:
            result['pdf_content'] = self.pdf_content
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('onchain_id') is not None:
            self.onchain_id = m.get('onchain_id')
        if m.get('onchain_status') is not None:
            self.onchain_status = m.get('onchain_status')
        if m.get('pdf_expired') is not None:
            self.pdf_expired = m.get('pdf_expired')
        if m.get('pdf_content') is not None:
            self.pdf_content = m.get('pdf_content')
        return self


class CheckIndividualidTwometaRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        cert_name: str = None,
        cert_no: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 姓名
        self.cert_name = cert_name
        # 身份证号码
        self.cert_no = cert_no
        # map结果的json数据格式，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class CheckIndividualidTwometaResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        match: str = None,
        residency: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # true:匹配成功  false：匹配失败
        self.match = match
        # 户籍状态
        self.residency = residency
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.match is not None:
            result['match'] = self.match
        if self.residency is not None:
            result['residency'] = self.residency
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('match') is not None:
            self.match = m.get('match')
        if m.get('residency') is not None:
            self.residency = m.get('residency')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class CheckIndividualidThreemetaRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        cert_name: str = None,
        cert_no: str = None,
        mobile: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 姓名
        self.cert_name = cert_name
        # 身份证号码
        self.cert_no = cert_no
        # 手机号码
        self.mobile = mobile
        # map结果的json数据格式，预留字段
        # 
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.mobile, 'mobile')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class CheckIndividualidThreemetaResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        match: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # true:匹配成功 false：匹配失败
        self.match = match
        # 扩展信息，预留字段
        # 
        self.extern_info = extern_info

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
        if self.match is not None:
            result['match'] = self.match
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('match') is not None:
            self.match = m.get('match')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class CheckIndividualidFourmetaRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        cert_name: str = None,
        cert_no: str = None,
        mobile: str = None,
        bank_card: str = None,
        extern_param: str = None,
        cert_type: str = None,
        req_enc_type: str = None,
        enc_token: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 姓名
        # 
        self.cert_name = cert_name
        # 身份证号码
        self.cert_no = cert_no
        # 手机号码
        self.mobile = mobile
        # 银行卡号
        self.bank_card = bank_card
        # map结果的json数据格式，预留字段
        # 
        self.extern_param = extern_param
        # 证件类型： 1：居民身份证（默认值） 2：军官证 3：护照 4：回乡证 5：台胞证 6：警官证 7：士兵证 99：其他
        self.cert_type = cert_type
        # 入参加密模式：NONE：不加密；AES：姓名、身份证号、手机号码字段都是AES加密后的字符串。非必填，不填时默认明文
        self.req_enc_type = req_enc_type
        # 用于入参加密的AES密钥
        self.enc_token = enc_token

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.mobile, 'mobile')
        self.validate_required(self.bank_card, 'bank_card')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.bank_card is not None:
            result['bank_card'] = self.bank_card
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.cert_type is not None:
            result['cert_type'] = self.cert_type
        if self.req_enc_type is not None:
            result['req_enc_type'] = self.req_enc_type
        if self.enc_token is not None:
            result['enc_token'] = self.enc_token
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('bank_card') is not None:
            self.bank_card = m.get('bank_card')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('cert_type') is not None:
            self.cert_type = m.get('cert_type')
        if m.get('req_enc_type') is not None:
            self.req_enc_type = m.get('req_enc_type')
        if m.get('enc_token') is not None:
            self.enc_token = m.get('enc_token')
        return self


class CheckIndividualidFourmetaResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        match: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # true:匹配成功 false：匹配失败
        # 
        self.match = match
        # 扩展信息，预留字段
        # 
        self.extern_info = extern_info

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
        if self.match is not None:
            result['match'] = self.match
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('match') is not None:
            self.match = m.get('match')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class CheckRouteThreemetaRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        cert_name: str = None,
        cert_no: str = None,
        mobile: str = None,
        scene: str = None,
        req_enc_type: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 姓名
        self.cert_name = cert_name
        # 身份证号
        self.cert_no = cert_no
        # 手机号
        self.mobile = mobile
        # 使用场景
        self.scene = scene
        # 三要素的加密方式，NONE/MD5/SHA256
        self.req_enc_type = req_enc_type
        # map结果的json数据格式，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.mobile, 'mobile')
        self.validate_required(self.scene, 'scene')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.scene is not None:
            result['scene'] = self.scene
        if self.req_enc_type is not None:
            result['req_enc_type'] = self.req_enc_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        if m.get('req_enc_type') is not None:
            self.req_enc_type = m.get('req_enc_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class CheckRouteThreemetaResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        match: str = None,
        carrier: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # true:匹配成功 false：匹配失败
        self.match = match
        # CHINA_TELECOM：中国电信
        # CHINA_MOBILE：中国移动
        # CHINA_UNICOM：中国联通
        self.carrier = carrier
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.match is not None:
            result['match'] = self.match
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('match') is not None:
            self.match = m.get('match')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class CreateVoiceprintServermodeRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        user_id: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        audio_meta: AudioMeta = None,
        audios: List[Audio] = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 商户自定义的用户ID
        self.user_id = user_id
        # 音频文件流
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 音频元数据
        self.audio_meta = audio_meta
        # 音频文件集合
        self.audios = audios
        # 预留扩展参数
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.user_id, 'user_id')
        self.validate_required(self.audio_meta, 'audio_meta')
        if self.audio_meta:
            self.audio_meta.validate()
        self.validate_required(self.audios, 'audios')
        if self.audios:
            for k in self.audios:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.audio_meta is not None:
            result['audio_meta'] = self.audio_meta.to_map()
        result['audios'] = []
        if self.audios is not None:
            for k in self.audios:
                result['audios'].append(k.to_map() if k else None)
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('audio_meta') is not None:
            temp_model = AudioMeta()
            self.audio_meta = temp_model.from_map(m['audio_meta'])
        self.audios = []
        if m.get('audios') is not None:
            for k in m.get('audios'):
                temp_model = Audio()
                self.audios.append(temp_model.from_map(k))
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class CreateVoiceprintServermodeResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
        result_code_sub: str = None,
        result_msg_sub: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，预留字段
        self.extern_info = extern_info
        # 产品结果明细，不影响决策
        self.result_code_sub = result_code_sub
        # result_code_sub对应的文案
        self.result_msg_sub = result_msg_sub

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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        if self.result_code_sub is not None:
            result['result_code_sub'] = self.result_code_sub
        if self.result_msg_sub is not None:
            result['result_msg_sub'] = self.result_msg_sub
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        if m.get('result_code_sub') is not None:
            self.result_code_sub = m.get('result_code_sub')
        if m.get('result_msg_sub') is not None:
            self.result_msg_sub = m.get('result_msg_sub')
        return self


class VerifyVoiceprintServermodeRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        user_id: str = None,
        audio_auth: str = None,
        audio_url: str = None,
        audio_meta: AudioMeta = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 商户自定义的用户ID
        self.user_id = user_id
        # 音频文件，base64编码格式
        # 
        self.audio_auth = audio_auth
        # 音频文件OSS地址
        self.audio_url = audio_url
        # 音频元数据
        self.audio_meta = audio_meta
        # 预留扩展参数
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.user_id, 'user_id')
        self.validate_required(self.audio_meta, 'audio_meta')
        if self.audio_meta:
            self.audio_meta.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.audio_auth is not None:
            result['audio_auth'] = self.audio_auth
        if self.audio_url is not None:
            result['audio_url'] = self.audio_url
        if self.audio_meta is not None:
            result['audio_meta'] = self.audio_meta.to_map()
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('audio_auth') is not None:
            self.audio_auth = m.get('audio_auth')
        if m.get('audio_url') is not None:
            self.audio_url = m.get('audio_url')
        if m.get('audio_meta') is not None:
            temp_model = AudioMeta()
            self.audio_meta = temp_model.from_map(m['audio_meta'])
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class VerifyVoiceprintServermodeResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        certify_id: str = None,
        extern_info: str = None,
        result_code_sub: str = None,
        result_msg_sub: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 声纹认证唯一ID
        self.certify_id = certify_id
        # 扩展信息，预留字段
        self.extern_info = extern_info
        # 产品结果明细，不影响决策
        self.result_code_sub = result_code_sub
        # result_code_sub对应的文案
        self.result_msg_sub = result_msg_sub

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
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        if self.result_code_sub is not None:
            result['result_code_sub'] = self.result_code_sub
        if self.result_msg_sub is not None:
            result['result_msg_sub'] = self.result_msg_sub
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        if m.get('result_code_sub') is not None:
            self.result_code_sub = m.get('result_code_sub')
        if m.get('result_msg_sub') is not None:
            self.result_msg_sub = m.get('result_msg_sub')
        return self


class CheckRouteTwometaRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        cert_name: str = None,
        cert_no: str = None,
        scene: str = None,
        extern_param: str = None,
        req_enc_type: str = None,
        enc_token: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 姓名
        self.cert_name = cert_name
        # 身份证号
        self.cert_no = cert_no
        # 使用场景（不再使用）
        self.scene = scene
        # map结果的json数据格式，预留字段
        # 
        self.extern_param = extern_param
        # 入参加密模式：NONE：不加密；AES：姓名、身份证号、手机号码字段都是AES加密后的字符串。非必填，不填时默认明文
        self.req_enc_type = req_enc_type
        # 用于入参加密的AES密钥
        self.enc_token = enc_token

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.scene is not None:
            result['scene'] = self.scene
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.req_enc_type is not None:
            result['req_enc_type'] = self.req_enc_type
        if self.enc_token is not None:
            result['enc_token'] = self.enc_token
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('req_enc_type') is not None:
            self.req_enc_type = m.get('req_enc_type')
        if m.get('enc_token') is not None:
            self.enc_token = m.get('enc_token')
        return self


class CheckRouteTwometaResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        match: str = None,
        residency: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # true:匹配成功 false：匹配失败
        # 
        self.match = match
        # 户籍状态
        self.residency = residency
        # 扩展信息，预留字段
        # 
        self.extern_info = extern_info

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
        if self.match is not None:
            result['match'] = self.match
        if self.residency is not None:
            result['residency'] = self.residency
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('match') is not None:
            self.match = m.get('match')
        if m.get('residency') is not None:
            self.residency = m.get('residency')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryMobileRiskRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        apdid_token: str = None,
        scene: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 设备身份临时标识
        self.apdid_token = apdid_token
        # 接口使用场景，不同场景下接口返回字段集合会有差异，可缺省
        self.scene = scene

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.apdid_token, 'apdid_token')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.apdid_token is not None:
            result['apdid_token'] = self.apdid_token
        if self.scene is not None:
            result['scene'] = self.scene
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('apdid_token') is not None:
            self.apdid_token = m.get('apdid_token')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        return self


class QueryMobileRiskResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        device_info: str = None,
        risk_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 设备相关数据，默认只返回apdid，由Map<String,String>序列化
        self.device_info = device_info
        # 设备风险标签，由Map<String,String>序列化
        self.risk_info = risk_info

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
        if self.device_info is not None:
            result['device_info'] = self.device_info
        if self.risk_info is not None:
            result['risk_info'] = self.risk_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('device_info') is not None:
            self.device_info = m.get('device_info')
        if m.get('risk_info') is not None:
            self.risk_info = m.get('risk_info')
        return self


class DetailFacevrfServerRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        certify_id: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 实人认证唯一标识
        self.certify_id = certify_id
        # 预留扩展业务参数
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.certify_id, 'certify_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class DetailFacevrfServerResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        state: str = None,
        identity_info: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # PASS：认证通过
        # FAIL：认证不通过
        # NO_RECODE：无认证记录
        # PROCESSING：认证中
        self.state = state
        # 认证人信息，包括姓名和身份证号，不加密
        # state为PASS/FAIL/PROCESSING时为JSON字符串，为NO_RECORD时为空
        self.identity_info = identity_info
        # 预留扩展结果
        self.extern_info = extern_info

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
        if self.state is not None:
            result['state'] = self.state
        if self.identity_info is not None:
            result['identity_info'] = self.identity_info
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('state') is not None:
            self.state = m.get('state')
        if m.get('identity_info') is not None:
            self.identity_info = m.get('identity_info')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class CheckAnticheatPersonalRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        cert_name: str = None,
        cert_no: str = None,
        company_name: str = None,
        company_no: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部请求id
        self.outer_order_no = outer_order_no
        # 主体姓名
        self.cert_name = cert_name
        # 主体身份证号
        self.cert_no = cert_no
        # 受雇企业
        self.company_name = company_name
        # 组织机构代码
        self.company_no = company_no
        # 扩展字段，json格式
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.company_name, 'company_name')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.company_name is not None:
            result['company_name'] = self.company_name
        if self.company_no is not None:
            result['company_no'] = self.company_no
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('company_name') is not None:
            self.company_name = m.get('company_name')
        if m.get('company_no') is not None:
            self.company_no = m.get('company_no')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class CheckAnticheatPersonalResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        risk_level: str = None,
        risk_level_desc: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 风险等级
        self.risk_level = risk_level
        # 风险等级文字描述
        self.risk_level_desc = risk_level_desc
        # 扩展信息
        self.extern_info = extern_info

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
        if self.risk_level is not None:
            result['risk_level'] = self.risk_level
        if self.risk_level_desc is not None:
            result['risk_level_desc'] = self.risk_level_desc
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('risk_level') is not None:
            self.risk_level = m.get('risk_level')
        if m.get('risk_level_desc') is not None:
            self.risk_level_desc = m.get('risk_level_desc')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class CheckTwometaHashRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        cert_no_hash: str = None,
        cert_name_hash: str = None,
        outer_order_id: str = None,
        hash_type: str = None,
        extern_info: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # hash后的身份证号，不区分大小写，使用的hash算法参考hash_type字段
        self.cert_no_hash = cert_no_hash
        # hash后的姓名，不区分大小写，使用的hash类型参考hash_type
        self.cert_name_hash = cert_name_hash
        # 本次核验id
        self.outer_order_id = outer_order_id
        # 支持的hash类型
        self.hash_type = hash_type
        # json格式的扩展字段
        self.extern_info = extern_info

    def validate(self):
        self.validate_required(self.cert_no_hash, 'cert_no_hash')
        self.validate_required(self.cert_name_hash, 'cert_name_hash')
        self.validate_required(self.outer_order_id, 'outer_order_id')
        self.validate_required(self.hash_type, 'hash_type')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.cert_no_hash is not None:
            result['cert_no_hash'] = self.cert_no_hash
        if self.cert_name_hash is not None:
            result['cert_name_hash'] = self.cert_name_hash
        if self.outer_order_id is not None:
            result['outer_order_id'] = self.outer_order_id
        if self.hash_type is not None:
            result['hash_type'] = self.hash_type
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('cert_no_hash') is not None:
            self.cert_no_hash = m.get('cert_no_hash')
        if m.get('cert_name_hash') is not None:
            self.cert_name_hash = m.get('cert_name_hash')
        if m.get('outer_order_id') is not None:
            self.outer_order_id = m.get('outer_order_id')
        if m.get('hash_type') is not None:
            self.hash_type = m.get('hash_type')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class CheckTwometaHashResponse(TeaModel):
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


class QueryThreemetaOnlinetimeRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        cert_name: str = None,
        cert_no: str = None,
        phone_no: str = None,
        div_carrier: bool = None,
        carrier: str = None,
        encrypt_type: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部请求id
        self.outer_order_no = outer_order_no
        # 姓名
        self.cert_name = cert_name
        # 身份证号
        self.cert_no = cert_no
        # 手机号码
        self.phone_no = phone_no
        # 是否区分运营商
        self.div_carrier = div_carrier
        # 运营商类型
        self.carrier = carrier
        # 加密类型，填写时「支持加密」字段需要对应加密后赋值。默认使用明文模式
        # 0：明文
        # 1：MD5
        self.encrypt_type = encrypt_type
        # 扩展参数
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.phone_no, 'phone_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.phone_no is not None:
            result['phone_no'] = self.phone_no
        if self.div_carrier is not None:
            result['div_carrier'] = self.div_carrier
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('phone_no') is not None:
            self.phone_no = m.get('phone_no')
        if m.get('div_carrier') is not None:
            self.div_carrier = m.get('div_carrier')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryThreemetaOnlinetimeResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        length_code: str = None,
        carrier: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 在网时长标准码，规则：
        # 1: [0,3)表示在⽹时⻓是 0~3 个⽉
        # 2: [3,6)表示在⽹时⻓是 3~6 个⽉
        # 3: [6,12)表示在⽹时⻓是 6~12 个⽉
        # 4: [12,24)表示在⽹时⻓是 12~24 ⽉
        # 5: [24,+)表示在⽹时⻓是 24个⽉及以上
        self.length_code = length_code
        # CHINA_TELECOM：中国电信
        # CHINA_MOBILE：中国移动
        # CHINA_UNICOM：中国联通
        self.carrier = carrier
        # 扩展信息，json格式
        self.extern_info = extern_info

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
        if self.length_code is not None:
            result['length_code'] = self.length_code
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('length_code') is not None:
            self.length_code = m.get('length_code')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class InitFacevrfZimRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        biz_data: str = None,
        channel: str = None,
        merchant: str = None,
        meta_info: str = None,
        produce_node: str = None,
        product_name: str = None,
        zim_id: str = None,
        zim_principal: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 业务参数
        self.biz_data = biz_data
        # 渠道
        self.channel = channel
        # 商户
        self.merchant = merchant
        # 环境参数
        self.meta_info = meta_info
        # 产品节点
        self.produce_node = produce_node
        # 产品名称
        self.product_name = product_name
        # 实人认证id
        # 
        self.zim_id = zim_id
        # 身份信息参数
        # 
        self.zim_principal = zim_principal

    def validate(self):
        self.validate_required(self.meta_info, 'meta_info')
        self.validate_required(self.zim_id, 'zim_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.biz_data is not None:
            result['biz_data'] = self.biz_data
        if self.channel is not None:
            result['channel'] = self.channel
        if self.merchant is not None:
            result['merchant'] = self.merchant
        if self.meta_info is not None:
            result['meta_info'] = self.meta_info
        if self.produce_node is not None:
            result['produce_node'] = self.produce_node
        if self.product_name is not None:
            result['product_name'] = self.product_name
        if self.zim_id is not None:
            result['zim_id'] = self.zim_id
        if self.zim_principal is not None:
            result['zim_principal'] = self.zim_principal
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('biz_data') is not None:
            self.biz_data = m.get('biz_data')
        if m.get('channel') is not None:
            self.channel = m.get('channel')
        if m.get('merchant') is not None:
            self.merchant = m.get('merchant')
        if m.get('meta_info') is not None:
            self.meta_info = m.get('meta_info')
        if m.get('produce_node') is not None:
            self.produce_node = m.get('produce_node')
        if m.get('product_name') is not None:
            self.product_name = m.get('product_name')
        if m.get('zim_id') is not None:
            self.zim_id = m.get('zim_id')
        if m.get('zim_principal') is not None:
            self.zim_principal = m.get('zim_principal')
        return self


class InitFacevrfZimResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        ext_params: str = None,
        message: str = None,
        protocol: str = None,
        ret_code: str = None,
        ret_code_sub: str = None,
        ret_message_sub: str = None,
        zim_id: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 预留扩展结果
        # 
        self.ext_params = ext_params
        # 描述
        self.message = message
        # 协议
        self.protocol = protocol
        # 返回码
        self.ret_code = ret_code
        # 明细返回码
        self.ret_code_sub = ret_code_sub
        # 明细返回码对应的文案
        self.ret_message_sub = ret_message_sub
        # 实人认证id
        self.zim_id = zim_id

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
        if self.ext_params is not None:
            result['ext_params'] = self.ext_params
        if self.message is not None:
            result['message'] = self.message
        if self.protocol is not None:
            result['protocol'] = self.protocol
        if self.ret_code is not None:
            result['ret_code'] = self.ret_code
        if self.ret_code_sub is not None:
            result['ret_code_sub'] = self.ret_code_sub
        if self.ret_message_sub is not None:
            result['ret_message_sub'] = self.ret_message_sub
        if self.zim_id is not None:
            result['zim_id'] = self.zim_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('ext_params') is not None:
            self.ext_params = m.get('ext_params')
        if m.get('message') is not None:
            self.message = m.get('message')
        if m.get('protocol') is not None:
            self.protocol = m.get('protocol')
        if m.get('ret_code') is not None:
            self.ret_code = m.get('ret_code')
        if m.get('ret_code_sub') is not None:
            self.ret_code_sub = m.get('ret_code_sub')
        if m.get('ret_message_sub') is not None:
            self.ret_message_sub = m.get('ret_message_sub')
        if m.get('zim_id') is not None:
            self.zim_id = m.get('zim_id')
        return self


class VerifyFacevrfZimRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        extern_param: str = None,
        zim_data: str = None,
        zim_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 扩展信息,Map的json格式
        self.extern_param = extern_param
        # 人脸业务参数
        self.zim_data = zim_data
        # 7501f6c2dd57e06fe0d4202d3aaab58e
        self.zim_id = zim_id

    def validate(self):
        self.validate_required(self.zim_data, 'zim_data')
        self.validate_required(self.zim_id, 'zim_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.zim_data is not None:
            result['zim_data'] = self.zim_data
        if self.zim_id is not None:
            result['zim_id'] = self.zim_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('zim_data') is not None:
            self.zim_data = m.get('zim_data')
        if m.get('zim_id') is not None:
            self.zim_id = m.get('zim_id')
        return self


class VerifyFacevrfZimResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        ext_params: str = None,
        has_next: str = None,
        next_protocol: str = None,
        product_ret_code: str = None,
        ret_code_sub: str = None,
        ret_message_sub: str = None,
        validation_ret_code: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 预留扩展结果
        self.ext_params = ext_params
        # ""
        self.has_next = has_next
        # ""
        self.next_protocol = next_protocol
        # 产品返回明细码
        self.product_ret_code = product_ret_code
        # 明细返回码
        self.ret_code_sub = ret_code_sub
        # 明细返回码对应的文案
        self.ret_message_sub = ret_message_sub
        # 验证返回明细码
        self.validation_ret_code = validation_ret_code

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
        if self.ext_params is not None:
            result['ext_params'] = self.ext_params
        if self.has_next is not None:
            result['has_next'] = self.has_next
        if self.next_protocol is not None:
            result['next_protocol'] = self.next_protocol
        if self.product_ret_code is not None:
            result['product_ret_code'] = self.product_ret_code
        if self.ret_code_sub is not None:
            result['ret_code_sub'] = self.ret_code_sub
        if self.ret_message_sub is not None:
            result['ret_message_sub'] = self.ret_message_sub
        if self.validation_ret_code is not None:
            result['validation_ret_code'] = self.validation_ret_code
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('ext_params') is not None:
            self.ext_params = m.get('ext_params')
        if m.get('has_next') is not None:
            self.has_next = m.get('has_next')
        if m.get('next_protocol') is not None:
            self.next_protocol = m.get('next_protocol')
        if m.get('product_ret_code') is not None:
            self.product_ret_code = m.get('product_ret_code')
        if m.get('ret_code_sub') is not None:
            self.ret_code_sub = m.get('ret_code_sub')
        if m.get('ret_message_sub') is not None:
            self.ret_message_sub = m.get('ret_message_sub')
        if m.get('validation_ret_code') is not None:
            self.validation_ret_code = m.get('validation_ret_code')
        return self


class RecognizeDocIndividualcardRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        out_order_no: str = None,
        ocr_type: str = None,
        data_type: str = None,
        data_content: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        req_enc_type: str = None,
        resp_enc_type: str = None,
        enc_token: str = None,
        risk_info_type: str = None,
        return_photo: str = None,
        return_image: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 长度不超过32位的0-9A-Za-z字符串。
        # 外部请求ID，由调用方自行生成并自行保证唯一，以便问题定位。
        self.out_order_no = out_order_no
        # 待识别的卡类型。取值约束：ID_CARD（身份证）;EEP_TO_ML_CARD（港澳来往大陆通行证）;BANK_CARD（银行卡）
        self.ocr_type = ocr_type
        # 传入的图片是base64编码的图片还是图片的URL。取值约束：BASE64（类型为base64）；FILE(文件)、URL（暂不支持）
        self.data_type = data_type
        # 传入的图片的具体内容，需要与data_type的选择保持一致。
        self.data_content = data_content
        # 证件图片
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 入参data_content是否经AES加密。不填默认不加密。取值约束：0（不加密）；1（加密）
        self.req_enc_type = req_enc_type
        # 出参ocr_info是否经AES加密。不填默认不加密。取值约束：0（不加密）；1（加密）
        self.resp_enc_type = resp_enc_type
        # 经过公钥RSA加密的AES密钥，用于对出参ocr_info加密。当req_enc_type = 1或resp_enc_type = 1时必填。
        self.enc_token = enc_token
        # 是否启用防伪检测，如果启用，出参会输出riskInfo字段。不填默认不启用防伪。取值约束：0（不启用）；1（启用）
        self.risk_info_type = risk_info_type
        # 是否返回身份证头像照片
        # 0：否
        # 1：是
        # 不填默认不返回。
        self.return_photo = return_photo
        # 是否返回身份证图片
        # 0：否
        # 1：是
        # 不填默认不返回。
        self.return_image = return_image
        # 扩展信息JSON串。
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.out_order_no, 'out_order_no')
        self.validate_required(self.ocr_type, 'ocr_type')
        self.validate_required(self.data_type, 'data_type')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.out_order_no is not None:
            result['out_order_no'] = self.out_order_no
        if self.ocr_type is not None:
            result['ocr_type'] = self.ocr_type
        if self.data_type is not None:
            result['data_type'] = self.data_type
        if self.data_content is not None:
            result['data_content'] = self.data_content
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.req_enc_type is not None:
            result['req_enc_type'] = self.req_enc_type
        if self.resp_enc_type is not None:
            result['resp_enc_type'] = self.resp_enc_type
        if self.enc_token is not None:
            result['enc_token'] = self.enc_token
        if self.risk_info_type is not None:
            result['risk_info_type'] = self.risk_info_type
        if self.return_photo is not None:
            result['return_photo'] = self.return_photo
        if self.return_image is not None:
            result['return_image'] = self.return_image
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('out_order_no') is not None:
            self.out_order_no = m.get('out_order_no')
        if m.get('ocr_type') is not None:
            self.ocr_type = m.get('ocr_type')
        if m.get('data_type') is not None:
            self.data_type = m.get('data_type')
        if m.get('data_content') is not None:
            self.data_content = m.get('data_content')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('req_enc_type') is not None:
            self.req_enc_type = m.get('req_enc_type')
        if m.get('resp_enc_type') is not None:
            self.resp_enc_type = m.get('resp_enc_type')
        if m.get('enc_token') is not None:
            self.enc_token = m.get('enc_token')
        if m.get('risk_info_type') is not None:
            self.risk_info_type = m.get('risk_info_type')
        if m.get('return_photo') is not None:
            self.return_photo = m.get('return_photo')
        if m.get('return_image') is not None:
            self.return_image = m.get('return_image')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class RecognizeDocIndividualcardResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        ret_code: str = None,
        ret_code_sub: str = None,
        ret_message_sub: str = None,
        ocr_info: str = None,
        risk_info: str = None,
        ext_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 返回结果码
        self.ret_code = ret_code
        # 错误码
        self.ret_code_sub = ret_code_sub
        # 错误信息
        self.ret_message_sub = ret_message_sub
        # 识别结果，为JSON串。如果入参resp_enc_type=1则是经过AES加密后的JSON串。
        self.ocr_info = ocr_info
        # 防伪结果，为JSON串。如果入参resp_enc_type=1则是经过AES加密后的JSON串。
        # 如果不启用防伪，则不返回该字段。
        self.risk_info = risk_info
        # 扩展信息JSON串。
        self.ext_info = ext_info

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
        if self.ret_code is not None:
            result['ret_code'] = self.ret_code
        if self.ret_code_sub is not None:
            result['ret_code_sub'] = self.ret_code_sub
        if self.ret_message_sub is not None:
            result['ret_message_sub'] = self.ret_message_sub
        if self.ocr_info is not None:
            result['ocr_info'] = self.ocr_info
        if self.risk_info is not None:
            result['risk_info'] = self.risk_info
        if self.ext_info is not None:
            result['ext_info'] = self.ext_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('ret_code') is not None:
            self.ret_code = m.get('ret_code')
        if m.get('ret_code_sub') is not None:
            self.ret_code_sub = m.get('ret_code_sub')
        if m.get('ret_message_sub') is not None:
            self.ret_message_sub = m.get('ret_message_sub')
        if m.get('ocr_info') is not None:
            self.ocr_info = m.get('ocr_info')
        if m.get('risk_info') is not None:
            self.risk_info = m.get('risk_info')
        if m.get('ext_info') is not None:
            self.ext_info = m.get('ext_info')
        return self


class CheckThreemetaBankcardRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        meta_mode: str = None,
        bank_card: str = None,
        cert_name: str = None,
        cert_no: str = None,
        cert_type: str = None,
        mobile: str = None,
        extern_param: str = None,
        req_enc_type: str = None,
        enc_token: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部请求ID，由调用方自行生成并自行保证唯一，以便问题定位。
        self.outer_order_no = outer_order_no
        # 要素入参模式： 1：银行卡号+姓名+证件号 2：银行卡号+姓名+手机号 3：银行卡号+证件号+手机号，默认为1
        self.meta_mode = meta_mode
        # 银行卡号
        self.bank_card = bank_card
        # 姓名
        self.cert_name = cert_name
        # 身份证号
        self.cert_no = cert_no
        # 证件类型： 1：居民身份证（默认值） 2：军官证 3：护照 4：回乡证 5：台胞证 6：警官证 7：士兵证 99：其他
        self.cert_type = cert_type
        # 手机号码
        self.mobile = mobile
        # 扩展信息，Map的json格式
        self.extern_param = extern_param
        # 入参加密模式：NONE：不加密；AES：姓名、身份证号、手机号码字段都是AES加密后的字符串。非必填，不填时默认明文
        self.req_enc_type = req_enc_type
        # 用于入参加密的AES密钥
        self.enc_token = enc_token

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.bank_card, 'bank_card')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.meta_mode is not None:
            result['meta_mode'] = self.meta_mode
        if self.bank_card is not None:
            result['bank_card'] = self.bank_card
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.cert_type is not None:
            result['cert_type'] = self.cert_type
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.req_enc_type is not None:
            result['req_enc_type'] = self.req_enc_type
        if self.enc_token is not None:
            result['enc_token'] = self.enc_token
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('meta_mode') is not None:
            self.meta_mode = m.get('meta_mode')
        if m.get('bank_card') is not None:
            self.bank_card = m.get('bank_card')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('cert_type') is not None:
            self.cert_type = m.get('cert_type')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('req_enc_type') is not None:
            self.req_enc_type = m.get('req_enc_type')
        if m.get('enc_token') is not None:
            self.enc_token = m.get('enc_token')
        return self


class CheckThreemetaBankcardResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        match: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # true:匹配成功 false：匹配失败
        self.match = match
        # 扩展信息，Map的json格式。
        self.extern_info = extern_info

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
        if self.match is not None:
            result['match'] = self.match
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('match') is not None:
            self.match = m.get('match')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryDeepsecRiskRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        app_name: str = None,
        app_key: str = None,
        biz_data: str = None,
        risk_data: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 区分不同应用
        self.app_name = app_name
        # app_key
        self.app_key = app_key
        # 业务数据集合，包括业务数据如zimId，Map<String,String>
        self.biz_data = biz_data
        # 风险数据集合，包括加密的R风险数据、设备染色数据，Map<String, String>
        self.risk_data = risk_data

    def validate(self):
        self.validate_required(self.app_name, 'app_name')
        self.validate_required(self.biz_data, 'biz_data')
        self.validate_required(self.risk_data, 'risk_data')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.app_name is not None:
            result['app_name'] = self.app_name
        if self.app_key is not None:
            result['app_key'] = self.app_key
        if self.biz_data is not None:
            result['biz_data'] = self.biz_data
        if self.risk_data is not None:
            result['risk_data'] = self.risk_data
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('app_name') is not None:
            self.app_name = m.get('app_name')
        if m.get('app_key') is not None:
            self.app_key = m.get('app_key')
        if m.get('biz_data') is not None:
            self.biz_data = m.get('biz_data')
        if m.get('risk_data') is not None:
            self.risk_data = m.get('risk_data')
        return self


class QueryDeepsecRiskResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        success: bool = None,
        code: str = None,
        message: str = None,
        risk_info: str = None,
        dc_risk: str = None,
        biz_risk: str = None,
        device_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 是否调用成功
        self.success = success
        # 业务返回码
        self.code = code
        # message	返回信息
        self.message = message
        # 设备风险标签
        self.risk_info = risk_info
        # 设备染色风险标签
        self.dc_risk = dc_risk
        # 业务风险标签
        self.biz_risk = biz_risk
        # 设备元数据
        self.device_info = device_info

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
        if self.code is not None:
            result['code'] = self.code
        if self.message is not None:
            result['message'] = self.message
        if self.risk_info is not None:
            result['risk_info'] = self.risk_info
        if self.dc_risk is not None:
            result['dc_risk'] = self.dc_risk
        if self.biz_risk is not None:
            result['biz_risk'] = self.biz_risk
        if self.device_info is not None:
            result['device_info'] = self.device_info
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
        if m.get('code') is not None:
            self.code = m.get('code')
        if m.get('message') is not None:
            self.message = m.get('message')
        if m.get('risk_info') is not None:
            self.risk_info = m.get('risk_info')
        if m.get('dc_risk') is not None:
            self.dc_risk = m.get('dc_risk')
        if m.get('biz_risk') is not None:
            self.biz_risk = m.get('biz_risk')
        if m.get('device_info') is not None:
            self.device_info = m.get('device_info')
        return self


class QueryDeepsecTsbmrqRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        app_id: str = None,
        env_id: str = None,
        request_id: str = None,
        tenant_id: str = None,
        merchant_id: str = None,
        app_name: str = None,
        test_flow: bool = None,
        apdid_token: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 应用来源
        self.app_id = app_id
        # 环境id
        self.env_id = env_id
        # request id
        self.request_id = request_id
        # 租户
        self.tenant_id = tenant_id
        # 商户id
        self.merchant_id = merchant_id
        # 应用来源名称, 也被用作渠道名称
        self.app_name = app_name
        # 是否测试流量, 测试流量会在处理过程中有特殊处理
        self.test_flow = test_flow
        # apdidToken
        self.apdid_token = apdid_token

    def validate(self):
        self.validate_required(self.tenant_id, 'tenant_id')
        self.validate_required(self.merchant_id, 'merchant_id')
        self.validate_required(self.apdid_token, 'apdid_token')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.app_id is not None:
            result['app_id'] = self.app_id
        if self.env_id is not None:
            result['env_id'] = self.env_id
        if self.request_id is not None:
            result['request_id'] = self.request_id
        if self.tenant_id is not None:
            result['tenant_id'] = self.tenant_id
        if self.merchant_id is not None:
            result['merchant_id'] = self.merchant_id
        if self.app_name is not None:
            result['app_name'] = self.app_name
        if self.test_flow is not None:
            result['test_flow'] = self.test_flow
        if self.apdid_token is not None:
            result['apdid_token'] = self.apdid_token
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('app_id') is not None:
            self.app_id = m.get('app_id')
        if m.get('env_id') is not None:
            self.env_id = m.get('env_id')
        if m.get('request_id') is not None:
            self.request_id = m.get('request_id')
        if m.get('tenant_id') is not None:
            self.tenant_id = m.get('tenant_id')
        if m.get('merchant_id') is not None:
            self.merchant_id = m.get('merchant_id')
        if m.get('app_name') is not None:
            self.app_name = m.get('app_name')
        if m.get('test_flow') is not None:
            self.test_flow = m.get('test_flow')
        if m.get('apdid_token') is not None:
            self.apdid_token = m.get('apdid_token')
        return self


class QueryDeepsecTsbmrqResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        device_info: str = None,
        risk_info: str = None,
        message: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 设备信息
        self.device_info = device_info
        # 风险信息标签
        self.risk_info = risk_info
        # 业务message
        self.message = message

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
        if self.device_info is not None:
            result['device_info'] = self.device_info
        if self.risk_info is not None:
            result['risk_info'] = self.risk_info
        if self.message is not None:
            result['message'] = self.message
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('device_info') is not None:
            self.device_info = m.get('device_info')
        if m.get('risk_info') is not None:
            self.risk_info = m.get('risk_info')
        if m.get('message') is not None:
            self.message = m.get('message')
        return self


class QueryThreemetaPhonereuseRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        mobile: str = None,
        date: str = None,
        carrier: str = None,
        encrypt_type: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部请求ID，由调用方自行生成并自行保证唯一，以便问题定位。
        self.outer_order_no = outer_order_no
        # 手机号「支持加密」
        self.mobile = mobile
        # 日期
        self.date = date
        # 运营商类型
        self.carrier = carrier
        # 加密类型，填写时「支持加密」字段需要对应加密后赋值。默认使用明文模式 0：明文 1：MD5
        self.encrypt_type = encrypt_type
        # 扩展参数
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.mobile, 'mobile')
        self.validate_required(self.date, 'date')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.date is not None:
            result['date'] = self.date
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('date') is not None:
            self.date = m.get('date')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryThreemetaPhonereuseResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        phone_reuse: str = None,
        carrier: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 是否二次放号
        self.phone_reuse = phone_reuse
        # CHINA_TELECOM：中国电信
        # CHINA_MOBILE：中国移动
        # CHINA_UNICOM：中国联通
        self.carrier = carrier
        # 扩展参数
        self.extern_info = extern_info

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
        if self.phone_reuse is not None:
            result['phone_reuse'] = self.phone_reuse
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('phone_reuse') is not None:
            self.phone_reuse = m.get('phone_reuse')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryTscenterDeviceRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        apdid_token: str = None,
        app_name: str = None,
        app_key_client: str = None,
        app_key_server: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 设备token
        self.apdid_token = apdid_token
        # appname
        self.app_name = app_name
        # app key client
        self.app_key_client = app_key_client
        # app key server
        self.app_key_server = app_key_server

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
        if self.apdid_token is not None:
            result['apdid_token'] = self.apdid_token
        if self.app_name is not None:
            result['app_name'] = self.app_name
        if self.app_key_client is not None:
            result['app_key_client'] = self.app_key_client
        if self.app_key_server is not None:
            result['app_key_server'] = self.app_key_server
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('apdid_token') is not None:
            self.apdid_token = m.get('apdid_token')
        if m.get('app_name') is not None:
            self.app_name = m.get('app_name')
        if m.get('app_key_client') is not None:
            self.app_key_client = m.get('app_key_client')
        if m.get('app_key_server') is not None:
            self.app_key_server = m.get('app_key_server')
        return self


class QueryTscenterDeviceResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        device_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 设备信息字符串
        self.device_info = device_info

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
        if self.device_info is not None:
            result['device_info'] = self.device_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('device_info') is not None:
            self.device_info = m.get('device_info')
        return self


class QueryEducationInfoRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        cert_no: str = None,
        cert_name: str = None,
        authorized: bool = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位。
        self.outer_order_no = outer_order_no
        # 身份证号
        self.cert_no = cert_no
        # 姓名
        self.cert_name = cert_name
        # 用户是否授权
        self.authorized = authorized
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.authorized, 'authorized')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.authorized is not None:
            result['authorized'] = self.authorized
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('authorized') is not None:
            self.authorized = m.get('authorized')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryEducationInfoResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        education_info: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 学历信息
        self.education_info = education_info
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.education_info is not None:
            result['education_info'] = self.education_info
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('education_info') is not None:
            self.education_info = m.get('education_info')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryDemoInfoRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        token: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # token
        self.token = token

    def validate(self):
        self.validate_required(self.token, 'token')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.token is not None:
            result['token'] = self.token
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('token') is not None:
            self.token = m.get('token')
        return self


class QueryDemoInfoResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        record: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # record json
        self.record = record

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
        if self.record is not None:
            result['record'] = self.record
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('record') is not None:
            self.record = m.get('record')
        return self


class CheckBankcardTwometaRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        meta_mode: str = None,
        cert_type: str = None,
        bank_card: str = None,
        mobile: str = None,
        cert_name: str = None,
        cert_no: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位。
        self.outer_order_no = outer_order_no
        # 要素入参模式： 1：银行卡号+姓名 2：银行卡号+证件号 3：银行卡号+手机号
        self.meta_mode = meta_mode
        # 证件类型： 1：居民身份证（默认值） 2：军官证 3：护照 4：回乡证 5：台胞证 6：警官证 7：士兵证 99：其他
        self.cert_type = cert_type
        # 银行卡号
        self.bank_card = bank_card
        # 手机号码
        self.mobile = mobile
        # 姓名
        self.cert_name = cert_name
        # 证件号
        self.cert_no = cert_no
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.meta_mode, 'meta_mode')
        self.validate_required(self.bank_card, 'bank_card')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.meta_mode is not None:
            result['meta_mode'] = self.meta_mode
        if self.cert_type is not None:
            result['cert_type'] = self.cert_type
        if self.bank_card is not None:
            result['bank_card'] = self.bank_card
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('meta_mode') is not None:
            self.meta_mode = m.get('meta_mode')
        if m.get('cert_type') is not None:
            self.cert_type = m.get('cert_type')
        if m.get('bank_card') is not None:
            self.bank_card = m.get('bank_card')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class CheckBankcardTwometaResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，为JSONObject。
        self.extern_info = extern_info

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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class CheckCarrierTwometaRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        meta_mode: str = None,
        mobile: str = None,
        cert_name: str = None,
        cert_no: str = None,
        carrier: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位。
        self.outer_order_no = outer_order_no
        # 加密类型，填写时「支持加密」字段需要对应加密后赋值。默认使用明文模式
        # 0：明文
        # 1：MD5
        self.encrypt_type = encrypt_type
        # 要素入参模式：
        # 1：手机号+姓名
        # 2：手机号+身份证号
        self.meta_mode = meta_mode
        # 手机号码「支持加密」
        self.mobile = mobile
        # 姓名「支持加密」
        self.cert_name = cert_name
        # 身份证号「支持加密」
        self.cert_no = cert_no
        # 运营商类型：
        # CHINA_TELECOM；
        # CHINA_MOBILE；
        # CHINA_UNICOM
        self.carrier = carrier
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.meta_mode, 'meta_mode')
        self.validate_required(self.mobile, 'mobile')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.meta_mode is not None:
            result['meta_mode'] = self.meta_mode
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('meta_mode') is not None:
            self.meta_mode = m.get('meta_mode')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class CheckCarrierTwometaResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
        carrier: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，为JSONObject。
        self.extern_info = extern_info
        # 运营商类型： CHINA_TELECOM； CHINA_MOBILE； CHINA_UNICOM
        self.carrier = carrier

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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        if self.carrier is not None:
            result['carrier'] = self.carrier
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        return self


class CreateNfcServerRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        cert_type: str = None,
        cert_no: str = None,
        cert_name: str = None,
        birthday: str = None,
        validate_date: str = None,
        mode: str = None,
        extern_param: str = None,
        meta_info: str = None,
        outer_order_no: str = None,
        scene_id: str = None,
        user_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 证件类型，ID_CARD，PASSPORT
        self.cert_type = cert_type
        # 证件号码
        self.cert_no = cert_no
        # 证件姓名
        self.cert_name = cert_name
        # 出生日期
        self.birthday = birthday
        # 证件有效期
        self.validate_date = validate_date
        # 护照要素录入模式 NONE MANUAL TRANS
        self.mode = mode
        # 扩展参数
        # {"syntheticEdoc":"Y"     是否合成证件图"}
        # {"obtainDocPhoto":"Y"    是否获取高清人像"}
        self.extern_param = extern_param
        # metainfo 环境参数，需要通过客户端 SDK 获取
        self.meta_info = meta_info
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面...
        self.outer_order_no = outer_order_no
        # 场景ID
        self.scene_id = scene_id
        # 商户自定义的用户ID
        self.user_id = user_id

    def validate(self):
        self.validate_required(self.cert_type, 'cert_type')
        self.validate_required(self.meta_info, 'meta_info')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.scene_id, 'scene_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.cert_type is not None:
            result['cert_type'] = self.cert_type
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.birthday is not None:
            result['birthday'] = self.birthday
        if self.validate_date is not None:
            result['validate_date'] = self.validate_date
        if self.mode is not None:
            result['mode'] = self.mode
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.meta_info is not None:
            result['meta_info'] = self.meta_info
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.user_id is not None:
            result['user_id'] = self.user_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('cert_type') is not None:
            self.cert_type = m.get('cert_type')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('birthday') is not None:
            self.birthday = m.get('birthday')
        if m.get('validate_date') is not None:
            self.validate_date = m.get('validate_date')
        if m.get('mode') is not None:
            self.mode = m.get('mode')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('meta_info') is not None:
            self.meta_info = m.get('meta_info')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        return self


class CreateNfcServerResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        certify_id: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 实人认证唯一标识
        self.certify_id = certify_id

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
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        return self


class QueryNfcServerRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        certify_id: str = None,
        extern_param: str = None,
        outer_order_no: str = None,
        scene_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 实人认证唯一标识
        self.certify_id = certify_id
        # 预留扩展业务参数
        self.extern_param = extern_param
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面...
        self.outer_order_no = outer_order_no
        # 场景ID
        self.scene_id = scene_id

    def validate(self):
        self.validate_required(self.certify_id, 'certify_id')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.scene_id, 'scene_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        return self


class QueryNfcServerResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        passed: str = None,
        reason: str = None,
        material_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 是否通过，通过为T，不通过为F
        self.passed = passed
        # 业务失败原因
        self.reason = reason
        # 认证主体附件信息，一般的认证场景都是返回空
        self.material_info = material_info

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
        if self.passed is not None:
            result['passed'] = self.passed
        if self.reason is not None:
            result['reason'] = self.reason
        if self.material_info is not None:
            result['material_info'] = self.material_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('passed') is not None:
            self.passed = m.get('passed')
        if m.get('reason') is not None:
            self.reason = m.get('reason')
        if m.get('material_info') is not None:
            self.material_info = m.get('material_info')
        return self


class QuerySocialriskDetailRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        enc_type: str = None,
        cert_name: str = None,
        cert_no: str = None,
        extern_param: str = None,
        scene: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权抽查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # NONE：不加密；
        # RSA：RSA加密；
        # SM2：SM2加密。
        self.enc_type = enc_type
        # 姓名（根据enc_type决定加密方式）
        self.cert_name = cert_name
        # 身份证号（根据enc_type决定加密方式）
        self.cert_no = cert_no
        # 扩展信息，预留字段
        self.extern_param = extern_param
        # 
        # 场景编号
        self.scene = scene

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.enc_type, 'enc_type')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.enc_type is not None:
            result['enc_type'] = self.enc_type
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.scene is not None:
            result['scene'] = self.scene
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('enc_type') is not None:
            self.enc_type = m.get('enc_type')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        return self


class QuerySocialriskDetailResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        risk_info: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 风险信息，为JSONObject.
        self.risk_info = risk_info
        # 扩展信息，预留字段。
        self.extern_info = extern_info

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
        if self.risk_info is not None:
            result['risk_info'] = self.risk_info
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('risk_info') is not None:
            self.risk_info = m.get('risk_info')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryCarrierNetstatusRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        mobile: str = None,
        carrier: str = None,
        encrypt_type: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位。
        self.outer_order_no = outer_order_no
        # 手机号码「支持加密」
        self.mobile = mobile
        # 运营商类型： CHINA_TELECOM； CHINA_MOBILE； CHINA_UNICOM
        self.carrier = carrier
        # 加密类型，填写时「支持加密」字段需要对应加密后赋值。默认使用明文模式
        # 0：明文
        # 1：MD5
        self.encrypt_type = encrypt_type
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.mobile, 'mobile')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryCarrierNetstatusResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        tel_network_status: str = None,
        carrier: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 在网状态结果值
        self.tel_network_status = tel_network_status
        # 运营商类型： CHINA_TELECOM； CHINA_MOBILE； CHINA_UNICOM
        self.carrier = carrier
        # 扩展信息，为JSONObject。
        # 包含携号转网状态，字段名telNumberTransStatus，字段类型为字符串，字段值示例"1"，描述：1-携号转网 0-未携号转网 2-未知
        self.extern_info = extern_info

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
        if self.tel_network_status is not None:
            result['tel_network_status'] = self.tel_network_status
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('tel_network_status') is not None:
            self.tel_network_status = m.get('tel_network_status')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QuerySocialriskBriefRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        scene: str = None,
        enc_type: str = None,
        cert_name: str = None,
        cert_no: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权抽查。
        self.outer_order_no = outer_order_no
        # 场景编号
        self.scene = scene
        # 入参加密模式： NONE：不加密； RSA：RSA加密； SM2：SM2加密。
        self.enc_type = enc_type
        # 
        # 姓名（根据enc_type决定加密方式）
        self.cert_name = cert_name
        # 身份证号（根据enc_type决定加密方式）
        self.cert_no = cert_no
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.enc_type, 'enc_type')
        self.validate_required(self.cert_no, 'cert_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.scene is not None:
            result['scene'] = self.scene
        if self.enc_type is not None:
            result['enc_type'] = self.enc_type
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        if m.get('enc_type') is not None:
            self.enc_type = m.get('enc_type')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QuerySocialriskBriefResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        risk_info: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 风险信息
        self.risk_info = risk_info
        # 扩展信息，预留字段。
        self.extern_info = extern_info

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
        if self.risk_info is not None:
            result['risk_info'] = self.risk_info
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('risk_info') is not None:
            self.risk_info = m.get('risk_info')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QuerySocialriskTobriskRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        enc_type: str = None,
        cert_no: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权抽查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # NONE：不加密；
        # RSA：RSA加密，请使用在示例代码中提供的公钥；
        # SM2：SM2加密，请使用在示例代码中提供的公钥。
        self.enc_type = enc_type
        # 身份证号（根据enc_type决定加密方式）
        self.cert_no = cert_no
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.enc_type, 'enc_type')
        self.validate_required(self.cert_no, 'cert_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.enc_type is not None:
            result['enc_type'] = self.enc_type
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('enc_type') is not None:
            self.enc_type = m.get('enc_type')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QuerySocialriskTobriskResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        risk_info: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 风险信息，为JSONObject
        self.risk_info = risk_info
        # STRING	扩展信息，预留字段。
        self.extern_info = extern_info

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
        if self.risk_info is not None:
            result['risk_info'] = self.risk_info
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('risk_info') is not None:
            self.risk_info = m.get('risk_info')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class ExecFacevrfServermodeRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        cert_name: str = None,
        cert_no: str = None,
        enc_type: str = None,
        cert_type: str = None,
        extern_param: str = None,
        facial_picture_ref: str = None,
        identity_type: str = None,
        outer_order_no: str = None,
        scene_id: str = None,
        user_id: str = None,
        user_ip: str = None,
        user_mobile: str = None,
        facial_picture_auth: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 真实姓名
        self.cert_name = cert_name
        # 证件号码
        self.cert_no = cert_no
        # cert_name、cert_no两个字段的传入模式0：明文1：密文
        self.enc_type = enc_type
        # 证件类型，如身份证
        self.cert_type = cert_type
        # 预留扩展参数
        self.extern_param = extern_param
        # 自定义比对源人脸图像，base64编码格式
        self.facial_picture_ref = facial_picture_ref
        # 身份信息来源类型，如证件
        self.identity_type = identity_type
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 场景ID
        self.scene_id = scene_id
        # 商户自定义的用户ID
        self.user_id = user_id
        # 用户的IP
        self.user_ip = user_ip
        # 用户的手机号（或其哈希值）
        self.user_mobile = user_mobile
        # 待认证的人脸图像，base64编码格式
        self.facial_picture_auth = facial_picture_auth
        # 视频文件
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id

    def validate(self):
        self.validate_required(self.identity_type, 'identity_type')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.scene_id, 'scene_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.enc_type is not None:
            result['enc_type'] = self.enc_type
        if self.cert_type is not None:
            result['cert_type'] = self.cert_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.facial_picture_ref is not None:
            result['facial_picture_ref'] = self.facial_picture_ref
        if self.identity_type is not None:
            result['identity_type'] = self.identity_type
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.user_ip is not None:
            result['user_ip'] = self.user_ip
        if self.user_mobile is not None:
            result['user_mobile'] = self.user_mobile
        if self.facial_picture_auth is not None:
            result['facial_picture_auth'] = self.facial_picture_auth
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('enc_type') is not None:
            self.enc_type = m.get('enc_type')
        if m.get('cert_type') is not None:
            self.cert_type = m.get('cert_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('facial_picture_ref') is not None:
            self.facial_picture_ref = m.get('facial_picture_ref')
        if m.get('identity_type') is not None:
            self.identity_type = m.get('identity_type')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('user_ip') is not None:
            self.user_ip = m.get('user_ip')
        if m.get('user_mobile') is not None:
            self.user_mobile = m.get('user_mobile')
        if m.get('facial_picture_auth') is not None:
            self.facial_picture_auth = m.get('facial_picture_auth')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        return self


class ExecFacevrfServermodeResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        certify_id: str = None,
        passed: str = None,
        reason: str = None,
        material_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 认证ID
        self.certify_id = certify_id
        # 是否通过，通过为T，不通过为F
        self.passed = passed
        # 业务失败原因
        self.reason = reason
        # 认证主体附件信息，包含共计类型等
        self.material_info = material_info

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
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.passed is not None:
            result['passed'] = self.passed
        if self.reason is not None:
            result['reason'] = self.reason
        if self.material_info is not None:
            result['material_info'] = self.material_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('passed') is not None:
            self.passed = m.get('passed')
        if m.get('reason') is not None:
            self.reason = m.get('reason')
        if m.get('material_info') is not None:
            self.material_info = m.get('material_info')
        return self


class QueryBankLivenessRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        cert_no: str = None,
        bank_code: str = None,
        bank_card_type: str = None,
        cert_name: str = None,
        mobile: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID
        self.outer_order_no = outer_order_no
        # 加密方式
        self.encrypt_type = encrypt_type
        # 身份证号
        self.cert_no = cert_no
        # 银行编码
        self.bank_code = bank_code
        # 1=借记卡+贷记卡（默认）；2=借记卡
        self.bank_card_type = bank_card_type
        # 姓名
        self.cert_name = cert_name
        # 手机号码
        self.mobile = mobile
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.encrypt_type, 'encrypt_type')
        self.validate_required(self.bank_code, 'bank_code')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.bank_code is not None:
            result['bank_code'] = self.bank_code
        if self.bank_card_type is not None:
            result['bank_card_type'] = self.bank_card_type
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('bank_code') is not None:
            self.bank_code = m.get('bank_code')
        if m.get('bank_card_type') is not None:
            self.bank_card_type = m.get('bank_card_type')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryBankLivenessResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        liveness_info: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 银行活跃度详情，可解析为JSONArray。
        self.liveness_info = liveness_info
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.liveness_info is not None:
            result['liveness_info'] = self.liveness_info
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('liveness_info') is not None:
            self.liveness_info = m.get('liveness_info')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class CreateConsoleDomainRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        scene_id: str = None,
        biz_id: str = None,
        mini_program_name: str = None,
        platform: str = None,
        check_file_name: str = None,
        check_file_body: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 场景id
        self.scene_id = scene_id
        # 用于排查问题
        self.biz_id = biz_id
        # 客户填自己需要绑定的小程序名称
        self.mini_program_name = mini_program_name
        # 所属平台，微信、支付宝
        self.platform = platform
        # 校验文件的名称
        self.check_file_name = check_file_name
        # 填校验文件里面的内容
        self.check_file_body = check_file_body

    def validate(self):
        self.validate_required(self.scene_id, 'scene_id')
        self.validate_required(self.biz_id, 'biz_id')
        self.validate_required(self.mini_program_name, 'mini_program_name')
        self.validate_required(self.platform, 'platform')
        self.validate_required(self.check_file_name, 'check_file_name')
        self.validate_required(self.check_file_body, 'check_file_body')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.biz_id is not None:
            result['biz_id'] = self.biz_id
        if self.mini_program_name is not None:
            result['mini_program_name'] = self.mini_program_name
        if self.platform is not None:
            result['platform'] = self.platform
        if self.check_file_name is not None:
            result['check_file_name'] = self.check_file_name
        if self.check_file_body is not None:
            result['check_file_body'] = self.check_file_body
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('biz_id') is not None:
            self.biz_id = m.get('biz_id')
        if m.get('mini_program_name') is not None:
            self.mini_program_name = m.get('mini_program_name')
        if m.get('platform') is not None:
            self.platform = m.get('platform')
        if m.get('check_file_name') is not None:
            self.check_file_name = m.get('check_file_name')
        if m.get('check_file_body') is not None:
            self.check_file_body = m.get('check_file_body')
        return self


class CreateConsoleDomainResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        domain: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 返回绑定的域名
        self.domain = domain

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
        if self.domain is not None:
            result['domain'] = self.domain
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('domain') is not None:
            self.domain = m.get('domain')
        return self


class DeleteConsoleDomainRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        scene_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 控制台场景id
        self.scene_id = scene_id

    def validate(self):
        self.validate_required(self.scene_id, 'scene_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        return self


class DeleteConsoleDomainResponse(TeaModel):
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


class InitCarrierRepairmobileRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        process_id: str = None,
        carrier: str = None,
        encrypt_type: str = None,
        cert_no: str = None,
        name: str = None,
        mobile: str = None,
        scene: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 流程ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，用于流程串联。
        self.process_id = process_id
        # 运营商类型，取值如下：
        # CHINA_TELECOM：中国电信
        # CHINA_MOBILE：中国移动
        # CHINA_UNICOM：中国联通
        self.carrier = carrier
        # 入参加密模式：
        # "0"（默认值）：不加密；
        # "2"：身份证号、曾用手机号字段都需填写SHA256加密后的字符串。
        # 默认未"0"
        self.encrypt_type = encrypt_type
        # 失联修复身份证号，使用入参加密模式加密
        self.cert_no = cert_no
        # 用户姓名，明文
        self.name = name
        # 曾用手机号码，使用入参加密模式加密
        self.mobile = mobile
        # 场景值
        self.scene = scene
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.process_id, 'process_id')
        self.validate_required(self.carrier, 'carrier')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.name, 'name')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.process_id is not None:
            result['process_id'] = self.process_id
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.name is not None:
            result['name'] = self.name
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.scene is not None:
            result['scene'] = self.scene
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('process_id') is not None:
            self.process_id = m.get('process_id')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('name') is not None:
            self.name = m.get('name')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class InitCarrierRepairmobileResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        process_id: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 流程ID，和客户入参的process_id一致
        self.process_id = process_id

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
        if self.process_id is not None:
            result['process_id'] = self.process_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('process_id') is not None:
            self.process_id = m.get('process_id')
        return self


class QueryCarrierRepairmobileRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        process_id: str = None,
        scene: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 失联修复初始化的流程ID
        self.process_id = process_id
        # 场景值
        self.scene = scene
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.process_id, 'process_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.process_id is not None:
            result['process_id'] = self.process_id
        if self.scene is not None:
            result['scene'] = self.scene
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('process_id') is not None:
            self.process_id = m.get('process_id')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryCarrierRepairmobileResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        count: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 失联人手机号修复数量
        self.count = count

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
        if self.count is not None:
            result['count'] = self.count
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('count') is not None:
            self.count = m.get('count')
        return self


class BindCarrierRepairmobileRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        process_id: str = None,
        cert_no: str = None,
        mobile_num: str = None,
        mobile_a: str = None,
        mobile_type: str = None,
        scene: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 失联修复初始化的流程ID
        self.process_id = process_id
        # 身份证号，和失联修复初始化接口身份证号加密方式保持一致
        self.cert_no = cert_no
        # 修复的手机号排序，例如绑定第一个修复手机号填入1
        self.mobile_num = mobile_num
        # 主叫号码
        self.mobile_a = mobile_a
        # 主叫类型1-手机号码 2-固话
        # 默认为1
        self.mobile_type = mobile_type
        # 场景值
        self.scene = scene
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.process_id, 'process_id')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.mobile_num, 'mobile_num')
        self.validate_required(self.mobile_a, 'mobile_a')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.process_id is not None:
            result['process_id'] = self.process_id
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.mobile_num is not None:
            result['mobile_num'] = self.mobile_num
        if self.mobile_a is not None:
            result['mobile_a'] = self.mobile_a
        if self.mobile_type is not None:
            result['mobile_type'] = self.mobile_type
        if self.scene is not None:
            result['scene'] = self.scene
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('process_id') is not None:
            self.process_id = m.get('process_id')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('mobile_num') is not None:
            self.mobile_num = m.get('mobile_num')
        if m.get('mobile_a') is not None:
            self.mobile_a = m.get('mobile_a')
        if m.get('mobile_type') is not None:
            self.mobile_type = m.get('mobile_type')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class BindCarrierRepairmobileResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        mobile_x: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 小号（实际拨打返回的虚拟小号）
        self.mobile_x = mobile_x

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
        if self.mobile_x is not None:
            result['mobile_x'] = self.mobile_x
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('mobile_x') is not None:
            self.mobile_x = m.get('mobile_x')
        return self


class ApplyExtOrgdataRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        org_name: str = None,
        data_type: str = None,
        data_content: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 是	入参加密模式：
        # "0"（默认值）：不加密；
        # "4"：RSA加密
        self.encrypt_type = encrypt_type
        # 星火保
        self.org_name = org_name
        # 外部机构数据类型，取值如下： AXINSUR_BANK_LIVENESS：星火保蚂蚁推荐卡
        self.data_type = data_type
        # 机构上报数据，json数组
        self.data_content = data_content

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.encrypt_type, 'encrypt_type')
        self.validate_required(self.org_name, 'org_name')
        self.validate_required(self.data_type, 'data_type')
        self.validate_required(self.data_content, 'data_content')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.org_name is not None:
            result['org_name'] = self.org_name
        if self.data_type is not None:
            result['data_type'] = self.data_type
        if self.data_content is not None:
            result['data_content'] = self.data_content
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('org_name') is not None:
            self.org_name = m.get('org_name')
        if m.get('data_type') is not None:
            self.data_type = m.get('data_type')
        if m.get('data_content') is not None:
            self.data_content = m.get('data_content')
        return self


class ApplyExtOrgdataResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        result: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 上报结果
        self.result = result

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
        if self.result is not None:
            result['result'] = self.result
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('result') is not None:
            self.result = m.get('result')
        return self


class CreateFaceverifyServerRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        biz_code: str = None,
        scene_id: str = None,
        identity_type: str = None,
        cert_type: str = None,
        cert_name: str = None,
        cert_no: str = None,
        callback_url: str = None,
        enc_type: str = None,
        extern_param: str = None,
        facial_picture_ref: str = None,
        meta_info: str = None,
        return_url: str = None,
        user_id: str = None,
        user_ip: str = None,
        user_mobile: str = None,
        callback_need_retry: str = None,
        model: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        material_enc_type: str = None,
        material_enc_token: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 认证模式码
        self.biz_code = biz_code
        # 场景ID
        self.scene_id = scene_id
        # 身份信息来源类型，如证件
        self.identity_type = identity_type
        # 证件类型，如身份证
        self.cert_type = cert_type
        # 真实姓名
        self.cert_name = cert_name
        # 证件号码
        self.cert_no = cert_no
        # h5认证完成后，服务端回调此地址通知商户认证结果
        self.callback_url = callback_url
        # cert_name、cert_no两个字段的传入模式。0：明文1：密文
        self.enc_type = enc_type
        # 预留扩展参数
        self.extern_param = extern_param
        # 自定义比对源人脸图像，base64编码格式
        self.facial_picture_ref = facial_picture_ref
        # metainfo 环境参数，需要通过客户端 SDK 获取
        self.meta_info = meta_info
        # 回跳地址
        self.return_url = return_url
        # 商户自定义的用户ID
        self.user_id = user_id
        # 用户的IP
        self.user_ip = user_ip
        # 用户的手机号
        self.user_mobile = user_mobile
        # callbackUrl回调时是否需要重试，默认false(不需要重试)
        self.callback_need_retry = callback_need_retry
        # 活体检测的类型
        self.model = model
        # 图片文件
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 图片的传入加密模式
        # 0：明文
        # 1：AES加密
        self.material_enc_type = material_enc_type
        # 公钥加密后的密钥，用于传入的加密图片/视频
        self.material_enc_token = material_enc_token

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.biz_code, 'biz_code')
        self.validate_required(self.scene_id, 'scene_id')
        self.validate_required(self.identity_type, 'identity_type')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.biz_code is not None:
            result['biz_code'] = self.biz_code
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.identity_type is not None:
            result['identity_type'] = self.identity_type
        if self.cert_type is not None:
            result['cert_type'] = self.cert_type
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.callback_url is not None:
            result['callback_url'] = self.callback_url
        if self.enc_type is not None:
            result['enc_type'] = self.enc_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.facial_picture_ref is not None:
            result['facial_picture_ref'] = self.facial_picture_ref
        if self.meta_info is not None:
            result['meta_info'] = self.meta_info
        if self.return_url is not None:
            result['return_url'] = self.return_url
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.user_ip is not None:
            result['user_ip'] = self.user_ip
        if self.user_mobile is not None:
            result['user_mobile'] = self.user_mobile
        if self.callback_need_retry is not None:
            result['callback_need_retry'] = self.callback_need_retry
        if self.model is not None:
            result['model'] = self.model
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.material_enc_type is not None:
            result['material_enc_type'] = self.material_enc_type
        if self.material_enc_token is not None:
            result['material_enc_token'] = self.material_enc_token
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('biz_code') is not None:
            self.biz_code = m.get('biz_code')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('identity_type') is not None:
            self.identity_type = m.get('identity_type')
        if m.get('cert_type') is not None:
            self.cert_type = m.get('cert_type')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('callback_url') is not None:
            self.callback_url = m.get('callback_url')
        if m.get('enc_type') is not None:
            self.enc_type = m.get('enc_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('facial_picture_ref') is not None:
            self.facial_picture_ref = m.get('facial_picture_ref')
        if m.get('meta_info') is not None:
            self.meta_info = m.get('meta_info')
        if m.get('return_url') is not None:
            self.return_url = m.get('return_url')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('user_ip') is not None:
            self.user_ip = m.get('user_ip')
        if m.get('user_mobile') is not None:
            self.user_mobile = m.get('user_mobile')
        if m.get('callback_need_retry') is not None:
            self.callback_need_retry = m.get('callback_need_retry')
        if m.get('model') is not None:
            self.model = m.get('model')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('material_enc_type') is not None:
            self.material_enc_type = m.get('material_enc_type')
        if m.get('material_enc_token') is not None:
            self.material_enc_token = m.get('material_enc_token')
        return self


class CreateFaceverifyServerResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        certify_id: str = None,
        certify_url: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 实人认证唯一标识
        self.certify_id = certify_id
        # 认证地址。只在特定场景返回。
        self.certify_url = certify_url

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
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.certify_url is not None:
            result['certify_url'] = self.certify_url
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('certify_url') is not None:
            self.certify_url = m.get('certify_url')
        return self


class QueryFaceverifyServerRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        certify_id: str = None,
        outer_order_no: str = None,
        scene_id: str = None,
        extern_param: str = None,
        material_hash: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 实人认证唯一标识
        self.certify_id = certify_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 场景ID
        self.scene_id = scene_id
        # 预留扩展业务参数
        self.extern_param = extern_param
        # 认证材料（如人脸图像）的哈希
        self.material_hash = material_hash

    def validate(self):
        self.validate_required(self.certify_id, 'certify_id')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.scene_id, 'scene_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.material_hash is not None:
            result['material_hash'] = self.material_hash
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('material_hash') is not None:
            self.material_hash = m.get('material_hash')
        return self


class QueryFaceverifyServerResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        identity_info: str = None,
        material_info: str = None,
        material_matched: str = None,
        passed: str = None,
        reason: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 认证的主体信息，一般的认证场景返回为空
        self.identity_info = identity_info
        # 认证主体附件信息，一般的认证场景都是返回空
        self.material_info = material_info
        # 认证材料哈希是否匹配
        self.material_matched = material_matched
        # 是否通过，通过为T，不通过为F
        self.passed = passed
        # 业务失败原因
        self.reason = reason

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
        if self.identity_info is not None:
            result['identity_info'] = self.identity_info
        if self.material_info is not None:
            result['material_info'] = self.material_info
        if self.material_matched is not None:
            result['material_matched'] = self.material_matched
        if self.passed is not None:
            result['passed'] = self.passed
        if self.reason is not None:
            result['reason'] = self.reason
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('identity_info') is not None:
            self.identity_info = m.get('identity_info')
        if m.get('material_info') is not None:
            self.material_info = m.get('material_info')
        if m.get('material_matched') is not None:
            self.material_matched = m.get('material_matched')
        if m.get('passed') is not None:
            self.passed = m.get('passed')
        if m.get('reason') is not None:
            self.reason = m.get('reason')
        return self


class QueryBankLivenessplusRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        cert_no: str = None,
        bank_code: str = None,
        bank_card_type: str = None,
        cert_name: str = None,
        mobile: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID
        self.outer_order_no = outer_order_no
        # 加密方式
        self.encrypt_type = encrypt_type
        # 身份证号
        self.cert_no = cert_no
        # 银行编码
        self.bank_code = bank_code
        # 1=借记卡+贷记卡（默认）；2=借记卡
        self.bank_card_type = bank_card_type
        # 姓名
        self.cert_name = cert_name
        # 手机号码
        self.mobile = mobile
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.encrypt_type, 'encrypt_type')
        self.validate_required(self.bank_code, 'bank_code')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.bank_code is not None:
            result['bank_code'] = self.bank_code
        if self.bank_card_type is not None:
            result['bank_card_type'] = self.bank_card_type
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('bank_code') is not None:
            self.bank_code = m.get('bank_code')
        if m.get('bank_card_type') is not None:
            self.bank_card_type = m.get('bank_card_type')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryBankLivenessplusResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        liveness_info: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 银行活跃度详情，可解析为JSONArray。
        self.liveness_info = liveness_info
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.liveness_info is not None:
            result['liveness_info'] = self.liveness_info
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('liveness_info') is not None:
            self.liveness_info = m.get('liveness_info')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class ExecFaceverifyServermodeRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        cert_name: str = None,
        cert_no: str = None,
        enc_type: str = None,
        cert_type: str = None,
        extern_param: str = None,
        facial_picture_ref: str = None,
        identity_type: str = None,
        outer_order_no: str = None,
        scene_id: str = None,
        user_id: str = None,
        user_ip: str = None,
        user_mobile: str = None,
        facial_picture_auth: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        material_enc_type: str = None,
        material_enc_token: str = None,
        facial_picture_ref_file_id: str = None,
        facial_picture_auth_file_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 真实姓名
        self.cert_name = cert_name
        # 证件号码
        self.cert_no = cert_no
        # cert_name、cert_no两个字段的传入模式0：明文 1：密文
        self.enc_type = enc_type
        # 证件类型，如身份证
        self.cert_type = cert_type
        # 预留扩展参数
        self.extern_param = extern_param
        # 自定义比对源人脸图像，base64编码格式
        self.facial_picture_ref = facial_picture_ref
        # 身份信息来源类型，如证件
        self.identity_type = identity_type
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 场景ID
        self.scene_id = scene_id
        # 商户自定义的用户ID
        self.user_id = user_id
        # 用户的IP
        self.user_ip = user_ip
        # 用户的手机号（或其哈希值）
        self.user_mobile = user_mobile
        # 待认证的人脸图像，base64编码格式
        self.facial_picture_auth = facial_picture_auth
        # 视频文件
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 图片的传入加密模式 0：明文 1：AES加密
        self.material_enc_type = material_enc_type
        # 公钥加密后的密钥，用于传入的加密图片/视频
        self.material_enc_token = material_enc_token
        # 自定义比对源人脸图像 file id
        self.facial_picture_ref_file_id = facial_picture_ref_file_id
        # 待认证的人脸图像 file id
        self.facial_picture_auth_file_id = facial_picture_auth_file_id

    def validate(self):
        self.validate_required(self.identity_type, 'identity_type')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.scene_id, 'scene_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.enc_type is not None:
            result['enc_type'] = self.enc_type
        if self.cert_type is not None:
            result['cert_type'] = self.cert_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.facial_picture_ref is not None:
            result['facial_picture_ref'] = self.facial_picture_ref
        if self.identity_type is not None:
            result['identity_type'] = self.identity_type
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.user_ip is not None:
            result['user_ip'] = self.user_ip
        if self.user_mobile is not None:
            result['user_mobile'] = self.user_mobile
        if self.facial_picture_auth is not None:
            result['facial_picture_auth'] = self.facial_picture_auth
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.material_enc_type is not None:
            result['material_enc_type'] = self.material_enc_type
        if self.material_enc_token is not None:
            result['material_enc_token'] = self.material_enc_token
        if self.facial_picture_ref_file_id is not None:
            result['facial_picture_ref_file_id'] = self.facial_picture_ref_file_id
        if self.facial_picture_auth_file_id is not None:
            result['facial_picture_auth_file_id'] = self.facial_picture_auth_file_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('enc_type') is not None:
            self.enc_type = m.get('enc_type')
        if m.get('cert_type') is not None:
            self.cert_type = m.get('cert_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('facial_picture_ref') is not None:
            self.facial_picture_ref = m.get('facial_picture_ref')
        if m.get('identity_type') is not None:
            self.identity_type = m.get('identity_type')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('user_ip') is not None:
            self.user_ip = m.get('user_ip')
        if m.get('user_mobile') is not None:
            self.user_mobile = m.get('user_mobile')
        if m.get('facial_picture_auth') is not None:
            self.facial_picture_auth = m.get('facial_picture_auth')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('material_enc_type') is not None:
            self.material_enc_type = m.get('material_enc_type')
        if m.get('material_enc_token') is not None:
            self.material_enc_token = m.get('material_enc_token')
        if m.get('facial_picture_ref_file_id') is not None:
            self.facial_picture_ref_file_id = m.get('facial_picture_ref_file_id')
        if m.get('facial_picture_auth_file_id') is not None:
            self.facial_picture_auth_file_id = m.get('facial_picture_auth_file_id')
        return self


class ExecFaceverifyServermodeResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        certify_id: str = None,
        passed: str = None,
        reason: str = None,
        material_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 认证ID
        self.certify_id = certify_id
        # 是否通过，通过为T，不通过为F
        self.passed = passed
        # 业务失败原因
        self.reason = reason
        # 认证主体附件信息，包含共计类型等
        self.material_info = material_info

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
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.passed is not None:
            result['passed'] = self.passed
        if self.reason is not None:
            result['reason'] = self.reason
        if self.material_info is not None:
            result['material_info'] = self.material_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('passed') is not None:
            self.passed = m.get('passed')
        if m.get('reason') is not None:
            self.reason = m.get('reason')
        if m.get('material_info') is not None:
            self.material_info = m.get('material_info')
        return self


class CreateAlipayverifyServerRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        biz_code: str = None,
        scene_id: str = None,
        identity_type: str = None,
        cert_type: str = None,
        cert_name: str = None,
        cert_no: str = None,
        callback_url: str = None,
        enc_type: str = None,
        extern_param: str = None,
        facial_picture_ref: str = None,
        meta_info: str = None,
        return_url: str = None,
        user_id: str = None,
        user_ip: str = None,
        user_mobile: str = None,
        callback_need_retry: str = None,
        model: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 认证模式码
        self.biz_code = biz_code
        # 场景ID
        self.scene_id = scene_id
        # 身份信息来源类型，如证件
        self.identity_type = identity_type
        # 证件类型，如身份证
        self.cert_type = cert_type
        # 真实姓名
        self.cert_name = cert_name
        # 证件号码
        self.cert_no = cert_no
        # h5认证完成后，服务端回调此地址通知商户认证结果
        self.callback_url = callback_url
        # cert_name、cert_no两个字段的传入模式。0：明文1：密文
        self.enc_type = enc_type
        # 预留扩展参数
        self.extern_param = extern_param
        # 自定义比对源人脸图像，base64编码格式
        self.facial_picture_ref = facial_picture_ref
        # metainfo 环境参数，需要通过客户端 SDK 获取
        self.meta_info = meta_info
        # 回跳地址
        self.return_url = return_url
        # 商户自定义的用户ID
        self.user_id = user_id
        # 用户的IP
        self.user_ip = user_ip
        # 用户的手机号
        self.user_mobile = user_mobile
        # callbackUrl回调时是否需要重试，默认false(不需要重试)
        self.callback_need_retry = callback_need_retry
        # 活体检测的类型
        self.model = model

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.biz_code, 'biz_code')
        self.validate_required(self.scene_id, 'scene_id')
        self.validate_required(self.identity_type, 'identity_type')
        self.validate_required(self.cert_type, 'cert_type')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.biz_code is not None:
            result['biz_code'] = self.biz_code
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.identity_type is not None:
            result['identity_type'] = self.identity_type
        if self.cert_type is not None:
            result['cert_type'] = self.cert_type
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.callback_url is not None:
            result['callback_url'] = self.callback_url
        if self.enc_type is not None:
            result['enc_type'] = self.enc_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.facial_picture_ref is not None:
            result['facial_picture_ref'] = self.facial_picture_ref
        if self.meta_info is not None:
            result['meta_info'] = self.meta_info
        if self.return_url is not None:
            result['return_url'] = self.return_url
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.user_ip is not None:
            result['user_ip'] = self.user_ip
        if self.user_mobile is not None:
            result['user_mobile'] = self.user_mobile
        if self.callback_need_retry is not None:
            result['callback_need_retry'] = self.callback_need_retry
        if self.model is not None:
            result['model'] = self.model
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('biz_code') is not None:
            self.biz_code = m.get('biz_code')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('identity_type') is not None:
            self.identity_type = m.get('identity_type')
        if m.get('cert_type') is not None:
            self.cert_type = m.get('cert_type')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('callback_url') is not None:
            self.callback_url = m.get('callback_url')
        if m.get('enc_type') is not None:
            self.enc_type = m.get('enc_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('facial_picture_ref') is not None:
            self.facial_picture_ref = m.get('facial_picture_ref')
        if m.get('meta_info') is not None:
            self.meta_info = m.get('meta_info')
        if m.get('return_url') is not None:
            self.return_url = m.get('return_url')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('user_ip') is not None:
            self.user_ip = m.get('user_ip')
        if m.get('user_mobile') is not None:
            self.user_mobile = m.get('user_mobile')
        if m.get('callback_need_retry') is not None:
            self.callback_need_retry = m.get('callback_need_retry')
        if m.get('model') is not None:
            self.model = m.get('model')
        return self


class CreateAlipayverifyServerResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        certify_id: str = None,
        certify_url: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 实人认证唯一标识
        self.certify_id = certify_id
        # 认证地址。只在特定场景返回。
        self.certify_url = certify_url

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
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.certify_url is not None:
            result['certify_url'] = self.certify_url
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('certify_url') is not None:
            self.certify_url = m.get('certify_url')
        return self


class QueryAlipayverifyServerRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        certify_id: str = None,
        outer_order_no: str = None,
        scene_id: str = None,
        extern_param: str = None,
        material_hash: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 实人认证唯一标识
        self.certify_id = certify_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 场景ID
        self.scene_id = scene_id
        # 预留扩展业务参数
        self.extern_param = extern_param
        # 认证材料（如人脸图像）的哈希
        self.material_hash = material_hash

    def validate(self):
        self.validate_required(self.certify_id, 'certify_id')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.scene_id, 'scene_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.material_hash is not None:
            result['material_hash'] = self.material_hash
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('material_hash') is not None:
            self.material_hash = m.get('material_hash')
        return self


class QueryAlipayverifyServerResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        identity_info: str = None,
        material_info: str = None,
        material_matched: str = None,
        passed: str = None,
        reason: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 认证的主体信息，一般的认证场景返回为空
        self.identity_info = identity_info
        # 认证主体附件信息，一般的认证场景都是返回空
        self.material_info = material_info
        # 是否通过，通过为T，不通过为F
        self.material_matched = material_matched
        # 是否通过，通过为T，不通过为F
        self.passed = passed
        # 业务失败原因
        self.reason = reason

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
        if self.identity_info is not None:
            result['identity_info'] = self.identity_info
        if self.material_info is not None:
            result['material_info'] = self.material_info
        if self.material_matched is not None:
            result['material_matched'] = self.material_matched
        if self.passed is not None:
            result['passed'] = self.passed
        if self.reason is not None:
            result['reason'] = self.reason
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('identity_info') is not None:
            self.identity_info = m.get('identity_info')
        if m.get('material_info') is not None:
            self.material_info = m.get('material_info')
        if m.get('material_matched') is not None:
            self.material_matched = m.get('material_matched')
        if m.get('passed') is not None:
            self.passed = m.get('passed')
        if m.get('reason') is not None:
            self.reason = m.get('reason')
        return self


class CheckCarTwometaRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        license_plate: str = None,
        cert_name: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # "0"：不加密；
        self.encrypt_type = encrypt_type
        # 车牌号
        self.license_plate = license_plate
        # 姓名
        self.cert_name = cert_name
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.encrypt_type, 'encrypt_type')
        self.validate_required(self.license_plate, 'license_plate')
        self.validate_required(self.cert_name, 'cert_name')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.license_plate is not None:
            result['license_plate'] = self.license_plate
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('license_plate') is not None:
            self.license_plate = m.get('license_plate')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class CheckCarTwometaResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，为JSONObject。
        self.extern_info = extern_info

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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryEducationBackgroundRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        cert_no: str = None,
        mobile: str = None,
        cert_name: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # "0"：不加密；
        self.encrypt_type = encrypt_type
        # 身份证号
        self.cert_no = cert_no
        # 手机号码
        self.mobile = mobile
        # 姓名
        self.cert_name = cert_name
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.encrypt_type, 'encrypt_type')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.cert_name, 'cert_name')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryEducationBackgroundResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        education_info: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 学历信息，仅当结果码为OK时返回。学历信息字段为一JSONArray。
        self.education_info = education_info
        # 扩展信息，预留字段。
        self.extern_info = extern_info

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
        if self.education_info is not None:
            result['education_info'] = self.education_info
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('education_info') is not None:
            self.education_info = m.get('education_info')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryBankLivenessfourRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        cert_no: str = None,
        bank_code: str = None,
        bank_card_type: str = None,
        cert_name: str = None,
        mobile: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID
        self.outer_order_no = outer_order_no
        # 加密方式
        self.encrypt_type = encrypt_type
        # 身份证号
        self.cert_no = cert_no
        # 银行编码
        self.bank_code = bank_code
        # bank_card_type
        # 1：借记卡+贷记卡（默认）；
        # 2：借记卡
        # 3：贷记卡
        self.bank_card_type = bank_card_type
        # 姓名
        self.cert_name = cert_name
        # 手机号码
        self.mobile = mobile
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.encrypt_type, 'encrypt_type')
        self.validate_required(self.bank_code, 'bank_code')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.bank_code is not None:
            result['bank_code'] = self.bank_code
        if self.bank_card_type is not None:
            result['bank_card_type'] = self.bank_card_type
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('bank_code') is not None:
            self.bank_code = m.get('bank_code')
        if m.get('bank_card_type') is not None:
            self.bank_card_type = m.get('bank_card_type')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryBankLivenessfourResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        liveness_info: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 银行活跃度详情，可解析为JSONArray。
        self.liveness_info = liveness_info
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.liveness_info is not None:
            result['liveness_info'] = self.liveness_info
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('liveness_info') is not None:
            self.liveness_info = m.get('liveness_info')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryFaceverifyServermaterialRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        certify_id: str = None,
        outer_order_no: str = None,
        scene_id: str = None,
        extern_param: str = None,
        material_enc_type: str = None,
        material_enc_token: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 实人认证唯一标识
        self.certify_id = certify_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 场景ID
        self.scene_id = scene_id
        # 预留扩展业务参数
        self.extern_param = extern_param
        # 图片的传入加密模式 0：明文 1：AES加密
        self.material_enc_type = material_enc_type
        # 公钥加密后的密钥，用于传入的加密图片/视频
        self.material_enc_token = material_enc_token

    def validate(self):
        self.validate_required(self.certify_id, 'certify_id')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.scene_id, 'scene_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.material_enc_type is not None:
            result['material_enc_type'] = self.material_enc_type
        if self.material_enc_token is not None:
            result['material_enc_token'] = self.material_enc_token
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('material_enc_type') is not None:
            self.material_enc_type = m.get('material_enc_type')
        if m.get('material_enc_token') is not None:
            self.material_enc_token = m.get('material_enc_token')
        return self


class QueryFaceverifyServermaterialResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        material_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 认证主体附件信息
        self.material_info = material_info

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
        if self.material_info is not None:
            result['material_info'] = self.material_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('material_info') is not None:
            self.material_info = m.get('material_info')
        return self


class ScaleinImageRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 图片
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id

    def validate(self):
        self.validate_required(self.file_id, 'file_id')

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
        return self


class ScaleinImageResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        base_64: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 压缩后的图片base64
        self.base_64 = base_64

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
        if self.base_64 is not None:
            result['base64'] = self.base_64
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('base64') is not None:
            self.base_64 = m.get('base64')
        return self


class RecognizeOcrIndividualcardRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        ocr_type: str = None,
        data_type: str = None,
        data_content: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        req_enc_type: str = None,
        resp_enc_type: str = None,
        enc_token: str = None,
        risk_info_type: str = None,
        return_photo: str = None,
        return_image: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 长度不超过32位的0-9A-Za-z字符串。 外部请求ID，由调用方自行生成并自行保证唯一，以便问题定位。
        self.outer_order_no = outer_order_no
        # 待识别的卡类型。取值约束：ID_CARD（身份证）;EEP_TO_ML_CARD（港澳来往大陆通行证）;BANK_CARD（银行卡）
        self.ocr_type = ocr_type
        # 传入的图片是base64编码的图片还是图片的URL。取值约束：BASE64（类型为base64）；FILE(文件)、URL（暂不支持）
        self.data_type = data_type
        # 传入的图片的具体内容，需要与data_type的选择保持一致。
        # 
        self.data_content = data_content
        # 证件图片
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 入参data_content是否经AES加密。不填默认不加密。取值约束：0（不加密）；1（加密）
        self.req_enc_type = req_enc_type
        # 出参ocr_info是否经AES加密。不填默认不加密。取值约束：0（不加密）；1（加密）
        self.resp_enc_type = resp_enc_type
        # 经过公钥RSA加密的AES密钥，用于对出参ocr_info加密。当req_enc_type = 1或resp_enc_type = 1时必填。
        self.enc_token = enc_token
        # 是否启用防伪检测，如果启用，出参会输出riskInfo字段。不填默认不启用防伪。取值约束：0（不启用）；1（启用）
        self.risk_info_type = risk_info_type
        # 是否返回身份证头像照片 0：否 1：是 不填默认不返回。
        self.return_photo = return_photo
        # 是否返回身份证图片 0：否 1：是 不填默认不返回。
        self.return_image = return_image
        # 扩展信息JSON串。
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.ocr_type, 'ocr_type')
        self.validate_required(self.data_type, 'data_type')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.ocr_type is not None:
            result['ocr_type'] = self.ocr_type
        if self.data_type is not None:
            result['data_type'] = self.data_type
        if self.data_content is not None:
            result['data_content'] = self.data_content
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.req_enc_type is not None:
            result['req_enc_type'] = self.req_enc_type
        if self.resp_enc_type is not None:
            result['resp_enc_type'] = self.resp_enc_type
        if self.enc_token is not None:
            result['enc_token'] = self.enc_token
        if self.risk_info_type is not None:
            result['risk_info_type'] = self.risk_info_type
        if self.return_photo is not None:
            result['return_photo'] = self.return_photo
        if self.return_image is not None:
            result['return_image'] = self.return_image
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('ocr_type') is not None:
            self.ocr_type = m.get('ocr_type')
        if m.get('data_type') is not None:
            self.data_type = m.get('data_type')
        if m.get('data_content') is not None:
            self.data_content = m.get('data_content')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('req_enc_type') is not None:
            self.req_enc_type = m.get('req_enc_type')
        if m.get('resp_enc_type') is not None:
            self.resp_enc_type = m.get('resp_enc_type')
        if m.get('enc_token') is not None:
            self.enc_token = m.get('enc_token')
        if m.get('risk_info_type') is not None:
            self.risk_info_type = m.get('risk_info_type')
        if m.get('return_photo') is not None:
            self.return_photo = m.get('return_photo')
        if m.get('return_image') is not None:
            self.return_image = m.get('return_image')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class RecognizeOcrIndividualcardResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        ocr_info: OcrInfo = None,
        risk_info: RiskInfo = None,
        ext_info: str = None,
        ocr_info_encrypt: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 识别结果，为JSON串。如果入参resp_enc_type=1则是经过AES加密后的JSON串。
        self.ocr_info = ocr_info
        # 防伪结果，为JSON串。如果入参resp_enc_type=1则是经过AES加密后的JSON串。 如果不启用防伪，则不返回该字段。
        self.risk_info = risk_info
        # 扩展信息JSON串。
        self.ext_info = ext_info
        # 加密后的识别结果
        self.ocr_info_encrypt = ocr_info_encrypt

    def validate(self):
        if self.ocr_info:
            self.ocr_info.validate()
        if self.risk_info:
            self.risk_info.validate()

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
        if self.ocr_info is not None:
            result['ocr_info'] = self.ocr_info.to_map()
        if self.risk_info is not None:
            result['risk_info'] = self.risk_info.to_map()
        if self.ext_info is not None:
            result['ext_info'] = self.ext_info
        if self.ocr_info_encrypt is not None:
            result['ocr_info_encrypt'] = self.ocr_info_encrypt
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('ocr_info') is not None:
            temp_model = OcrInfo()
            self.ocr_info = temp_model.from_map(m['ocr_info'])
        if m.get('risk_info') is not None:
            temp_model = RiskInfo()
            self.risk_info = temp_model.from_map(m['risk_info'])
        if m.get('ext_info') is not None:
            self.ext_info = m.get('ext_info')
        if m.get('ocr_info_encrypt') is not None:
            self.ocr_info_encrypt = m.get('ocr_info_encrypt')
        return self


class CheckIdcardFourmetaRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        cert_name: str = None,
        cert_no: str = None,
        begin_date: str = None,
        expiry_date: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 姓名
        self.cert_name = cert_name
        # 身份证号码
        self.cert_no = cert_no
        # 开始时间，yyyyMMdd格式的注册日期。
        self.begin_date = begin_date
        # 失效时间，yyyyMMdd格式的注册日期。(长期有效
        # 身份证填 8 个 0))
        self.expiry_date = expiry_date
        # map结果的json数据格式，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.begin_date, 'begin_date')
        self.validate_required(self.expiry_date, 'expiry_date')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.begin_date is not None:
            result['begin_date'] = self.begin_date
        if self.expiry_date is not None:
            result['expiry_date'] = self.expiry_date
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('begin_date') is not None:
            self.begin_date = m.get('begin_date')
        if m.get('expiry_date') is not None:
            self.expiry_date = m.get('expiry_date')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class CheckIdcardFourmetaResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        match: str = None,
        extern_info: str = None,
        residency: Residency = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # true:匹配成功 false：匹配失败
        self.match = match
        # 扩展信息，预留字段
        self.extern_info = extern_info
        # 证件及户籍状态
        self.residency = residency

    def validate(self):
        if self.residency:
            self.residency.validate()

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
        if self.match is not None:
            result['match'] = self.match
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        if self.residency is not None:
            result['residency'] = self.residency.to_map()
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('match') is not None:
            self.match = m.get('match')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        if m.get('residency') is not None:
            temp_model = Residency()
            self.residency = temp_model.from_map(m['residency'])
        return self


class QueryCarinfoDetailRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        vin: str = None,
        extern_param: str = None,
        outer_order_no: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # vin码
        self.vin = vin
        # 扩展信息，预留字段
        self.extern_param = extern_param
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no

    def validate(self):
        self.validate_required(self.vin, 'vin')
        self.validate_required(self.outer_order_no, 'outer_order_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.vin is not None:
            result['vin'] = self.vin
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('vin') is not None:
            self.vin = m.get('vin')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        return self


class QueryCarinfoDetailResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
        car_info: CarInfoDetail = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，为JSONObject。
        self.extern_info = extern_info
        # 车辆信息
        self.car_info = car_info

    def validate(self):
        if self.car_info:
            self.car_info.validate()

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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        if self.car_info is not None:
            result['car_info'] = self.car_info.to_map()
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        if m.get('car_info') is not None:
            temp_model = CarInfoDetail()
            self.car_info = temp_model.from_map(m['car_info'])
        return self


class QueryCarinfoBriefRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        vin: str = None,
        outer_order_no: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # extern_param
        self.vin = vin
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.vin, 'vin')
        self.validate_required(self.outer_order_no, 'outer_order_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.vin is not None:
            result['vin'] = self.vin
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('vin') is not None:
            self.vin = m.get('vin')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryCarinfoBriefResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
        car_info: CarInfoBrief = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，为JSONObject。
        self.extern_info = extern_info
        # 车辆信息
        self.car_info = car_info

    def validate(self):
        if self.car_info:
            self.car_info.validate()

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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        if self.car_info is not None:
            result['car_info'] = self.car_info.to_map()
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        if m.get('car_info') is not None:
            temp_model = CarInfoBrief()
            self.car_info = temp_model.from_map(m['car_info'])
        return self


class BindCutpaymentPreRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        encrypt_token: str = None,
        user_id: str = None,
        card_type: str = None,
        card_pro: str = None,
        card_no: str = None,
        id_card_type: str = None,
        cert_name: str = None,
        cert_no: str = None,
        mobile: str = None,
        security_code: str = None,
        valid_date: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # "0"（默认值）：不加密；
        # "6"：AES加密
        # 默认为"0"
        self.encrypt_type = encrypt_type
        # 加密密钥
        self.encrypt_token = encrypt_token
        # 用户id
        self.user_id = user_id
        # 银行卡类型
        # 0：借记卡
        # 1：信用卡
        self.card_type = card_type
        # 银行卡属性
        # 0私人，1公司。不填时，默认为私人0
        self.card_pro = card_pro
        # 银行卡卡号
        self.card_no = card_no
        # 证件类型
        # 0：身份证
        # 1：港澳居民居住证
        # 2：台湾居民居住证
        # 3：外国人永久居住证
        self.id_card_type = id_card_type
        # 持卡人姓名
        self.cert_name = cert_name
        # 证件号
        self.cert_no = cert_no
        # 手机号
        self.mobile = mobile
        # 银行卡安全码
        self.security_code = security_code
        # 银行卡有期（格式为：YYMM）
        self.valid_date = valid_date

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.user_id, 'user_id')
        self.validate_required(self.card_type, 'card_type')
        self.validate_required(self.card_no, 'card_no')
        self.validate_required(self.id_card_type, 'id_card_type')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.mobile, 'mobile')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.encrypt_token is not None:
            result['encrypt_token'] = self.encrypt_token
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.card_type is not None:
            result['card_type'] = self.card_type
        if self.card_pro is not None:
            result['card_pro'] = self.card_pro
        if self.card_no is not None:
            result['card_no'] = self.card_no
        if self.id_card_type is not None:
            result['id_card_type'] = self.id_card_type
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.security_code is not None:
            result['security_code'] = self.security_code
        if self.valid_date is not None:
            result['valid_date'] = self.valid_date
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('encrypt_token') is not None:
            self.encrypt_token = m.get('encrypt_token')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('card_type') is not None:
            self.card_type = m.get('card_type')
        if m.get('card_pro') is not None:
            self.card_pro = m.get('card_pro')
        if m.get('card_no') is not None:
            self.card_no = m.get('card_no')
        if m.get('id_card_type') is not None:
            self.id_card_type = m.get('id_card_type')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('security_code') is not None:
            self.security_code = m.get('security_code')
        if m.get('valid_date') is not None:
            self.valid_date = m.get('valid_date')
        return self


class BindCutpaymentPreResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        pre_bind_sn: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 预签约唯一码
        self.pre_bind_sn = pre_bind_sn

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
        if self.pre_bind_sn is not None:
            result['pre_bind_sn'] = self.pre_bind_sn
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('pre_bind_sn') is not None:
            self.pre_bind_sn = m.get('pre_bind_sn')
        return self


class BindCutpaymentSignRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        encrypt_token: str = None,
        user_id: str = None,
        pre_bind_sn: str = None,
        sms_code: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # "0"（默认值）：不加密；
        # "6"：AES加密
        # 默认为"0"
        self.encrypt_type = encrypt_type
        # 加密密钥
        self.encrypt_token = encrypt_token
        # 用户id
        self.user_id = user_id
        # 预签约返回的预签约唯一码
        self.pre_bind_sn = pre_bind_sn
        # 签约短信验证码
        self.sms_code = sms_code

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.user_id, 'user_id')
        self.validate_required(self.pre_bind_sn, 'pre_bind_sn')
        self.validate_required(self.sms_code, 'sms_code')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.encrypt_token is not None:
            result['encrypt_token'] = self.encrypt_token
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.pre_bind_sn is not None:
            result['pre_bind_sn'] = self.pre_bind_sn
        if self.sms_code is not None:
            result['sms_code'] = self.sms_code
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('encrypt_token') is not None:
            self.encrypt_token = m.get('encrypt_token')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('pre_bind_sn') is not None:
            self.pre_bind_sn = m.get('pre_bind_sn')
        if m.get('sms_code') is not None:
            self.sms_code = m.get('sms_code')
        return self


class BindCutpaymentSignResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        protocol_no: str = None,
        sign_bind_sn: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 签约协议号
        self.protocol_no = protocol_no
        # 签约流水号
        self.sign_bind_sn = sign_bind_sn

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
        if self.protocol_no is not None:
            result['protocol_no'] = self.protocol_no
        if self.sign_bind_sn is not None:
            result['sign_bind_sn'] = self.sign_bind_sn
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('protocol_no') is not None:
            self.protocol_no = m.get('protocol_no')
        if m.get('sign_bind_sn') is not None:
            self.sign_bind_sn = m.get('sign_bind_sn')
        return self


class UnbindCutpaymentSignRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        encrypt_token: str = None,
        user_id: str = None,
        protocol_no: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # "0"（默认值）：不加密；
        # "6"：AES加密
        # 默认为"0"
        self.encrypt_type = encrypt_type
        # 加密密钥
        self.encrypt_token = encrypt_token
        # 用户在商户平台唯一ID
        self.user_id = user_id
        # 签约协议号
        self.protocol_no = protocol_no

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.user_id, 'user_id')
        self.validate_required(self.protocol_no, 'protocol_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.encrypt_token is not None:
            result['encrypt_token'] = self.encrypt_token
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.protocol_no is not None:
            result['protocol_no'] = self.protocol_no
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('encrypt_token') is not None:
            self.encrypt_token = m.get('encrypt_token')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('protocol_no') is not None:
            self.protocol_no = m.get('protocol_no')
        return self


class UnbindCutpaymentSignResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        unbind_sn: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 解绑流水号
        self.unbind_sn = unbind_sn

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
        if self.unbind_sn is not None:
            result['unbind_sn'] = self.unbind_sn
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('unbind_sn') is not None:
            self.unbind_sn = m.get('unbind_sn')
        return self


class QueryCutpaymentBindRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        encrypt_token: str = None,
        user_id: str = None,
        card_no: str = None,
        sign_bind_sn: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # "0"（默认值）：不加密；
        # "6"：AES加密
        # 默认为"0"
        self.encrypt_type = encrypt_type
        # 加密密钥
        self.encrypt_token = encrypt_token
        # 用户id
        self.user_id = user_id
        # 银行卡卡号
        self.card_no = card_no
        # 签约流水号
        self.sign_bind_sn = sign_bind_sn

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.user_id, 'user_id')
        self.validate_required(self.card_no, 'card_no')
        self.validate_required(self.sign_bind_sn, 'sign_bind_sn')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.encrypt_token is not None:
            result['encrypt_token'] = self.encrypt_token
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.card_no is not None:
            result['card_no'] = self.card_no
        if self.sign_bind_sn is not None:
            result['sign_bind_sn'] = self.sign_bind_sn
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('encrypt_token') is not None:
            self.encrypt_token = m.get('encrypt_token')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('card_no') is not None:
            self.card_no = m.get('card_no')
        if m.get('sign_bind_sn') is not None:
            self.sign_bind_sn = m.get('sign_bind_sn')
        return self


class QueryCutpaymentBindResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        protocol_no: str = None,
        bank_code: str = None,
        bank_card: str = None,
        user_id: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 签约协议号
        self.protocol_no = protocol_no
        # 银行编码
        self.bank_code = bank_code
        # 银行卡号
        self.bank_card = bank_card
        # 用户id
        self.user_id = user_id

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
        if self.protocol_no is not None:
            result['protocol_no'] = self.protocol_no
        if self.bank_code is not None:
            result['bank_code'] = self.bank_code
        if self.bank_card is not None:
            result['bank_card'] = self.bank_card
        if self.user_id is not None:
            result['user_id'] = self.user_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('protocol_no') is not None:
            self.protocol_no = m.get('protocol_no')
        if m.get('bank_code') is not None:
            self.bank_code = m.get('bank_code')
        if m.get('bank_card') is not None:
            self.bank_card = m.get('bank_card')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        return self


class ApplyCutpaymentPaymentRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        encrypt_token: str = None,
        trans_id: str = None,
        protocol_no: str = None,
        card_no: str = None,
        cert_name: str = None,
        txn_amt: str = None,
        user_id: str = None,
        security_code: str = None,
        valid_date: str = None,
        share_info: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # "0"（默认值）：不加密；
        # "6"：AES加密
        # 默认为"0"
        self.encrypt_type = encrypt_type
        # 加密密钥
        self.encrypt_token = encrypt_token
        # 支付订单id
        self.trans_id = trans_id
        # 签约协议号
        self.protocol_no = protocol_no
        # 银行卡卡号
        self.card_no = card_no
        # 用户姓名
        self.cert_name = cert_name
        # 交易金额，整数，单位:分
        self.txn_amt = txn_amt
        # 用户id
        self.user_id = user_id
        # 安全码
        self.security_code = security_code
        # 有效期
        self.valid_date = valid_date
        # 分账信息
        self.share_info = share_info

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.trans_id, 'trans_id')
        self.validate_required(self.protocol_no, 'protocol_no')
        self.validate_required(self.card_no, 'card_no')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.txn_amt, 'txn_amt')
        self.validate_required(self.user_id, 'user_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.encrypt_token is not None:
            result['encrypt_token'] = self.encrypt_token
        if self.trans_id is not None:
            result['trans_id'] = self.trans_id
        if self.protocol_no is not None:
            result['protocol_no'] = self.protocol_no
        if self.card_no is not None:
            result['card_no'] = self.card_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.txn_amt is not None:
            result['txn_amt'] = self.txn_amt
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.security_code is not None:
            result['security_code'] = self.security_code
        if self.valid_date is not None:
            result['valid_date'] = self.valid_date
        if self.share_info is not None:
            result['share_info'] = self.share_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('encrypt_token') is not None:
            self.encrypt_token = m.get('encrypt_token')
        if m.get('trans_id') is not None:
            self.trans_id = m.get('trans_id')
        if m.get('protocol_no') is not None:
            self.protocol_no = m.get('protocol_no')
        if m.get('card_no') is not None:
            self.card_no = m.get('card_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('txn_amt') is not None:
            self.txn_amt = m.get('txn_amt')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('security_code') is not None:
            self.security_code = m.get('security_code')
        if m.get('valid_date') is not None:
            self.valid_date = m.get('valid_date')
        if m.get('share_info') is not None:
            self.share_info = m.get('share_info')
        return self


class ApplyCutpaymentPaymentResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        succ_amt: str = None,
        succ_time: str = None,
        order_id: str = None,
        trans_id: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 成功金额,整数，单位:分
        self.succ_amt = succ_amt
        # 支付成功时间，yyyy-MM-dd HH:mm:ss
        self.succ_time = succ_time
        # 平台订单号
        self.order_id = order_id
        # 商户订单号
        self.trans_id = trans_id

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
        if self.succ_amt is not None:
            result['succ_amt'] = self.succ_amt
        if self.succ_time is not None:
            result['succ_time'] = self.succ_time
        if self.order_id is not None:
            result['order_id'] = self.order_id
        if self.trans_id is not None:
            result['trans_id'] = self.trans_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('succ_amt') is not None:
            self.succ_amt = m.get('succ_amt')
        if m.get('succ_time') is not None:
            self.succ_time = m.get('succ_time')
        if m.get('order_id') is not None:
            self.order_id = m.get('order_id')
        if m.get('trans_id') is not None:
            self.trans_id = m.get('trans_id')
        return self


class QueryCutpaymentPaymentRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        encrypt_token: str = None,
        protocol_no: str = None,
        trans_id: str = None,
        orig_trade_date: str = None,
        user_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # "0"（默认值）：不加密；
        # "6"：AES加密
        # 默认为"0"
        self.encrypt_type = encrypt_type
        # 加密密钥
        self.encrypt_token = encrypt_token
        # 签约协议号
        self.protocol_no = protocol_no
        # 支付交易商户订单号
        self.trans_id = trans_id
        # 交易日期yyyy-MM-dd HH:mm:ss
        self.orig_trade_date = orig_trade_date
        # 用户id
        self.user_id = user_id

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.protocol_no, 'protocol_no')
        self.validate_required(self.trans_id, 'trans_id')
        self.validate_required(self.orig_trade_date, 'orig_trade_date')
        self.validate_required(self.user_id, 'user_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.encrypt_token is not None:
            result['encrypt_token'] = self.encrypt_token
        if self.protocol_no is not None:
            result['protocol_no'] = self.protocol_no
        if self.trans_id is not None:
            result['trans_id'] = self.trans_id
        if self.orig_trade_date is not None:
            result['orig_trade_date'] = self.orig_trade_date
        if self.user_id is not None:
            result['user_id'] = self.user_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('encrypt_token') is not None:
            self.encrypt_token = m.get('encrypt_token')
        if m.get('protocol_no') is not None:
            self.protocol_no = m.get('protocol_no')
        if m.get('trans_id') is not None:
            self.trans_id = m.get('trans_id')
        if m.get('orig_trade_date') is not None:
            self.orig_trade_date = m.get('orig_trade_date')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        return self


class QueryCutpaymentPaymentResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        succ_amt: str = None,
        succ_time: str = None,
        order_id: str = None,
        trans_id: str = None,
        order_state: str = None,
        share_state: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 成功金额，整数，单位:分
        self.succ_amt = succ_amt
        # 支付成功时间，yyyy-MM-dd HH:mm:ss
        self.succ_time = succ_time
        # 平台订单号
        self.order_id = order_id
        # 商户订单号
        self.trans_id = trans_id
        # 订单状态
        self.order_state = order_state
        # 分账状态
        self.share_state = share_state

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
        if self.succ_amt is not None:
            result['succ_amt'] = self.succ_amt
        if self.succ_time is not None:
            result['succ_time'] = self.succ_time
        if self.order_id is not None:
            result['order_id'] = self.order_id
        if self.trans_id is not None:
            result['trans_id'] = self.trans_id
        if self.order_state is not None:
            result['order_state'] = self.order_state
        if self.share_state is not None:
            result['share_state'] = self.share_state
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('succ_amt') is not None:
            self.succ_amt = m.get('succ_amt')
        if m.get('succ_time') is not None:
            self.succ_time = m.get('succ_time')
        if m.get('order_id') is not None:
            self.order_id = m.get('order_id')
        if m.get('trans_id') is not None:
            self.trans_id = m.get('trans_id')
        if m.get('order_state') is not None:
            self.order_state = m.get('order_state')
        if m.get('share_state') is not None:
            self.share_state = m.get('share_state')
        return self


class ApplyCutpaymentRefundRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        encrypt_token: str = None,
        payment_trans_id: str = None,
        protocol_no: str = None,
        refund_trans_id: str = None,
        user_id: str = None,
        refund_serial_no: str = None,
        refund_reason: str = None,
        refund_amt: str = None,
        share_refund_info: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # "0"（默认值）：不加密；
        # "6"：AES加密
        # 默认为"0"
        self.encrypt_type = encrypt_type
        # 加密密钥
        self.encrypt_token = encrypt_token
        # 原支付商户订单号
        self.payment_trans_id = payment_trans_id
        # 签约协议号
        self.protocol_no = protocol_no
        # 退款商户订单号
        self.refund_trans_id = refund_trans_id
        # 用户id
        self.user_id = user_id
        # 退款商户流水号
        self.refund_serial_no = refund_serial_no
        # 退款原因
        self.refund_reason = refund_reason
        # 退款金额，整数，单位:分
        self.refund_amt = refund_amt
        # 分账退款信息
        self.share_refund_info = share_refund_info

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.payment_trans_id, 'payment_trans_id')
        self.validate_required(self.protocol_no, 'protocol_no')
        self.validate_required(self.refund_trans_id, 'refund_trans_id')
        self.validate_required(self.user_id, 'user_id')
        self.validate_required(self.refund_serial_no, 'refund_serial_no')
        self.validate_required(self.refund_reason, 'refund_reason')
        self.validate_required(self.refund_amt, 'refund_amt')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.encrypt_token is not None:
            result['encrypt_token'] = self.encrypt_token
        if self.payment_trans_id is not None:
            result['payment_trans_id'] = self.payment_trans_id
        if self.protocol_no is not None:
            result['protocol_no'] = self.protocol_no
        if self.refund_trans_id is not None:
            result['refund_trans_id'] = self.refund_trans_id
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.refund_serial_no is not None:
            result['refund_serial_no'] = self.refund_serial_no
        if self.refund_reason is not None:
            result['refund_reason'] = self.refund_reason
        if self.refund_amt is not None:
            result['refund_amt'] = self.refund_amt
        if self.share_refund_info is not None:
            result['share_refund_info'] = self.share_refund_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('encrypt_token') is not None:
            self.encrypt_token = m.get('encrypt_token')
        if m.get('payment_trans_id') is not None:
            self.payment_trans_id = m.get('payment_trans_id')
        if m.get('protocol_no') is not None:
            self.protocol_no = m.get('protocol_no')
        if m.get('refund_trans_id') is not None:
            self.refund_trans_id = m.get('refund_trans_id')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('refund_serial_no') is not None:
            self.refund_serial_no = m.get('refund_serial_no')
        if m.get('refund_reason') is not None:
            self.refund_reason = m.get('refund_reason')
        if m.get('refund_amt') is not None:
            self.refund_amt = m.get('refund_amt')
        if m.get('share_refund_info') is not None:
            self.share_refund_info = m.get('share_refund_info')
        return self


class ApplyCutpaymentRefundResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        refund_trans_id: str = None,
        refund_serial_no: str = None,
        refund_amt: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 退款商户订单号
        self.refund_trans_id = refund_trans_id
        # 退款商户流水号
        self.refund_serial_no = refund_serial_no
        # 退款金额，单位：分 整数
        self.refund_amt = refund_amt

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
        if self.refund_trans_id is not None:
            result['refund_trans_id'] = self.refund_trans_id
        if self.refund_serial_no is not None:
            result['refund_serial_no'] = self.refund_serial_no
        if self.refund_amt is not None:
            result['refund_amt'] = self.refund_amt
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('refund_trans_id') is not None:
            self.refund_trans_id = m.get('refund_trans_id')
        if m.get('refund_serial_no') is not None:
            self.refund_serial_no = m.get('refund_serial_no')
        if m.get('refund_amt') is not None:
            self.refund_amt = m.get('refund_amt')
        return self


class QueryCutpaymentRefundRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        encrypt_token: str = None,
        user_id: str = None,
        protocol_no: str = None,
        refund_trans_id: str = None,
        refund_serial_no: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # "0"（默认值）：不加密；
        # "6"：AES加密
        # 默认为"0"
        self.encrypt_type = encrypt_type
        # 加密密钥
        self.encrypt_token = encrypt_token
        # 用户id
        self.user_id = user_id
        # 签约协议号
        self.protocol_no = protocol_no
        # 退款商户订单号
        self.refund_trans_id = refund_trans_id
        # 退款商户流水号
        self.refund_serial_no = refund_serial_no

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.user_id, 'user_id')
        self.validate_required(self.protocol_no, 'protocol_no')
        self.validate_required(self.refund_trans_id, 'refund_trans_id')
        self.validate_required(self.refund_serial_no, 'refund_serial_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.encrypt_token is not None:
            result['encrypt_token'] = self.encrypt_token
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.protocol_no is not None:
            result['protocol_no'] = self.protocol_no
        if self.refund_trans_id is not None:
            result['refund_trans_id'] = self.refund_trans_id
        if self.refund_serial_no is not None:
            result['refund_serial_no'] = self.refund_serial_no
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('encrypt_token') is not None:
            self.encrypt_token = m.get('encrypt_token')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('protocol_no') is not None:
            self.protocol_no = m.get('protocol_no')
        if m.get('refund_trans_id') is not None:
            self.refund_trans_id = m.get('refund_trans_id')
        if m.get('refund_serial_no') is not None:
            self.refund_serial_no = m.get('refund_serial_no')
        return self


class QueryCutpaymentRefundResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        refund_amt: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 成功退款金额,整数，单位:分
        self.refund_amt = refund_amt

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
        if self.refund_amt is not None:
            result['refund_amt'] = self.refund_amt
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('refund_amt') is not None:
            self.refund_amt = m.get('refund_amt')
        return self


class QueryCutpaymentStatementRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        settle_date: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 对账单日期,格式：yyyy-mm-dd
        # 使用入参加密模式加密
        self.settle_date = settle_date

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.settle_date, 'settle_date')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.settle_date is not None:
            result['settle_date'] = self.settle_date
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('settle_date') is not None:
            self.settle_date = m.get('settle_date')
        return self


class QueryCutpaymentStatementResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        file_url: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 对账单临时下载，转成txt输出格式，1个小时有效期
        self.file_url = file_url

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
        if self.file_url is not None:
            result['file_url'] = self.file_url
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('file_url') is not None:
            self.file_url = m.get('file_url')
        return self


class ExecFaceThreemetaRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        cert_name: str = None,
        cert_no: str = None,
        outer_order_no: str = None,
        file_type: str = None,
        facial_picture_auth: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 真实姓名
        self.cert_name = cert_name
        # 证件号码
        self.cert_no = cert_no
        # 商户请求的唯一标识。
        # 值为 32 位长度的字母数字组合。其中，前面几位字符是商户自定义的简称，中间几位可以使用一段时间，后段可以使用一个随机或递增序列。该值也可以使用 UUID。
        self.outer_order_no = outer_order_no
        # 固定值,BASE64
        self.file_type = file_type
        # 待比对的图像，BASE64 格式
        self.facial_picture_auth = facial_picture_auth

    def validate(self):
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.file_type, 'file_type')
        self.validate_required(self.facial_picture_auth, 'facial_picture_auth')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.file_type is not None:
            result['file_type'] = self.file_type
        if self.facial_picture_auth is not None:
            result['facial_picture_auth'] = self.facial_picture_auth
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('file_type') is not None:
            self.file_type = m.get('file_type')
        if m.get('facial_picture_auth') is not None:
            self.facial_picture_auth = m.get('facial_picture_auth')
        return self


class ExecFaceThreemetaResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        score: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 比对分
        self.score = score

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
        if self.score is not None:
            result['score'] = self.score
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('score') is not None:
            self.score = m.get('score')
        return self


class QueryCarinfoUltimateRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        req_enc_type: str = None,
        mobile: str = None,
        extern_info: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # NONE：不加密；
        # MD5：手机号码字段以MD5加密后的字符串传输
        self.req_enc_type = req_enc_type
        # 手机号支持明文和 MD5
        self.mobile = mobile
        # 扩展信息，预留字段
        # 
        self.extern_info = extern_info

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.mobile, 'mobile')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.req_enc_type is not None:
            result['req_enc_type'] = self.req_enc_type
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('req_enc_type') is not None:
            self.req_enc_type = m.get('req_enc_type')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryCarinfoUltimateResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
        amont: str = None,
        car_infos: List[CarInfo] = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，为JSONObject。
        # 
        self.extern_info = extern_info
        # 用户名下车辆数量，格式：1，2，3...
        self.amont = amont
        # 车辆信息
        self.car_infos = car_infos

    def validate(self):
        if self.car_infos:
            for k in self.car_infos:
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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        if self.amont is not None:
            result['amont'] = self.amont
        result['car_infos'] = []
        if self.car_infos is not None:
            for k in self.car_infos:
                result['car_infos'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        if m.get('amont') is not None:
            self.amont = m.get('amont')
        self.car_infos = []
        if m.get('car_infos') is not None:
            for k in m.get('car_infos'):
                temp_model = CarInfo()
                self.car_infos.append(temp_model.from_map(k))
        return self


class QueryCarinfoPlusRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        req_enc_type: str = None,
        cert_no: str = None,
        extern_info: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # NONE：不加密；
        # MD5：手机号码字段以MD5加密后的字符串传输
        self.req_enc_type = req_enc_type
        # 身份证号
        self.cert_no = cert_no
        # 扩展信息，预留字段
        # 
        self.extern_info = extern_info

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.cert_no, 'cert_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.req_enc_type is not None:
            result['req_enc_type'] = self.req_enc_type
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('req_enc_type') is not None:
            self.req_enc_type = m.get('req_enc_type')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryCarinfoPlusResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
        amont: str = None,
        car_infos: List[CarInfoPlus] = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，为JSONObject。
        # 
        self.extern_info = extern_info
        # 用户名下车辆数量，格式：1，2，3...
        self.amont = amont
        # 车辆信息
        self.car_infos = car_infos

    def validate(self):
        if self.car_infos:
            for k in self.car_infos:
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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        if self.amont is not None:
            result['amont'] = self.amont
        result['car_infos'] = []
        if self.car_infos is not None:
            for k in self.car_infos:
                result['car_infos'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        if m.get('amont') is not None:
            self.amont = m.get('amont')
        self.car_infos = []
        if m.get('car_infos') is not None:
            for k in m.get('car_infos'):
                temp_model = CarInfoPlus()
                self.car_infos.append(temp_model.from_map(k))
        return self


class OpenCutpaymentsubAccountRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        login_no: str = None,
        email: str = None,
        self_employed: bool = None,
        license_name: str = None,
        license_no: str = None,
        cert_name: str = None,
        cert_no: str = None,
        mobile: str = None,
        industry_id: str = None,
        bank_card: str = None,
        bank_name: str = None,
        bank_province: str = None,
        bank_city: str = None,
        bank_branch_name: str = None,
        card_user_name: str = None,
        first_level_memberid: str = None,
        first_level_terminalid: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 登录号，商户自定义，要求全局唯一，长度11位以上
        self.login_no = login_no
        # 邮箱
        self.email = email
        # 是否个体户企业为 false个体户为 true
        self.self_employed = self_employed
        # 商户名称（营业执照上的名称）
        self.license_name = license_name
        # 营业执照号
        self.license_no = license_no
        # 法人姓名
        self.cert_name = cert_name
        # 法人身份证号
        self.cert_no = cert_no
        # 法人手机号
        self.mobile = mobile
        # 公司所属行业
        self.industry_id = industry_id
        # 银行卡号
        self.bank_card = bank_card
        # 银行名称
        self.bank_name = bank_name
        # 开户行省份
        self.bank_province = bank_province
        # 开户行城市
        self.bank_city = bank_city
        # 开户支行名称
        self.bank_branch_name = bank_branch_name
        # 持卡人姓名
        # 当开个体户且绑定对私卡时需传此字段,否则默认绑定对公卡
        self.card_user_name = card_user_name
        # 一级商户商户号
        self.first_level_memberid = first_level_memberid
        # 一级商户终端号
        self.first_level_terminalid = first_level_terminalid
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.login_no, 'login_no')
        self.validate_required(self.email, 'email')
        self.validate_required(self.self_employed, 'self_employed')
        self.validate_required(self.license_name, 'license_name')
        self.validate_required(self.license_no, 'license_no')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.mobile, 'mobile')
        self.validate_required(self.industry_id, 'industry_id')
        self.validate_required(self.bank_card, 'bank_card')
        self.validate_required(self.bank_name, 'bank_name')
        self.validate_required(self.bank_province, 'bank_province')
        self.validate_required(self.bank_city, 'bank_city')
        self.validate_required(self.bank_branch_name, 'bank_branch_name')
        self.validate_required(self.first_level_memberid, 'first_level_memberid')
        self.validate_required(self.first_level_terminalid, 'first_level_terminalid')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.login_no is not None:
            result['login_no'] = self.login_no
        if self.email is not None:
            result['email'] = self.email
        if self.self_employed is not None:
            result['self_employed'] = self.self_employed
        if self.license_name is not None:
            result['license_name'] = self.license_name
        if self.license_no is not None:
            result['license_no'] = self.license_no
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.industry_id is not None:
            result['industry_id'] = self.industry_id
        if self.bank_card is not None:
            result['bank_card'] = self.bank_card
        if self.bank_name is not None:
            result['bank_name'] = self.bank_name
        if self.bank_province is not None:
            result['bank_province'] = self.bank_province
        if self.bank_city is not None:
            result['bank_city'] = self.bank_city
        if self.bank_branch_name is not None:
            result['bank_branch_name'] = self.bank_branch_name
        if self.card_user_name is not None:
            result['card_user_name'] = self.card_user_name
        if self.first_level_memberid is not None:
            result['first_level_memberid'] = self.first_level_memberid
        if self.first_level_terminalid is not None:
            result['first_level_terminalid'] = self.first_level_terminalid
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('login_no') is not None:
            self.login_no = m.get('login_no')
        if m.get('email') is not None:
            self.email = m.get('email')
        if m.get('self_employed') is not None:
            self.self_employed = m.get('self_employed')
        if m.get('license_name') is not None:
            self.license_name = m.get('license_name')
        if m.get('license_no') is not None:
            self.license_no = m.get('license_no')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('industry_id') is not None:
            self.industry_id = m.get('industry_id')
        if m.get('bank_card') is not None:
            self.bank_card = m.get('bank_card')
        if m.get('bank_name') is not None:
            self.bank_name = m.get('bank_name')
        if m.get('bank_province') is not None:
            self.bank_province = m.get('bank_province')
        if m.get('bank_city') is not None:
            self.bank_city = m.get('bank_city')
        if m.get('bank_branch_name') is not None:
            self.bank_branch_name = m.get('bank_branch_name')
        if m.get('card_user_name') is not None:
            self.card_user_name = m.get('card_user_name')
        if m.get('first_level_memberid') is not None:
            self.first_level_memberid = m.get('first_level_memberid')
        if m.get('first_level_terminalid') is not None:
            self.first_level_terminalid = m.get('first_level_terminalid')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class OpenCutpaymentsubAccountResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryCutpaymentsubAccountRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        login_no: str = None,
        first_level_memberid: str = None,
        first_level_terminalid: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 登录号
        self.login_no = login_no
        # 一级商户商户号
        self.first_level_memberid = first_level_memberid
        # 一级商户终端号
        self.first_level_terminalid = first_level_terminalid
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.login_no, 'login_no')
        self.validate_required(self.first_level_memberid, 'first_level_memberid')
        self.validate_required(self.first_level_terminalid, 'first_level_terminalid')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.login_no is not None:
            result['login_no'] = self.login_no
        if self.first_level_memberid is not None:
            result['first_level_memberid'] = self.first_level_memberid
        if self.first_level_terminalid is not None:
            result['first_level_terminalid'] = self.first_level_terminalid
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('login_no') is not None:
            self.login_no = m.get('login_no')
        if m.get('first_level_memberid') is not None:
            self.first_level_memberid = m.get('first_level_memberid')
        if m.get('first_level_terminalid') is not None:
            self.first_level_terminalid = m.get('first_level_terminalid')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryCutpaymentsubAccountResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        contract_no: str = None,
        contract_name: str = None,
        customer_name: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 二级商户号
        self.contract_no = contract_no
        # 二级商户客户账户名
        self.contract_name = contract_name
        # 二级商户客户名
        self.customer_name = customer_name
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.contract_no is not None:
            result['contract_no'] = self.contract_no
        if self.contract_name is not None:
            result['contract_name'] = self.contract_name
        if self.customer_name is not None:
            result['customer_name'] = self.customer_name
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('contract_no') is not None:
            self.contract_no = m.get('contract_no')
        if m.get('contract_name') is not None:
            self.contract_name = m.get('contract_name')
        if m.get('customer_name') is not None:
            self.customer_name = m.get('customer_name')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class TransferCutpaymentsubRevenueRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        order_no: str = None,
        order_type: str = None,
        deal_amount: str = None,
        contract_no: str = None,
        trans_amount: str = None,
        first_level_memberid: str = None,
        first_level_terminalid: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 商户订单号需要唯一，方便定位到每一笔订单
        self.order_no = order_no
        # 01:加值；02:减值；
        self.order_type = order_type
        # 分账总金额，单位：元，整数部分最长10位数，保留两位小数
        self.deal_amount = deal_amount
        # 二级商户账户号
        self.contract_no = contract_no
        # 金额，单位：元，整数部分最长10位数，保留两位小数
        self.trans_amount = trans_amount
        # 一级商户商户号
        self.first_level_memberid = first_level_memberid
        # 一级商户终端号
        self.first_level_terminalid = first_level_terminalid
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.order_no, 'order_no')
        self.validate_required(self.order_type, 'order_type')
        self.validate_required(self.deal_amount, 'deal_amount')
        self.validate_required(self.contract_no, 'contract_no')
        self.validate_required(self.trans_amount, 'trans_amount')
        self.validate_required(self.first_level_memberid, 'first_level_memberid')
        self.validate_required(self.first_level_terminalid, 'first_level_terminalid')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.order_no is not None:
            result['order_no'] = self.order_no
        if self.order_type is not None:
            result['order_type'] = self.order_type
        if self.deal_amount is not None:
            result['deal_amount'] = self.deal_amount
        if self.contract_no is not None:
            result['contract_no'] = self.contract_no
        if self.trans_amount is not None:
            result['trans_amount'] = self.trans_amount
        if self.first_level_memberid is not None:
            result['first_level_memberid'] = self.first_level_memberid
        if self.first_level_terminalid is not None:
            result['first_level_terminalid'] = self.first_level_terminalid
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('order_no') is not None:
            self.order_no = m.get('order_no')
        if m.get('order_type') is not None:
            self.order_type = m.get('order_type')
        if m.get('deal_amount') is not None:
            self.deal_amount = m.get('deal_amount')
        if m.get('contract_no') is not None:
            self.contract_no = m.get('contract_no')
        if m.get('trans_amount') is not None:
            self.trans_amount = m.get('trans_amount')
        if m.get('first_level_memberid') is not None:
            self.first_level_memberid = m.get('first_level_memberid')
        if m.get('first_level_terminalid') is not None:
            self.first_level_terminalid = m.get('first_level_terminalid')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class TransferCutpaymentsubRevenueResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryCutpaymentsubRevenueRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        order_no: str = None,
        order_type: str = None,
        first_level_memberid: str = None,
        first_level_terminalid: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 商户订单号需要唯一，方便定位到每一笔订单
        self.order_no = order_no
        # 01:加值；02:减值
        self.order_type = order_type
        # 一级商户商户号
        self.first_level_memberid = first_level_memberid
        # 一级商户终端号
        self.first_level_terminalid = first_level_terminalid
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.order_no, 'order_no')
        self.validate_required(self.order_type, 'order_type')
        self.validate_required(self.first_level_memberid, 'first_level_memberid')
        self.validate_required(self.first_level_terminalid, 'first_level_terminalid')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.order_no is not None:
            result['order_no'] = self.order_no
        if self.order_type is not None:
            result['order_type'] = self.order_type
        if self.first_level_memberid is not None:
            result['first_level_memberid'] = self.first_level_memberid
        if self.first_level_terminalid is not None:
            result['first_level_terminalid'] = self.first_level_terminalid
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('order_no') is not None:
            self.order_no = m.get('order_no')
        if m.get('order_type') is not None:
            self.order_type = m.get('order_type')
        if m.get('first_level_memberid') is not None:
            self.first_level_memberid = m.get('first_level_memberid')
        if m.get('first_level_terminalid') is not None:
            self.first_level_terminalid = m.get('first_level_terminalid')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryCutpaymentsubRevenueResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class CaptureCutpaymentsubWithdrawalRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        withdraw_order_id: str = None,
        contract_no: str = None,
        deal_amount: str = None,
        first_level_memberid: str = None,
        first_level_terminalid: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 提现的订单号，商户订单号需要唯一，方便定位到每一笔订单
        self.withdraw_order_id = withdraw_order_id
        # 二级商户账户号
        self.contract_no = contract_no
        # 提现金额，单位：元，整数部分最长10位数，保留两位小数
        self.deal_amount = deal_amount
        # 一级商户商户号
        self.first_level_memberid = first_level_memberid
        # 一级商户终端号
        self.first_level_terminalid = first_level_terminalid
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.withdraw_order_id, 'withdraw_order_id')
        self.validate_required(self.contract_no, 'contract_no')
        self.validate_required(self.deal_amount, 'deal_amount')
        self.validate_required(self.first_level_memberid, 'first_level_memberid')
        self.validate_required(self.first_level_terminalid, 'first_level_terminalid')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.withdraw_order_id is not None:
            result['withdraw_order_id'] = self.withdraw_order_id
        if self.contract_no is not None:
            result['contract_no'] = self.contract_no
        if self.deal_amount is not None:
            result['deal_amount'] = self.deal_amount
        if self.first_level_memberid is not None:
            result['first_level_memberid'] = self.first_level_memberid
        if self.first_level_terminalid is not None:
            result['first_level_terminalid'] = self.first_level_terminalid
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('withdraw_order_id') is not None:
            self.withdraw_order_id = m.get('withdraw_order_id')
        if m.get('contract_no') is not None:
            self.contract_no = m.get('contract_no')
        if m.get('deal_amount') is not None:
            self.deal_amount = m.get('deal_amount')
        if m.get('first_level_memberid') is not None:
            self.first_level_memberid = m.get('first_level_memberid')
        if m.get('first_level_terminalid') is not None:
            self.first_level_terminalid = m.get('first_level_terminalid')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class CaptureCutpaymentsubWithdrawalResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryCutpaymentsubWithdrawalRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        withdraw_order_id: str = None,
        time: str = None,
        first_level_memberid: str = None,
        first_level_terminalid: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 原商户流水号
        self.withdraw_order_id = withdraw_order_id
        # 交易时间 yyyy-MM-dd，原交易日期
        self.time = time
        # 一级商户商户号
        self.first_level_memberid = first_level_memberid
        # 一级商户终端号
        self.first_level_terminalid = first_level_terminalid
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.withdraw_order_id, 'withdraw_order_id')
        self.validate_required(self.time, 'time')
        self.validate_required(self.first_level_memberid, 'first_level_memberid')
        self.validate_required(self.first_level_terminalid, 'first_level_terminalid')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.withdraw_order_id is not None:
            result['withdraw_order_id'] = self.withdraw_order_id
        if self.time is not None:
            result['time'] = self.time
        if self.first_level_memberid is not None:
            result['first_level_memberid'] = self.first_level_memberid
        if self.first_level_terminalid is not None:
            result['first_level_terminalid'] = self.first_level_terminalid
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('withdraw_order_id') is not None:
            self.withdraw_order_id = m.get('withdraw_order_id')
        if m.get('time') is not None:
            self.time = m.get('time')
        if m.get('first_level_memberid') is not None:
            self.first_level_memberid = m.get('first_level_memberid')
        if m.get('first_level_terminalid') is not None:
            self.first_level_terminalid = m.get('first_level_terminalid')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryCutpaymentsubWithdrawalResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryCutpaymentsubBalanceRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        contract_no: str = None,
        first_level_memberid: str = None,
        first_level_terminalid: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 二级商户账户号
        self.contract_no = contract_no
        # 一级商户商户号
        self.first_level_memberid = first_level_memberid
        # 一级商户终端号
        self.first_level_terminalid = first_level_terminalid

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.contract_no, 'contract_no')
        self.validate_required(self.first_level_memberid, 'first_level_memberid')
        self.validate_required(self.first_level_terminalid, 'first_level_terminalid')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.contract_no is not None:
            result['contract_no'] = self.contract_no
        if self.first_level_memberid is not None:
            result['first_level_memberid'] = self.first_level_memberid
        if self.first_level_terminalid is not None:
            result['first_level_terminalid'] = self.first_level_terminalid
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('contract_no') is not None:
            self.contract_no = m.get('contract_no')
        if m.get('first_level_memberid') is not None:
            self.first_level_memberid = m.get('first_level_memberid')
        if m.get('first_level_terminalid') is not None:
            self.first_level_terminalid = m.get('first_level_terminalid')
        return self


class QueryCutpaymentsubBalanceResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        available_amount: str = None,
        curr_amount: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 账簿可用余额，单位：元；可用于提现，整数部分最长10位数，保留两位小数
        self.available_amount = available_amount
        # 账簿余额，单位：元；整数部分最长10位数，保留两位小数
        self.curr_amount = curr_amount
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.available_amount is not None:
            result['available_amount'] = self.available_amount
        if self.curr_amount is not None:
            result['curr_amount'] = self.curr_amount
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('available_amount') is not None:
            self.available_amount = m.get('available_amount')
        if m.get('curr_amount') is not None:
            self.curr_amount = m.get('curr_amount')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryCutpaymentsubTransactionRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        contract_no: str = None,
        start_time: str = None,
        end_time: str = None,
        page_num: str = None,
        page_size: str = None,
        first_level_memberid: str = None,
        first_level_terminalid: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 二级商户账户号
        self.contract_no = contract_no
        # 明细开始时间，格式为：yyyy-MM-dd HH:mm:ss
        self.start_time = start_time
        # 明细结束时间，格式为：yyyy-MM-dd HH:mm:ss，查询间隔最大支持一个月
        self.end_time = end_time
        # 当前页
        self.page_num = page_num
        # 每页数量，每页最多100条数据
        self.page_size = page_size
        # 一级商户商户号
        self.first_level_memberid = first_level_memberid
        # 一级商户终端号
        self.first_level_terminalid = first_level_terminalid

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.contract_no, 'contract_no')
        self.validate_required(self.page_num, 'page_num')
        self.validate_required(self.page_size, 'page_size')
        self.validate_required(self.first_level_memberid, 'first_level_memberid')
        self.validate_required(self.first_level_terminalid, 'first_level_terminalid')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.contract_no is not None:
            result['contract_no'] = self.contract_no
        if self.start_time is not None:
            result['start_time'] = self.start_time
        if self.end_time is not None:
            result['end_time'] = self.end_time
        if self.page_num is not None:
            result['page_num'] = self.page_num
        if self.page_size is not None:
            result['page_size'] = self.page_size
        if self.first_level_memberid is not None:
            result['first_level_memberid'] = self.first_level_memberid
        if self.first_level_terminalid is not None:
            result['first_level_terminalid'] = self.first_level_terminalid
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('contract_no') is not None:
            self.contract_no = m.get('contract_no')
        if m.get('start_time') is not None:
            self.start_time = m.get('start_time')
        if m.get('end_time') is not None:
            self.end_time = m.get('end_time')
        if m.get('page_num') is not None:
            self.page_num = m.get('page_num')
        if m.get('page_size') is not None:
            self.page_size = m.get('page_size')
        if m.get('first_level_memberid') is not None:
            self.first_level_memberid = m.get('first_level_memberid')
        if m.get('first_level_terminalid') is not None:
            self.first_level_terminalid = m.get('first_level_terminalid')
        return self


class QueryCutpaymentsubTransactionResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        page_num: str = None,
        page_size: str = None,
        page_count: str = None,
        transaction_detail_list: List[TransactionDetail] = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 当前页
        self.page_num = page_num
        # 每页数量
        self.page_size = page_size
        # 总页数
        self.page_count = page_count
        # 银行卡代扣二级租户收支明细
        self.transaction_detail_list = transaction_detail_list

    def validate(self):
        if self.transaction_detail_list:
            for k in self.transaction_detail_list:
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
        if self.page_num is not None:
            result['page_num'] = self.page_num
        if self.page_size is not None:
            result['page_size'] = self.page_size
        if self.page_count is not None:
            result['page_count'] = self.page_count
        result['transaction_detail_list'] = []
        if self.transaction_detail_list is not None:
            for k in self.transaction_detail_list:
                result['transaction_detail_list'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('page_num') is not None:
            self.page_num = m.get('page_num')
        if m.get('page_size') is not None:
            self.page_size = m.get('page_size')
        if m.get('page_count') is not None:
            self.page_count = m.get('page_count')
        self.transaction_detail_list = []
        if m.get('transaction_detail_list') is not None:
            for k in m.get('transaction_detail_list'):
                temp_model = TransactionDetail()
                self.transaction_detail_list.append(temp_model.from_map(k))
        return self


class QueryRiskServerRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        device_info: DeviceInfo = None,
        device_risk_info: DeviceRiskInfo = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        face_image: str = None,
        out_order_no: str = None,
        app_name: str = None,
        app_version: str = None,
        scene_id: str = None,
        cert_name: str = None,
        cert_no: str = None,
        uid: str = None,
        enc_type: str = None,
        material_enc_type: str = None,
        material_enc_token: str = None,
        security_product_name: str = None,
        security_product_token: str = None,
        security_version: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 设备信息
        self.device_info = device_info
        # 设备风险信息
        self.device_risk_info = device_risk_info
        # 视频文件
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # base64编码最佳人脸图，可加密
        self.face_image = face_image
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.out_order_no = out_order_no
        # 标识应用程序名称
        self.app_name = app_name
        # 标识应用程序版本
        self.app_version = app_version
        # 标识业务场景
        self.scene_id = scene_id
        # 姓名，可加密
        self.cert_name = cert_name
        # 身份证号，可加密
        self.cert_no = cert_no
        # 表示用户唯一id
        self.uid = uid
        # cert_name、cert_no两个字段的传入模式0：明文 1：密文
        self.enc_type = enc_type
        # 图片的传入加密模式 0：明文 1：AES加密
        self.material_enc_type = material_enc_type
        # 公钥加密后的密钥，用于传入的加密图片/视频
        self.material_enc_token = material_enc_token
        # 端安全产品名
        self.security_product_name = security_product_name
        # 调用蚂蚁终端安全或人脸保镖的token
        self.security_product_token = security_product_token
        # 端安全SDK版本
        self.security_version = security_version

    def validate(self):
        if self.device_info:
            self.device_info.validate()
        if self.device_risk_info:
            self.device_risk_info.validate()
        self.validate_required(self.face_image, 'face_image')
        self.validate_required(self.out_order_no, 'out_order_no')
        self.validate_required(self.security_product_name, 'security_product_name')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.device_info is not None:
            result['device_info'] = self.device_info.to_map()
        if self.device_risk_info is not None:
            result['device_risk_info'] = self.device_risk_info.to_map()
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.face_image is not None:
            result['face_image'] = self.face_image
        if self.out_order_no is not None:
            result['out_order_no'] = self.out_order_no
        if self.app_name is not None:
            result['app_name'] = self.app_name
        if self.app_version is not None:
            result['app_version'] = self.app_version
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.uid is not None:
            result['uid'] = self.uid
        if self.enc_type is not None:
            result['enc_type'] = self.enc_type
        if self.material_enc_type is not None:
            result['material_enc_type'] = self.material_enc_type
        if self.material_enc_token is not None:
            result['material_enc_token'] = self.material_enc_token
        if self.security_product_name is not None:
            result['security_product_name'] = self.security_product_name
        if self.security_product_token is not None:
            result['security_product_token'] = self.security_product_token
        if self.security_version is not None:
            result['security_version'] = self.security_version
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('device_info') is not None:
            temp_model = DeviceInfo()
            self.device_info = temp_model.from_map(m['device_info'])
        if m.get('device_risk_info') is not None:
            temp_model = DeviceRiskInfo()
            self.device_risk_info = temp_model.from_map(m['device_risk_info'])
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('face_image') is not None:
            self.face_image = m.get('face_image')
        if m.get('out_order_no') is not None:
            self.out_order_no = m.get('out_order_no')
        if m.get('app_name') is not None:
            self.app_name = m.get('app_name')
        if m.get('app_version') is not None:
            self.app_version = m.get('app_version')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('uid') is not None:
            self.uid = m.get('uid')
        if m.get('enc_type') is not None:
            self.enc_type = m.get('enc_type')
        if m.get('material_enc_type') is not None:
            self.material_enc_type = m.get('material_enc_type')
        if m.get('material_enc_token') is not None:
            self.material_enc_token = m.get('material_enc_token')
        if m.get('security_product_name') is not None:
            self.security_product_name = m.get('security_product_name')
        if m.get('security_product_token') is not None:
            self.security_product_token = m.get('security_product_token')
        if m.get('security_version') is not None:
            self.security_version = m.get('security_version')
        return self


class QueryRiskServerResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        face_attack: str = None,
        risk_result: RiskResult = None,
        aigc_risk_result: AigcRiskResult = None,
        face_occlusion: bool = None,
        attributes: str = None,
        quality_result: str = None,
        certify_id: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 攻击结论
        self.face_attack = face_attack
        # 综合风险检测结果
        self.risk_result = risk_result
        # Aigc风险检测结论
        self.aigc_risk_result = aigc_risk_result
        # 是否面部遮挡
        self.face_occlusion = face_occlusion
        # 人脸性别年龄预估
        self.attributes = attributes
        # 人脸质量分和小分
        self.quality_result = quality_result
        # 风险咨询唯一标识
        self.certify_id = certify_id

    def validate(self):
        if self.risk_result:
            self.risk_result.validate()
        if self.aigc_risk_result:
            self.aigc_risk_result.validate()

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
        if self.face_attack is not None:
            result['face_attack'] = self.face_attack
        if self.risk_result is not None:
            result['risk_result'] = self.risk_result.to_map()
        if self.aigc_risk_result is not None:
            result['aigc_risk_result'] = self.aigc_risk_result.to_map()
        if self.face_occlusion is not None:
            result['face_occlusion'] = self.face_occlusion
        if self.attributes is not None:
            result['attributes'] = self.attributes
        if self.quality_result is not None:
            result['quality_result'] = self.quality_result
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('face_attack') is not None:
            self.face_attack = m.get('face_attack')
        if m.get('risk_result') is not None:
            temp_model = RiskResult()
            self.risk_result = temp_model.from_map(m['risk_result'])
        if m.get('aigc_risk_result') is not None:
            temp_model = AigcRiskResult()
            self.aigc_risk_result = temp_model.from_map(m['aigc_risk_result'])
        if m.get('face_occlusion') is not None:
            self.face_occlusion = m.get('face_occlusion')
        if m.get('attributes') is not None:
            self.attributes = m.get('attributes')
        if m.get('quality_result') is not None:
            self.quality_result = m.get('quality_result')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        return self


class QueryUserAssetRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        req_enc_type: str = None,
        mobile: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # NONE：不加密；
        # MD5：身份证号字段以MD5加密后的字符串传输
        self.req_enc_type = req_enc_type
        # 手机号码
        self.mobile = mobile
        # map结果的json数据格式，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.mobile, 'mobile')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.req_enc_type is not None:
            result['req_enc_type'] = self.req_enc_type
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('req_enc_type') is not None:
            self.req_enc_type = m.get('req_enc_type')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryUserAssetResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        score: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 返回分数，分数等级为 1-7
        self.score = score
        # 扩展信息，预留字段
        self.extern_info = extern_info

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
        if self.score is not None:
            result['score'] = self.score
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('score') is not None:
            self.score = m.get('score')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class UploadFileRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 文件ID
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id

    def validate(self):
        self.validate_required(self.file_id, 'file_id')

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
        return self


class UploadFileResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        file_id: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 文件ID
        self.file_id = file_id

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
        if self.file_id is not None:
            result['file_id'] = self.file_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        return self


class QueryRiderQualificationRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        cert_no: str = None,
        req_enc_type: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 身份证号
        self.cert_no = cert_no
        # NONE明问，MD5：手机号码字段为MD5加密后的字符串，为空默认明文
        self.req_enc_type = req_enc_type
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.cert_no, 'cert_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.req_enc_type is not None:
            result['req_enc_type'] = self.req_enc_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('req_enc_type') is not None:
            self.req_enc_type = m.get('req_enc_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryRiderQualificationResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        score: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 资质得分
        self.score = score
        # 扩展信息，为JSONObject。
        self.extern_info = extern_info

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
        if self.score is not None:
            result['score'] = self.score
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('score') is not None:
            self.score = m.get('score')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class VerificationUserVehicleRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        license_plate: str = None,
        cert_name: str = None,
        outer_order_no: str = None,
        encrypt_type: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 车牌号
        self.license_plate = license_plate
        # 姓名
        self.cert_name = cert_name
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 入参加密模式：
        # "0"：不加密；
        self.encrypt_type = encrypt_type
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.license_plate, 'license_plate')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.encrypt_type, 'encrypt_type')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.license_plate is not None:
            result['license_plate'] = self.license_plate
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('license_plate') is not None:
            self.license_plate = m.get('license_plate')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class VerificationUserVehicleResponse(TeaModel):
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


class QueryThreemetaPhonereuseproxRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        mobile: str = None,
        date: str = None,
        carrier: str = None,
        encrypt_type: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部请求ID，由调用方自行生成并自行保证唯一，以便问题定位。
        self.outer_order_no = outer_order_no
        # 手机号「支持加密」
        self.mobile = mobile
        # 日期
        self.date = date
        # 运营商类型
        self.carrier = carrier
        # 加密类型，填写时「支持加密」字段需要对应加密后赋值。默认使用明文模式 0：明文 1：MD5
        self.encrypt_type = encrypt_type
        # 扩展参数
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.mobile, 'mobile')
        self.validate_required(self.date, 'date')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.date is not None:
            result['date'] = self.date
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('date') is not None:
            self.date = m.get('date')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryThreemetaPhonereuseproxResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        phone_reuse: str = None,
        carrier: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 是否二次放号
        self.phone_reuse = phone_reuse
        # CHINA_TELECOM：中国电信
        # CHINA_MOBILE：中国移动
        # CHINA_UNICOM：中国联通
        self.carrier = carrier
        # 扩展参数
        self.extern_info = extern_info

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
        if self.phone_reuse is not None:
            result['phone_reuse'] = self.phone_reuse
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('phone_reuse') is not None:
            self.phone_reuse = m.get('phone_reuse')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryThreemetaPhonereusexRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        mobile: str = None,
        date: str = None,
        carrier: str = None,
        encrypt_type: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部请求ID，由调用方自行生成并自行保证唯一，以便问题定位。
        self.outer_order_no = outer_order_no
        # 手机号「支持加密」
        self.mobile = mobile
        # 日期
        self.date = date
        # 运营商类型
        self.carrier = carrier
        # 加密类型，填写时「支持加密」字段需要对应加密后赋值。默认使用明文模式 0：明文 1：MD5
        self.encrypt_type = encrypt_type
        # 扩展参数
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.mobile, 'mobile')
        self.validate_required(self.date, 'date')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.date is not None:
            result['date'] = self.date
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('date') is not None:
            self.date = m.get('date')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryThreemetaPhonereusexResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        phone_reuse: str = None,
        carrier: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 是否二次放号
        self.phone_reuse = phone_reuse
        # CHINA_TELECOM：中国电信
        # CHINA_MOBILE：中国移动
        # CHINA_UNICOM：中国联通
        self.carrier = carrier
        # 扩展参数
        self.extern_info = extern_info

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
        if self.phone_reuse is not None:
            result['phone_reuse'] = self.phone_reuse
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('phone_reuse') is not None:
            self.phone_reuse = m.get('phone_reuse')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class QueryCredentialVpRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        query_string: str = None,
        body_json: str = None,
        scene_code: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 签名参数
        self.query_string = query_string
        # 业务参数
        self.body_json = body_json
        # 场景码
        self.scene_code = scene_code

    def validate(self):
        self.validate_required(self.query_string, 'query_string')
        self.validate_required(self.body_json, 'body_json')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.query_string is not None:
            result['query_string'] = self.query_string
        if self.body_json is not None:
            result['body_json'] = self.body_json
        if self.scene_code is not None:
            result['scene_code'] = self.scene_code
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('query_string') is not None:
            self.query_string = m.get('query_string')
        if m.get('body_json') is not None:
            self.body_json = m.get('body_json')
        if m.get('scene_code') is not None:
            self.scene_code = m.get('scene_code')
        return self


class QueryCredentialVpResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        result: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 查询结果详情
        self.result = result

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
        if self.result is not None:
            result['result'] = self.result
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('result') is not None:
            self.result = m.get('result')
        return self


class QueryMobileAttributionRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        mobile: str = None,
        carrier: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部请求ID，由调用方自行生成并自行保证唯一，以便问题定位。
        self.outer_order_no = outer_order_no
        # 手机号
        self.mobile = mobile
        # 运营商类型
        self.carrier = carrier
        # 扩展信息，预留字段
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.mobile, 'mobile')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryMobileAttributionResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        data: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 业务返回信息
        self.data = data
        # 扩展字段
        self.extern_info = extern_info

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
        if self.data is not None:
            result['data'] = self.data
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('data') is not None:
            self.data = m.get('data')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
        return self


class InitServerWillauthRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        scene_id: str = None,
        cert_name: str = None,
        cert_no: str = None,
        enc_type: str = None,
        facial_picture_ref: str = None,
        return_url: str = None,
        outer_order_no: str = None,
        extern_param: str = None,
        identity_type: str = None,
        cert_type: str = None,
        model: str = None,
        material_enc_type: str = None,
        material_enc_token: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # string
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 场景id
        self.scene_id = scene_id
        # 身份证姓名
        self.cert_name = cert_name
        # 身份证号
        self.cert_no = cert_no
        # 加密方式
        self.enc_type = enc_type
        # 无源比对图片base64
        self.facial_picture_ref = facial_picture_ref
        # 业务回跳地址
        self.return_url = return_url
        # 业务请求唯一标识
        self.outer_order_no = outer_order_no
        # 扩展参数
        self.extern_param = extern_param
        # 身份信息来源类型，当前仅支持证件（CERT_INFO）
        self.identity_type = identity_type
        # 证件类型，当前仅支持身份证类型证件，包括：二代身份证、港澳居住证、台湾居住证（IDENTITY_CARD）
        self.cert_type = cert_type
        # 要进行活体检测的类型
        self.model = model
        # 图片/视频的传入加密模式
        self.material_enc_type = material_enc_type
        # RSA/SM2公钥加密后的AES/SM4密钥（Base64编码），用于传入的加密图片/视频。
        self.material_enc_token = material_enc_token

    def validate(self):
        self.validate_required(self.scene_id, 'scene_id')
        self.validate_required(self.outer_order_no, 'outer_order_no')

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
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.enc_type is not None:
            result['enc_type'] = self.enc_type
        if self.facial_picture_ref is not None:
            result['facial_picture_ref'] = self.facial_picture_ref
        if self.return_url is not None:
            result['return_url'] = self.return_url
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.identity_type is not None:
            result['identity_type'] = self.identity_type
        if self.cert_type is not None:
            result['cert_type'] = self.cert_type
        if self.model is not None:
            result['model'] = self.model
        if self.material_enc_type is not None:
            result['material_enc_type'] = self.material_enc_type
        if self.material_enc_token is not None:
            result['material_enc_token'] = self.material_enc_token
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
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('enc_type') is not None:
            self.enc_type = m.get('enc_type')
        if m.get('facial_picture_ref') is not None:
            self.facial_picture_ref = m.get('facial_picture_ref')
        if m.get('return_url') is not None:
            self.return_url = m.get('return_url')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('identity_type') is not None:
            self.identity_type = m.get('identity_type')
        if m.get('cert_type') is not None:
            self.cert_type = m.get('cert_type')
        if m.get('model') is not None:
            self.model = m.get('model')
        if m.get('material_enc_type') is not None:
            self.material_enc_type = m.get('material_enc_type')
        if m.get('material_enc_token') is not None:
            self.material_enc_token = m.get('material_enc_token')
        return self


class InitServerWillauthResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        certify_id: str = None,
        certify_url: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 认证唯一标识
        self.certify_id = certify_id
        # 意愿认证界面url
        self.certify_url = certify_url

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
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.certify_url is not None:
            result['certify_url'] = self.certify_url
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('certify_url') is not None:
            self.certify_url = m.get('certify_url')
        return self


class QueryServerWillauthRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        certify_id: str = None,
        outer_order_no: str = None,
        scene_id: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 认证唯一标识
        self.certify_id = certify_id
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no
        # 场景ID
        self.scene_id = scene_id
        # 预留扩展业务参数
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.certify_id, 'certify_id')
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.scene_id, 'scene_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.scene_id is not None:
            result['scene_id'] = self.scene_id
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('scene_id') is not None:
            self.scene_id = m.get('scene_id')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryServerWillauthResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        material_info: str = None,
        passed: bool = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 认证主体附件信息
        self.material_info = material_info
        # 认证是否通过（活体+比对+意愿全部通过才返回true）
        self.passed = passed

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
        if self.material_info is not None:
            result['material_info'] = self.material_info
        if self.passed is not None:
            result['passed'] = self.passed
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('material_info') is not None:
            self.material_info = m.get('material_info')
        if m.get('passed') is not None:
            self.passed = m.get('passed')
        return self


class QueryServerWillauthmaterialRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        certify_id: str = None,
        extern_param: str = None,
        outer_order_no: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 实人认证唯一标识
        self.certify_id = certify_id
        # 扩展参数
        self.extern_param = extern_param
        # 外部唯一标识。用于定位。 值为32位长度的字母数字组合前面几位字符是商户自定义的简称，中间可以使用一段时间，后段可以使用一个随机或递增序列
        self.outer_order_no = outer_order_no

    def validate(self):
        self.validate_required(self.certify_id, 'certify_id')
        self.validate_required(self.outer_order_no, 'outer_order_no')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.certify_id is not None:
            result['certify_id'] = self.certify_id
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('certify_id') is not None:
            self.certify_id = m.get('certify_id')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        return self


class QueryServerWillauthmaterialResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        material_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 认证材料信息
        self.material_info = material_info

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
        if self.material_info is not None:
            result['material_info'] = self.material_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('material_info') is not None:
            self.material_info = m.get('material_info')
        return self


class SyncFaceverifyAlipayRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        tenant_id: str = None,
        asop_ticket_id: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 业务请求唯一标识
        self.outer_order_no = outer_order_no
        # 数科租户 ID
        self.tenant_id = tenant_id
        # ASOP审批单号
        self.asop_ticket_id = asop_ticket_id
        # 扩展参数
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.tenant_id, 'tenant_id')
        self.validate_required(self.asop_ticket_id, 'asop_ticket_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.tenant_id is not None:
            result['tenant_id'] = self.tenant_id
        if self.asop_ticket_id is not None:
            result['asop_ticket_id'] = self.asop_ticket_id
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('tenant_id') is not None:
            self.tenant_id = m.get('tenant_id')
        if m.get('asop_ticket_id') is not None:
            self.asop_ticket_id = m.get('asop_ticket_id')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class SyncFaceverifyAlipayResponse(TeaModel):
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


class BindCutpaymentOneclickRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        user_id: str = None,
        bank_code: str = None,
        card_type: str = None,
        id_card_type: str = None,
        cert_name: str = None,
        cert_no: str = None,
        page_url: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 用户ID
        self.user_id = user_id
        # 银行编号
        self.bank_code = bank_code
        # 银行卡类型，
        # 0：借记卡
        # 1：信用卡
        self.card_type = card_type
        # 证件类型，
        # 0：身份证
        # 1：港澳居民居住证
        # 2：台湾居民居住证
        self.id_card_type = id_card_type
        # 姓名
        self.cert_name = cert_name
        # 身份证号
        self.cert_no = cert_no
        # 页面返回地址，
        # 签约完成，页面跳转地址，注：地址后不能带参数
        self.page_url = page_url

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.bank_code, 'bank_code')
        self.validate_required(self.card_type, 'card_type')
        self.validate_required(self.id_card_type, 'id_card_type')
        self.validate_required(self.cert_name, 'cert_name')
        self.validate_required(self.cert_no, 'cert_no')
        self.validate_required(self.page_url, 'page_url')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.user_id is not None:
            result['user_id'] = self.user_id
        if self.bank_code is not None:
            result['bank_code'] = self.bank_code
        if self.card_type is not None:
            result['card_type'] = self.card_type
        if self.id_card_type is not None:
            result['id_card_type'] = self.id_card_type
        if self.cert_name is not None:
            result['cert_name'] = self.cert_name
        if self.cert_no is not None:
            result['cert_no'] = self.cert_no
        if self.page_url is not None:
            result['page_url'] = self.page_url
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('user_id') is not None:
            self.user_id = m.get('user_id')
        if m.get('bank_code') is not None:
            self.bank_code = m.get('bank_code')
        if m.get('card_type') is not None:
            self.card_type = m.get('card_type')
        if m.get('id_card_type') is not None:
            self.id_card_type = m.get('id_card_type')
        if m.get('cert_name') is not None:
            self.cert_name = m.get('cert_name')
        if m.get('cert_no') is not None:
            self.cert_no = m.get('cert_no')
        if m.get('page_url') is not None:
            self.page_url = m.get('page_url')
        return self


class BindCutpaymentOneclickResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        url: str = None,
        channel_id: str = None,
        query_method: str = None,
        query_value: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 跳转银行页面地址
        self.url = url
        # 渠道 ID
        self.channel_id = channel_id
        # 前端请求银行页面的请求方法
        self.query_method = query_method
        # 前端请求银行页面的请求参数key和vaule
        self.query_value = query_value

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
        if self.url is not None:
            result['url'] = self.url
        if self.channel_id is not None:
            result['channel_id'] = self.channel_id
        if self.query_method is not None:
            result['query_method'] = self.query_method
        if self.query_value is not None:
            result['query_value'] = self.query_value
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('url') is not None:
            self.url = m.get('url')
        if m.get('channel_id') is not None:
            self.channel_id = m.get('channel_id')
        if m.get('query_method') is not None:
            self.query_method = m.get('query_method')
        if m.get('query_value') is not None:
            self.query_value = m.get('query_value')
        return self


class QueryCutpaymentOneclickRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        pre_outer_order_no: str = None,
        channel_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 一键绑卡商户跳转的请求ID
        self.pre_outer_order_no = pre_outer_order_no
        # 渠道ID
        self.channel_id = channel_id

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.pre_outer_order_no, 'pre_outer_order_no')
        self.validate_required(self.channel_id, 'channel_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.pre_outer_order_no is not None:
            result['pre_outer_order_no'] = self.pre_outer_order_no
        if self.channel_id is not None:
            result['channel_id'] = self.channel_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('pre_outer_order_no') is not None:
            self.pre_outer_order_no = m.get('pre_outer_order_no')
        if m.get('channel_id') is not None:
            self.channel_id = m.get('channel_id')
        return self


class QueryCutpaymentOneclickResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        protocol_no: str = None,
        sgn_acc: str = None,
        acc_info: AccInfo = None,
        bank_code: str = None,
        bank_name: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 签约协议号
        self.protocol_no = protocol_no
        # 银行卡识别码
        self.sgn_acc = sgn_acc
        # 账户信息
        self.acc_info = acc_info
        # 银行编号
        self.bank_code = bank_code
        # 银行名称
        self.bank_name = bank_name

    def validate(self):
        if self.acc_info:
            self.acc_info.validate()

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
        if self.protocol_no is not None:
            result['protocol_no'] = self.protocol_no
        if self.sgn_acc is not None:
            result['sgn_acc'] = self.sgn_acc
        if self.acc_info is not None:
            result['acc_info'] = self.acc_info.to_map()
        if self.bank_code is not None:
            result['bank_code'] = self.bank_code
        if self.bank_name is not None:
            result['bank_name'] = self.bank_name
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('protocol_no') is not None:
            self.protocol_no = m.get('protocol_no')
        if m.get('sgn_acc') is not None:
            self.sgn_acc = m.get('sgn_acc')
        if m.get('acc_info') is not None:
            temp_model = AccInfo()
            self.acc_info = temp_model.from_map(m['acc_info'])
        if m.get('bank_code') is not None:
            self.bank_code = m.get('bank_code')
        if m.get('bank_name') is not None:
            self.bank_name = m.get('bank_name')
        return self


class ApplyExtYdataRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        history_order_no: str = None,
        bank_display: str = None,
        interim_selected_bank_code: str = None,
        bind_bank_code: str = None,
        bind_bank_display: str = None,
        bank_type: str = None,
        first_deduction: bool = None,
        first_deduction_amount: str = None,
        second_deduction: bool = None,
        second_deduction_amount: str = None,
        third_deduction: bool = None,
        third_deduction_amount: str = None,
        fourth_deduction: bool = None,
        fourth_deduction_amount: str = None,
        fifth_deduction: bool = None,
        fifth_deduction_amount: str = None,
        sixth_deduction: bool = None,
        sixth_deduction_amount: str = None,
        extern_param: str = None,
        seventh_deduction: bool = None,
        seventh_deduction_amount: str = None,
        eighth_deduction: bool = None,
        eighth_deduction_amount: str = None,
        ninth_deduction: bool = None,
        ninth_deduction_amount: str = None,
        tenth_deduction: bool = None,
        tenth_deduction_amount: str = None,
        eleventh_deduction: bool = None,
        eleventh_deduction_amount: str = None,
        twelfth_deduction: bool = None,
        twelfth_deduction_amount: str = None,
        thirteenth_deduction: bool = None,
        thirteenth_deduction_amount: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 请求ID，为32位以内的字母数字组合，由调用方自行生成、保证唯一并留存，以便问题定位和授权核查。
        self.outer_order_no = outer_order_no
        # 之前调用返回的 req_msg_id
        self.history_order_no = history_order_no
        # 绑卡页面银行排序（从上到下）
        self.bank_display = bank_display
        # 用户选卡银行
        self.interim_selected_bank_code = interim_selected_bank_code
        # 用户绑卡银行
        self.bind_bank_code = bind_bank_code
        # 用户最终绑卡银行在页面上的排序
        self.bind_bank_display = bind_bank_display
        # 卡类型
        # 储蓄卡（Debit Card）或者信用卡（Credit Card）
        # 储蓄卡：DC
        # 信用卡：CC
        self.bank_type = bank_type
        # 第一期是否扣款成功
        self.first_deduction = first_deduction
        # 第一期扣款金额
        self.first_deduction_amount = first_deduction_amount
        # 第二期是否扣款成功
        self.second_deduction = second_deduction
        # 第二期扣款金额
        self.second_deduction_amount = second_deduction_amount
        # 第三期是否扣款成功
        self.third_deduction = third_deduction
        # 第三期扣款金额
        self.third_deduction_amount = third_deduction_amount
        # 第四期是否扣款成功
        self.fourth_deduction = fourth_deduction
        # 第四期扣款金额
        self.fourth_deduction_amount = fourth_deduction_amount
        # 第五期是否扣款成功
        self.fifth_deduction = fifth_deduction
        # 第五期扣款金额
        self.fifth_deduction_amount = fifth_deduction_amount
        # 第六期是否扣款成功
        self.sixth_deduction = sixth_deduction
        # 第六期是否扣款成功
        self.sixth_deduction_amount = sixth_deduction_amount
        # 预留扩展参数
        self.extern_param = extern_param
        # 第七期是否扣款成功
        self.seventh_deduction = seventh_deduction
        # 第七期扣款金额
        self.seventh_deduction_amount = seventh_deduction_amount
        # 第八期是否扣款成功
        self.eighth_deduction = eighth_deduction
        # 第八期扣款金额
        self.eighth_deduction_amount = eighth_deduction_amount
        # 第九期是否扣款成功
        self.ninth_deduction = ninth_deduction
        # 第九期扣款金额
        self.ninth_deduction_amount = ninth_deduction_amount
        # 第十期是否扣款成功
        self.tenth_deduction = tenth_deduction
        # 第十期扣款金额
        self.tenth_deduction_amount = tenth_deduction_amount
        # 第十一期是否扣款成功
        self.eleventh_deduction = eleventh_deduction
        # 第十一期扣款金额
        self.eleventh_deduction_amount = eleventh_deduction_amount
        # 第十二期是否扣款成功
        self.twelfth_deduction = twelfth_deduction
        # 第十二期扣款金额
        self.twelfth_deduction_amount = twelfth_deduction_amount
        # 第十三期是否扣款成功
        self.thirteenth_deduction = thirteenth_deduction
        # 第十三期扣款金额
        self.thirteenth_deduction_amount = thirteenth_deduction_amount

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.history_order_no, 'history_order_no')
        self.validate_required(self.bind_bank_code, 'bind_bank_code')
        self.validate_required(self.bank_type, 'bank_type')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.history_order_no is not None:
            result['history_order_no'] = self.history_order_no
        if self.bank_display is not None:
            result['bank_display'] = self.bank_display
        if self.interim_selected_bank_code is not None:
            result['interim_selected_bank_code'] = self.interim_selected_bank_code
        if self.bind_bank_code is not None:
            result['bind_bank_code'] = self.bind_bank_code
        if self.bind_bank_display is not None:
            result['bind_bank_display'] = self.bind_bank_display
        if self.bank_type is not None:
            result['bank_type'] = self.bank_type
        if self.first_deduction is not None:
            result['first_deduction'] = self.first_deduction
        if self.first_deduction_amount is not None:
            result['first_deduction_amount'] = self.first_deduction_amount
        if self.second_deduction is not None:
            result['second_deduction'] = self.second_deduction
        if self.second_deduction_amount is not None:
            result['second_deduction_amount'] = self.second_deduction_amount
        if self.third_deduction is not None:
            result['third_deduction'] = self.third_deduction
        if self.third_deduction_amount is not None:
            result['third_deduction_amount'] = self.third_deduction_amount
        if self.fourth_deduction is not None:
            result['fourth_deduction'] = self.fourth_deduction
        if self.fourth_deduction_amount is not None:
            result['fourth_deduction_amount'] = self.fourth_deduction_amount
        if self.fifth_deduction is not None:
            result['fifth_deduction'] = self.fifth_deduction
        if self.fifth_deduction_amount is not None:
            result['fifth_deduction_amount'] = self.fifth_deduction_amount
        if self.sixth_deduction is not None:
            result['sixth_deduction'] = self.sixth_deduction
        if self.sixth_deduction_amount is not None:
            result['sixth_deduction_amount'] = self.sixth_deduction_amount
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        if self.seventh_deduction is not None:
            result['seventh_deduction'] = self.seventh_deduction
        if self.seventh_deduction_amount is not None:
            result['seventh_deduction_amount'] = self.seventh_deduction_amount
        if self.eighth_deduction is not None:
            result['eighth_deduction'] = self.eighth_deduction
        if self.eighth_deduction_amount is not None:
            result['eighth_deduction_amount'] = self.eighth_deduction_amount
        if self.ninth_deduction is not None:
            result['ninth_deduction'] = self.ninth_deduction
        if self.ninth_deduction_amount is not None:
            result['ninth_deduction_amount'] = self.ninth_deduction_amount
        if self.tenth_deduction is not None:
            result['tenth_deduction'] = self.tenth_deduction
        if self.tenth_deduction_amount is not None:
            result['tenth_deduction_amount'] = self.tenth_deduction_amount
        if self.eleventh_deduction is not None:
            result['eleventh_deduction'] = self.eleventh_deduction
        if self.eleventh_deduction_amount is not None:
            result['eleventh_deduction_amount'] = self.eleventh_deduction_amount
        if self.twelfth_deduction is not None:
            result['twelfth_deduction'] = self.twelfth_deduction
        if self.twelfth_deduction_amount is not None:
            result['twelfth_deduction_amount'] = self.twelfth_deduction_amount
        if self.thirteenth_deduction is not None:
            result['thirteenth_deduction'] = self.thirteenth_deduction
        if self.thirteenth_deduction_amount is not None:
            result['thirteenth_deduction_amount'] = self.thirteenth_deduction_amount
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('history_order_no') is not None:
            self.history_order_no = m.get('history_order_no')
        if m.get('bank_display') is not None:
            self.bank_display = m.get('bank_display')
        if m.get('interim_selected_bank_code') is not None:
            self.interim_selected_bank_code = m.get('interim_selected_bank_code')
        if m.get('bind_bank_code') is not None:
            self.bind_bank_code = m.get('bind_bank_code')
        if m.get('bind_bank_display') is not None:
            self.bind_bank_display = m.get('bind_bank_display')
        if m.get('bank_type') is not None:
            self.bank_type = m.get('bank_type')
        if m.get('first_deduction') is not None:
            self.first_deduction = m.get('first_deduction')
        if m.get('first_deduction_amount') is not None:
            self.first_deduction_amount = m.get('first_deduction_amount')
        if m.get('second_deduction') is not None:
            self.second_deduction = m.get('second_deduction')
        if m.get('second_deduction_amount') is not None:
            self.second_deduction_amount = m.get('second_deduction_amount')
        if m.get('third_deduction') is not None:
            self.third_deduction = m.get('third_deduction')
        if m.get('third_deduction_amount') is not None:
            self.third_deduction_amount = m.get('third_deduction_amount')
        if m.get('fourth_deduction') is not None:
            self.fourth_deduction = m.get('fourth_deduction')
        if m.get('fourth_deduction_amount') is not None:
            self.fourth_deduction_amount = m.get('fourth_deduction_amount')
        if m.get('fifth_deduction') is not None:
            self.fifth_deduction = m.get('fifth_deduction')
        if m.get('fifth_deduction_amount') is not None:
            self.fifth_deduction_amount = m.get('fifth_deduction_amount')
        if m.get('sixth_deduction') is not None:
            self.sixth_deduction = m.get('sixth_deduction')
        if m.get('sixth_deduction_amount') is not None:
            self.sixth_deduction_amount = m.get('sixth_deduction_amount')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        if m.get('seventh_deduction') is not None:
            self.seventh_deduction = m.get('seventh_deduction')
        if m.get('seventh_deduction_amount') is not None:
            self.seventh_deduction_amount = m.get('seventh_deduction_amount')
        if m.get('eighth_deduction') is not None:
            self.eighth_deduction = m.get('eighth_deduction')
        if m.get('eighth_deduction_amount') is not None:
            self.eighth_deduction_amount = m.get('eighth_deduction_amount')
        if m.get('ninth_deduction') is not None:
            self.ninth_deduction = m.get('ninth_deduction')
        if m.get('ninth_deduction_amount') is not None:
            self.ninth_deduction_amount = m.get('ninth_deduction_amount')
        if m.get('tenth_deduction') is not None:
            self.tenth_deduction = m.get('tenth_deduction')
        if m.get('tenth_deduction_amount') is not None:
            self.tenth_deduction_amount = m.get('tenth_deduction_amount')
        if m.get('eleventh_deduction') is not None:
            self.eleventh_deduction = m.get('eleventh_deduction')
        if m.get('eleventh_deduction_amount') is not None:
            self.eleventh_deduction_amount = m.get('eleventh_deduction_amount')
        if m.get('twelfth_deduction') is not None:
            self.twelfth_deduction = m.get('twelfth_deduction')
        if m.get('twelfth_deduction_amount') is not None:
            self.twelfth_deduction_amount = m.get('twelfth_deduction_amount')
        if m.get('thirteenth_deduction') is not None:
            self.thirteenth_deduction = m.get('thirteenth_deduction')
        if m.get('thirteenth_deduction_amount') is not None:
            self.thirteenth_deduction_amount = m.get('thirteenth_deduction_amount')
        return self


class ApplyExtYdataResponse(TeaModel):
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


class QueryThreemetaPhonereuseproRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_instance_id: str = None,
        outer_order_no: str = None,
        mobile: str = None,
        date: str = None,
        carrier: str = None,
        encrypt_type: str = None,
        extern_param: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        self.product_instance_id = product_instance_id
        # 外部请求ID，由调用方自行生成并自行保证唯一，以便问题定位。
        self.outer_order_no = outer_order_no
        # 手机号「支持加密」
        self.mobile = mobile
        # 日期
        self.date = date
        # 运营商类型
        self.carrier = carrier
        # 加密类型，填写时「支持加密」字段需要对应加密后赋值。默认使用明文模式 0：明文 1：MD5
        self.encrypt_type = encrypt_type
        # 扩展参数
        self.extern_param = extern_param

    def validate(self):
        self.validate_required(self.outer_order_no, 'outer_order_no')
        self.validate_required(self.mobile, 'mobile')
        self.validate_required(self.date, 'date')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_instance_id is not None:
            result['product_instance_id'] = self.product_instance_id
        if self.outer_order_no is not None:
            result['outer_order_no'] = self.outer_order_no
        if self.mobile is not None:
            result['mobile'] = self.mobile
        if self.date is not None:
            result['date'] = self.date
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.encrypt_type is not None:
            result['encrypt_type'] = self.encrypt_type
        if self.extern_param is not None:
            result['extern_param'] = self.extern_param
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_instance_id') is not None:
            self.product_instance_id = m.get('product_instance_id')
        if m.get('outer_order_no') is not None:
            self.outer_order_no = m.get('outer_order_no')
        if m.get('mobile') is not None:
            self.mobile = m.get('mobile')
        if m.get('date') is not None:
            self.date = m.get('date')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('encrypt_type') is not None:
            self.encrypt_type = m.get('encrypt_type')
        if m.get('extern_param') is not None:
            self.extern_param = m.get('extern_param')
        return self


class QueryThreemetaPhonereuseproResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        phone_reuse: str = None,
        carrier: str = None,
        extern_info: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 是否二次放号
        self.phone_reuse = phone_reuse
        # CHINA_TELECOM：中国电信 CHINA_MOBILE：中国移动 CHINA_UNICOM：中国联通
        self.carrier = carrier
        # 扩展参数
        self.extern_info = extern_info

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
        if self.phone_reuse is not None:
            result['phone_reuse'] = self.phone_reuse
        if self.carrier is not None:
            result['carrier'] = self.carrier
        if self.extern_info is not None:
            result['extern_info'] = self.extern_info
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('phone_reuse') is not None:
            self.phone_reuse = m.get('phone_reuse')
        if m.get('carrier') is not None:
            self.carrier = m.get('carrier')
        if m.get('extern_info') is not None:
            self.extern_info = m.get('extern_info')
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


