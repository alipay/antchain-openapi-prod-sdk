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


class DataPart(TeaModel):
    def __init__(
        self,
        data: str = None,
    ):
        # A JSON object containing arbitrary data.
        self.data = data

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.data is not None:
            result['data'] = self.data
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('data') is not None:
            self.data = m.get('data')
        return self


class Part(TeaModel):
    def __init__(
        self,
        text: str = None,
        data: DataPart = None,
    ):
        # the string content of the text part.
        self.text = text
        # The structured data content.
        self.data = data

    def validate(self):
        if self.data:
            self.data.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.text is not None:
            result['text'] = self.text
        if self.data is not None:
            result['data'] = self.data.to_map()
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('text') is not None:
            self.text = m.get('text')
        if m.get('data') is not None:
            temp_model = DataPart()
            self.data = temp_model.from_map(m['data'])
        return self


class ShotClip(TeaModel):
    def __init__(
        self,
        clip_id: str = None,
        frame_url: str = None,
    ):
        self.clip_id = clip_id
        self.frame_url = frame_url

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.clip_id is not None:
            result['clip_id'] = self.clip_id
        if self.frame_url is not None:
            result['frame_url'] = self.frame_url
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('clip_id') is not None:
            self.clip_id = m.get('clip_id')
        if m.get('frame_url') is not None:
            self.frame_url = m.get('frame_url')
        return self


class Clip(TeaModel):
    def __init__(
        self,
        clip_id: str = None,
        frame_url: str = None,
        in_sec: int = None,
        out_sec: int = None,
        caption: str = None,
        aes_score: int = None,
        subject_tag: str = None,
        cut_by: str = None,
    ):
        self.clip_id = clip_id
        self.frame_url = frame_url
        self.in_sec = in_sec
        self.out_sec = out_sec
        self.caption = caption
        self.aes_score = aes_score
        self.subject_tag = subject_tag
        self.cut_by = cut_by

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.clip_id is not None:
            result['clip_id'] = self.clip_id
        if self.frame_url is not None:
            result['frame_url'] = self.frame_url
        if self.in_sec is not None:
            result['in_sec'] = self.in_sec
        if self.out_sec is not None:
            result['out_sec'] = self.out_sec
        if self.caption is not None:
            result['caption'] = self.caption
        if self.aes_score is not None:
            result['aes_score'] = self.aes_score
        if self.subject_tag is not None:
            result['subject_tag'] = self.subject_tag
        if self.cut_by is not None:
            result['cut_by'] = self.cut_by
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('clip_id') is not None:
            self.clip_id = m.get('clip_id')
        if m.get('frame_url') is not None:
            self.frame_url = m.get('frame_url')
        if m.get('in_sec') is not None:
            self.in_sec = m.get('in_sec')
        if m.get('out_sec') is not None:
            self.out_sec = m.get('out_sec')
        if m.get('caption') is not None:
            self.caption = m.get('caption')
        if m.get('aes_score') is not None:
            self.aes_score = m.get('aes_score')
        if m.get('subject_tag') is not None:
            self.subject_tag = m.get('subject_tag')
        if m.get('cut_by') is not None:
            self.cut_by = m.get('cut_by')
        return self


class Message(TeaModel):
    def __init__(
        self,
        parts: List[Part] = None,
        role: str = None,
        context_id: str = None,
    ):
        # Parts is the container of the message content.
        self.parts = parts
        # Identifies the sender of the message.
        # USER role refers to communication from the client to the server.
        # AGENT role refers to communication from the server to the client.
        self.role = role
        # The context id of the message. This is optional and if set, the message will be associated with the given context(a specific conversation or session).
        self.context_id = context_id

    def validate(self):
        if self.parts:
            for k in self.parts:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        result['parts'] = []
        if self.parts is not None:
            for k in self.parts:
                result['parts'].append(k.to_map() if k else None)
        if self.role is not None:
            result['role'] = self.role
        if self.context_id is not None:
            result['context_id'] = self.context_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        self.parts = []
        if m.get('parts') is not None:
            for k in m.get('parts'):
                temp_model = Part()
                self.parts.append(temp_model.from_map(k))
        if m.get('role') is not None:
            self.role = m.get('role')
        if m.get('context_id') is not None:
            self.context_id = m.get('context_id')
        return self


class Shot(TeaModel):
    def __init__(
        self,
        shot_number: int = None,
        media_id: str = None,
        shot_detail: str = None,
        clips: List[ShotClip] = None,
    ):
        self.shot_number = shot_number
        self.media_id = media_id
        self.shot_detail = shot_detail
        self.clips = clips

    def validate(self):
        if self.clips:
            for k in self.clips:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.shot_number is not None:
            result['shot_number'] = self.shot_number
        if self.media_id is not None:
            result['media_id'] = self.media_id
        if self.shot_detail is not None:
            result['shot_detail'] = self.shot_detail
        result['clips'] = []
        if self.clips is not None:
            for k in self.clips:
                result['clips'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('shot_number') is not None:
            self.shot_number = m.get('shot_number')
        if m.get('media_id') is not None:
            self.media_id = m.get('media_id')
        if m.get('shot_detail') is not None:
            self.shot_detail = m.get('shot_detail')
        self.clips = []
        if m.get('clips') is not None:
            for k in m.get('clips'):
                temp_model = ShotClip()
                self.clips.append(temp_model.from_map(k))
        return self


class LongImageSegment(TeaModel):
    def __init__(
        self,
        segment_id: str = None,
        segment_type: str = None,
        sort_no: int = None,
        source_text: str = None,
        current_version_id: str = None,
        current_status: str = None,
        current_image_url: str = None,
        last_success_version_id: str = None,
        last_success_image_url: str = None,
    ):
        # 全局唯一的分段业务 ID。
        self.segment_id = segment_id
        # 分段类型：BANNER 为长图头图；CONTENT 为正文段图。
        self.segment_type = segment_type
        # 展示顺序，从 0 开始；头图固定为 0，正文从 1 开始，值越小越靠前。
        self.sort_no = sort_no
        # 首次生成该分段使用的原文，后续编辑或回滚不会修改。
        self.source_text = source_text
        # 当前分段版本 ID；仅在 current_status 为 SUCCESS 时可作为子图编辑来源。
        self.current_version_id = current_version_id
        # 当前版本状态：PROCESSING、SUCCESS、FAILED、CONFLICT。
        self.current_status = current_status
        # 当前版本的图片地址。
        self.current_image_url = current_image_url
        # 最近可用的成功版本 ID，可作为子图编辑来源；没有成功版本时为空。
        self.last_success_version_id = last_success_version_id
        # last_success_version_id 对应的图片地址；没有成功成果时为空。
        self.last_success_image_url = last_success_image_url

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.segment_id is not None:
            result['segment_id'] = self.segment_id
        if self.segment_type is not None:
            result['segment_type'] = self.segment_type
        if self.sort_no is not None:
            result['sort_no'] = self.sort_no
        if self.source_text is not None:
            result['source_text'] = self.source_text
        if self.current_version_id is not None:
            result['current_version_id'] = self.current_version_id
        if self.current_status is not None:
            result['current_status'] = self.current_status
        if self.current_image_url is not None:
            result['current_image_url'] = self.current_image_url
        if self.last_success_version_id is not None:
            result['last_success_version_id'] = self.last_success_version_id
        if self.last_success_image_url is not None:
            result['last_success_image_url'] = self.last_success_image_url
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('segment_id') is not None:
            self.segment_id = m.get('segment_id')
        if m.get('segment_type') is not None:
            self.segment_type = m.get('segment_type')
        if m.get('sort_no') is not None:
            self.sort_no = m.get('sort_no')
        if m.get('source_text') is not None:
            self.source_text = m.get('source_text')
        if m.get('current_version_id') is not None:
            self.current_version_id = m.get('current_version_id')
        if m.get('current_status') is not None:
            self.current_status = m.get('current_status')
        if m.get('current_image_url') is not None:
            self.current_image_url = m.get('current_image_url')
        if m.get('last_success_version_id') is not None:
            self.last_success_version_id = m.get('last_success_version_id')
        if m.get('last_success_image_url') is not None:
            self.last_success_image_url = m.get('last_success_image_url')
        return self


class CreativeTemplateAssetRef(TeaModel):
    def __init__(
        self,
        entity_id: str = None,
        material_type: str = None,
        source_type: str = None,
        path: str = None,
        usage_hint: str = None,
    ):
        # 与 prompt 里的 @{商品图,ref-01} 对应
        self.entity_id = entity_id
        # 对应列表类型：`IMAGE`、`AUDIO` 或 VIDEO
        self.material_type = material_type
        # 来源类型：`MATERIAL`、`AFTS`、`OSS` 或 URL
        self.source_type = source_type
        # 来源定位值；`sourceType=MATERIAL` 时填平台素材 ID
        self.path = path
        # 用途提示，可省略
        self.usage_hint = usage_hint

    def validate(self):
        self.validate_required(self.entity_id, 'entity_id')
        self.validate_required(self.material_type, 'material_type')
        self.validate_required(self.source_type, 'source_type')
        self.validate_required(self.path, 'path')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.entity_id is not None:
            result['entity_id'] = self.entity_id
        if self.material_type is not None:
            result['material_type'] = self.material_type
        if self.source_type is not None:
            result['source_type'] = self.source_type
        if self.path is not None:
            result['path'] = self.path
        if self.usage_hint is not None:
            result['usage_hint'] = self.usage_hint
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('entity_id') is not None:
            self.entity_id = m.get('entity_id')
        if m.get('material_type') is not None:
            self.material_type = m.get('material_type')
        if m.get('source_type') is not None:
            self.source_type = m.get('source_type')
        if m.get('path') is not None:
            self.path = m.get('path')
        if m.get('usage_hint') is not None:
            self.usage_hint = m.get('usage_hint')
        return self


class MediaItem(TeaModel):
    def __init__(
        self,
        media_id: str = None,
        entity_id: str = None,
        type: str = None,
        media_url: str = None,
        media_caption: str = None,
        usable: bool = None,
        optimize: str = None,
        eval_result: str = None,
        weight: int = None,
        clips: List[Clip] = None,
    ):
        self.media_id = media_id
        self.entity_id = entity_id
        self.type = type
        self.media_url = media_url
        self.media_caption = media_caption
        self.usable = usable
        self.optimize = optimize
        self.eval_result = eval_result
        self.weight = weight
        self.clips = clips

    def validate(self):
        if self.clips:
            for k in self.clips:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.media_id is not None:
            result['media_id'] = self.media_id
        if self.entity_id is not None:
            result['entity_id'] = self.entity_id
        if self.type is not None:
            result['type'] = self.type
        if self.media_url is not None:
            result['media_url'] = self.media_url
        if self.media_caption is not None:
            result['media_caption'] = self.media_caption
        if self.usable is not None:
            result['usable'] = self.usable
        if self.optimize is not None:
            result['optimize'] = self.optimize
        if self.eval_result is not None:
            result['eval_result'] = self.eval_result
        if self.weight is not None:
            result['weight'] = self.weight
        result['clips'] = []
        if self.clips is not None:
            for k in self.clips:
                result['clips'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('media_id') is not None:
            self.media_id = m.get('media_id')
        if m.get('entity_id') is not None:
            self.entity_id = m.get('entity_id')
        if m.get('type') is not None:
            self.type = m.get('type')
        if m.get('media_url') is not None:
            self.media_url = m.get('media_url')
        if m.get('media_caption') is not None:
            self.media_caption = m.get('media_caption')
        if m.get('usable') is not None:
            self.usable = m.get('usable')
        if m.get('optimize') is not None:
            self.optimize = m.get('optimize')
        if m.get('eval_result') is not None:
            self.eval_result = m.get('eval_result')
        if m.get('weight') is not None:
            self.weight = m.get('weight')
        self.clips = []
        if m.get('clips') is not None:
            for k in m.get('clips'):
                temp_model = Clip()
                self.clips.append(temp_model.from_map(k))
        return self


class Artifact(TeaModel):
    def __init__(
        self,
        parts: List[Part] = None,
    ):
        # The content of the artifact. Must contain at least one part.
        self.parts = parts

    def validate(self):
        if self.parts:
            for k in self.parts:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        result['parts'] = []
        if self.parts is not None:
            for k in self.parts:
                result['parts'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        self.parts = []
        if m.get('parts') is not None:
            for k in m.get('parts'):
                temp_model = Part()
                self.parts.append(temp_model.from_map(k))
        return self


class TaskStatus(TeaModel):
    def __init__(
        self,
        state: str = None,
        message: Message = None,
    ):
        # The current state of this task.
        self.state = state
        # A message associated with the status.
        self.message = message

    def validate(self):
        self.validate_required(self.state, 'state')
        self.validate_required(self.message, 'message')
        if self.message:
            self.message.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.state is not None:
            result['state'] = self.state
        if self.message is not None:
            result['message'] = self.message.to_map()
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('state') is not None:
            self.state = m.get('state')
        if m.get('message') is not None:
            temp_model = Message()
            self.message = temp_model.from_map(m['message'])
        return self


class MediaReport(TeaModel):
    def __init__(
        self,
        image_count: int = None,
        video_count: int = None,
        audio_count: int = None,
        items: List[MediaItem] = None,
    ):
        self.image_count = image_count
        self.video_count = video_count
        self.audio_count = audio_count
        self.items = items

    def validate(self):
        if self.items:
            for k in self.items:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.image_count is not None:
            result['image_count'] = self.image_count
        if self.video_count is not None:
            result['video_count'] = self.video_count
        if self.audio_count is not None:
            result['audio_count'] = self.audio_count
        result['items'] = []
        if self.items is not None:
            for k in self.items:
                result['items'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('image_count') is not None:
            self.image_count = m.get('image_count')
        if m.get('video_count') is not None:
            self.video_count = m.get('video_count')
        if m.get('audio_count') is not None:
            self.audio_count = m.get('audio_count')
        self.items = []
        if m.get('items') is not None:
            for k in m.get('items'):
                temp_model = MediaItem()
                self.items.append(temp_model.from_map(k))
        return self


class Storyboard(TeaModel):
    def __init__(
        self,
        shot_ids: List[str] = None,
        shots: List[Shot] = None,
    ):
        # 分镜id集合
        self.shot_ids = shot_ids
        # 分镜集合
        self.shots = shots

    def validate(self):
        self.validate_required(self.shot_ids, 'shot_ids')
        self.validate_required(self.shots, 'shots')
        if self.shots:
            for k in self.shots:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.shot_ids is not None:
            result['shot_ids'] = self.shot_ids
        result['shots'] = []
        if self.shots is not None:
            for k in self.shots:
                result['shots'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('shot_ids') is not None:
            self.shot_ids = m.get('shot_ids')
        self.shots = []
        if m.get('shots') is not None:
            for k in m.get('shots'):
                temp_model = Shot()
                self.shots.append(temp_model.from_map(k))
        return self


class MaterialTemplateData(TeaModel):
    def __init__(
        self,
        prompt: str = None,
        image_model_id: str = None,
        video_model_id: str = None,
        image_refs: List[CreativeTemplateAssetRef] = None,
        voice_refs: List[CreativeTemplateAssetRef] = None,
        video_refs: List[CreativeTemplateAssetRef] = None,
    ):
        # prompt
        self.prompt = prompt
        # 生图模型id
        self.image_model_id = image_model_id
        # 生视频模型id
        self.video_model_id = video_model_id
        # 参考图片列表
        self.image_refs = image_refs
        # 参考音频列表
        self.voice_refs = voice_refs
        # 参考视频列表
        self.video_refs = video_refs

    def validate(self):
        self.validate_required(self.prompt, 'prompt')
        if self.image_refs:
            for k in self.image_refs:
                if k:
                    k.validate()
        if self.voice_refs:
            for k in self.voice_refs:
                if k:
                    k.validate()
        if self.video_refs:
            for k in self.video_refs:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.prompt is not None:
            result['prompt'] = self.prompt
        if self.image_model_id is not None:
            result['image_model_id'] = self.image_model_id
        if self.video_model_id is not None:
            result['video_model_id'] = self.video_model_id
        result['image_refs'] = []
        if self.image_refs is not None:
            for k in self.image_refs:
                result['image_refs'].append(k.to_map() if k else None)
        result['voice_refs'] = []
        if self.voice_refs is not None:
            for k in self.voice_refs:
                result['voice_refs'].append(k.to_map() if k else None)
        result['video_refs'] = []
        if self.video_refs is not None:
            for k in self.video_refs:
                result['video_refs'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        if m.get('image_model_id') is not None:
            self.image_model_id = m.get('image_model_id')
        if m.get('video_model_id') is not None:
            self.video_model_id = m.get('video_model_id')
        self.image_refs = []
        if m.get('image_refs') is not None:
            for k in m.get('image_refs'):
                temp_model = CreativeTemplateAssetRef()
                self.image_refs.append(temp_model.from_map(k))
        self.voice_refs = []
        if m.get('voice_refs') is not None:
            for k in m.get('voice_refs'):
                temp_model = CreativeTemplateAssetRef()
                self.voice_refs.append(temp_model.from_map(k))
        self.video_refs = []
        if m.get('video_refs') is not None:
            for k in m.get('video_refs'):
                temp_model = CreativeTemplateAssetRef()
                self.video_refs.append(temp_model.from_map(k))
        return self


class CreativeAssetRef(TeaModel):
    def __init__(
        self,
        source_type: str = None,
        material_id: str = None,
        url: str = None,
        usage_hint: str = None,
        entity_id: str = None,
    ):
        # 素材来源
        self.source_type = source_type
        # 素材ID，只有素材来源于creative的素材库中才需要填入
        self.material_id = material_id
        # 可公网访问的素材url地址
        self.url = url
        # 使用提示
        self.usage_hint = usage_hint
        # 实体id
        self.entity_id = entity_id

    def validate(self):
        self.validate_required(self.source_type, 'source_type')
        self.validate_required(self.entity_id, 'entity_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.source_type is not None:
            result['source_type'] = self.source_type
        if self.material_id is not None:
            result['material_id'] = self.material_id
        if self.url is not None:
            result['url'] = self.url
        if self.usage_hint is not None:
            result['usage_hint'] = self.usage_hint
        if self.entity_id is not None:
            result['entity_id'] = self.entity_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('source_type') is not None:
            self.source_type = m.get('source_type')
        if m.get('material_id') is not None:
            self.material_id = m.get('material_id')
        if m.get('url') is not None:
            self.url = m.get('url')
        if m.get('usage_hint') is not None:
            self.usage_hint = m.get('usage_hint')
        if m.get('entity_id') is not None:
            self.entity_id = m.get('entity_id')
        return self


class VideoOutput(TeaModel):
    def __init__(
        self,
        type: str = None,
        url: str = None,
        id: str = None,
        duration: int = None,
        expire_time: int = None,
    ):
        # 产物类型
        self.type = type
        # 可下载的视频地址
        self.url = url
        # 产物 ID
        self.id = id
        # 实际视频时长，单位秒
        self.duration = duration
        # URL 过期时间，毫秒时间戳；能确定时返回
        self.expire_time = expire_time

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.type is not None:
            result['type'] = self.type
        if self.url is not None:
            result['url'] = self.url
        if self.id is not None:
            result['id'] = self.id
        if self.duration is not None:
            result['duration'] = self.duration
        if self.expire_time is not None:
            result['expire_time'] = self.expire_time
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('type') is not None:
            self.type = m.get('type')
        if m.get('url') is not None:
            self.url = m.get('url')
        if m.get('id') is not None:
            self.id = m.get('id')
        if m.get('duration') is not None:
            self.duration = m.get('duration')
        if m.get('expire_time') is not None:
            self.expire_time = m.get('expire_time')
        return self


class AssistantExtra(TeaModel):
    def __init__(
        self,
        task_id: str = None,
        render_status: str = None,
        result_url: List[str] = None,
        sub_images: List[LongImageSegment] = None,
    ):
        # 任务id
        self.task_id = task_id
        # 生图状态
        self.render_status = render_status
        # 生图结果
        self.result_url = result_url
        # 基金长图子图列表，仅在 return_sub_images 为 true 且长图生成完成时返回。
        self.sub_images = sub_images

    def validate(self):
        if self.sub_images:
            for k in self.sub_images:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.task_id is not None:
            result['task_id'] = self.task_id
        if self.render_status is not None:
            result['render_status'] = self.render_status
        if self.result_url is not None:
            result['result_url'] = self.result_url
        result['sub_images'] = []
        if self.sub_images is not None:
            for k in self.sub_images:
                result['sub_images'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('render_status') is not None:
            self.render_status = m.get('render_status')
        if m.get('result_url') is not None:
            self.result_url = m.get('result_url')
        self.sub_images = []
        if m.get('sub_images') is not None:
            for k in m.get('sub_images'):
                temp_model = LongImageSegment()
                self.sub_images.append(temp_model.from_map(k))
        return self


class CreativeVideoAssetRef(TeaModel):
    def __init__(
        self,
        entity_id: str = None,
        material_type: str = None,
        source_type: str = None,
        path: str = None,
        name: str = None,
        size_bytes: int = None,
        duration_seconds: int = None,
        thumbnail_file_id: str = None,
    ):
        # prompt 中 @{名称,entityId} 对应的实体 ID；同一实体可跨图片、音频、视频复用。
        self.entity_id = entity_id
        # 素材类型：IMAGE、AUDIO、VIDEO。
        self.material_type = material_type
        # 素材来源：MATERIAL（素材库）、AFTS（本地上传）、URL（外部可访问地址）。OpenAPI 支持 URL，与 input_elements 一致；后端需解析/转存后再交算法。
        self.source_type = source_type
        # 由 source_type 决定：MATERIAL 传 materialId；AFTS 传 /creative/file/upload 返回的 fileId；URL 传外部可访问的绝对 http/https URL。
        self.path = path
        # 前端展示名称，不作为生成校验依据。
        self.name = name
        # 文件大小快照，单位字节；AFTS 来源必填，由前端传入。
        self.size_bytes = size_bytes
        # 音视频时长快照，单位秒；AFTS 音频、视频必填。
        self.duration_seconds = duration_seconds
        # 视频缩略图 AFTS 文件 ID，可由 /creative/file/upload 返回的 fileId 提供。
        self.thumbnail_file_id = thumbnail_file_id

    def validate(self):
        self.validate_required(self.entity_id, 'entity_id')
        self.validate_required(self.material_type, 'material_type')
        self.validate_required(self.source_type, 'source_type')
        self.validate_required(self.path, 'path')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.entity_id is not None:
            result['entity_id'] = self.entity_id
        if self.material_type is not None:
            result['material_type'] = self.material_type
        if self.source_type is not None:
            result['source_type'] = self.source_type
        if self.path is not None:
            result['path'] = self.path
        if self.name is not None:
            result['name'] = self.name
        if self.size_bytes is not None:
            result['size_bytes'] = self.size_bytes
        if self.duration_seconds is not None:
            result['duration_seconds'] = self.duration_seconds
        if self.thumbnail_file_id is not None:
            result['thumbnail_file_id'] = self.thumbnail_file_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('entity_id') is not None:
            self.entity_id = m.get('entity_id')
        if m.get('material_type') is not None:
            self.material_type = m.get('material_type')
        if m.get('source_type') is not None:
            self.source_type = m.get('source_type')
        if m.get('path') is not None:
            self.path = m.get('path')
        if m.get('name') is not None:
            self.name = m.get('name')
        if m.get('size_bytes') is not None:
            self.size_bytes = m.get('size_bytes')
        if m.get('duration_seconds') is not None:
            self.duration_seconds = m.get('duration_seconds')
        if m.get('thumbnail_file_id') is not None:
            self.thumbnail_file_id = m.get('thumbnail_file_id')
        return self


class MapStruct(TeaModel):
    def __init__(
        self,
        key: str = None,
        value: str = None,
    ):
        # 生图数量
        self.key = key
        # key对应的值
        self.value = value

    def validate(self):
        self.validate_required(self.key, 'key')
        self.validate_required(self.value, 'value')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.key is not None:
            result['key'] = self.key
        if self.value is not None:
            result['value'] = self.value
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('key') is not None:
            self.key = m.get('key')
        if m.get('value') is not None:
            self.value = m.get('value')
        return self


class CreativeMaterial(TeaModel):
    def __init__(
        self,
        product_code: str = None,
        material_id: str = None,
        material_type: str = None,
        material_form: str = None,
        parent_material_id: str = None,
        cover: bool = None,
        name: str = None,
        file_url: str = None,
        width: int = None,
        height: int = None,
        font_family: str = None,
        scene: str = None,
        material_usage: str = None,
        industry: str = None,
        publish_platforms: str = None,
        material_size_type: str = None,
        space_type: str = None,
        owner_name: str = None,
        gmt_create: str = None,
    ):
        # Creative 行业产品代码：FUND / RETAIL，查询时缺省为 RETAIL
        self.product_code = product_code
        # 素材ID
        self.material_id = material_id
        # 素材类型，如 IMAGE / ANIMATION / FONT
        self.material_type = material_type
        # 素材形式（SINGLE/PACKAGE）
        self.material_form = material_form
        # 父素材ID
        self.parent_material_id = parent_material_id
        # 是否为封面
        self.cover = cover
        # 素材名称
        self.name = name
        # 素材文件URL
        self.file_url = file_url
        # 宽度（像素）
        self.width = width
        # 高度（像素）
        self.height = height
        # 字体族名（仅 FONT 类型）
        self.font_family = font_family
        # 使用场景
        self.scene = scene
        # 素材用途：REFERENCE_STYLE=参考样式，INPUT_ELEMENT=输入元素
        self.material_usage = material_usage
        # RETAIL
        self.industry = industry
        # 投放平台，多个值使用英文逗号分隔
        self.publish_platforms = publish_platforms
        # 尺寸类型（16:9、9:16、1:1、4:3、3:4、OTHER）
        self.material_size_type = material_size_type
        # 空间类型：PERSONAL / ENTERPRISE
        self.space_type = space_type
        # 所有者名称
        self.owner_name = owner_name
        # 创建时间，格式 yyyy-MM-dd HH:mm:ss
        self.gmt_create = gmt_create

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.product_code is not None:
            result['product_code'] = self.product_code
        if self.material_id is not None:
            result['material_id'] = self.material_id
        if self.material_type is not None:
            result['material_type'] = self.material_type
        if self.material_form is not None:
            result['material_form'] = self.material_form
        if self.parent_material_id is not None:
            result['parent_material_id'] = self.parent_material_id
        if self.cover is not None:
            result['cover'] = self.cover
        if self.name is not None:
            result['name'] = self.name
        if self.file_url is not None:
            result['file_url'] = self.file_url
        if self.width is not None:
            result['width'] = self.width
        if self.height is not None:
            result['height'] = self.height
        if self.font_family is not None:
            result['font_family'] = self.font_family
        if self.scene is not None:
            result['scene'] = self.scene
        if self.material_usage is not None:
            result['material_usage'] = self.material_usage
        if self.industry is not None:
            result['industry'] = self.industry
        if self.publish_platforms is not None:
            result['publish_platforms'] = self.publish_platforms
        if self.material_size_type is not None:
            result['material_size_type'] = self.material_size_type
        if self.space_type is not None:
            result['space_type'] = self.space_type
        if self.owner_name is not None:
            result['owner_name'] = self.owner_name
        if self.gmt_create is not None:
            result['gmt_create'] = self.gmt_create
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('product_code') is not None:
            self.product_code = m.get('product_code')
        if m.get('material_id') is not None:
            self.material_id = m.get('material_id')
        if m.get('material_type') is not None:
            self.material_type = m.get('material_type')
        if m.get('material_form') is not None:
            self.material_form = m.get('material_form')
        if m.get('parent_material_id') is not None:
            self.parent_material_id = m.get('parent_material_id')
        if m.get('cover') is not None:
            self.cover = m.get('cover')
        if m.get('name') is not None:
            self.name = m.get('name')
        if m.get('file_url') is not None:
            self.file_url = m.get('file_url')
        if m.get('width') is not None:
            self.width = m.get('width')
        if m.get('height') is not None:
            self.height = m.get('height')
        if m.get('font_family') is not None:
            self.font_family = m.get('font_family')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        if m.get('material_usage') is not None:
            self.material_usage = m.get('material_usage')
        if m.get('industry') is not None:
            self.industry = m.get('industry')
        if m.get('publish_platforms') is not None:
            self.publish_platforms = m.get('publish_platforms')
        if m.get('material_size_type') is not None:
            self.material_size_type = m.get('material_size_type')
        if m.get('space_type') is not None:
            self.space_type = m.get('space_type')
        if m.get('owner_name') is not None:
            self.owner_name = m.get('owner_name')
        if m.get('gmt_create') is not None:
            self.gmt_create = m.get('gmt_create')
        return self


class Task(TeaModel):
    def __init__(
        self,
        id: str = None,
        context_id: str = None,
        status: TaskStatus = None,
        artifacts: List[Artifact] = None,
    ):
        # Unique identifier (e.g. UUID) for the task, generated by the server for a new task.
        self.id = id
        # Unique identifier (e.g. UUID) for the contextual collection of interactions (tasks and messages). Created by the A2A server.
        self.context_id = context_id
        # The current status of a Task, including state and a message.
        self.status = status
        # A set of output artifacts for a Task.
        self.artifacts = artifacts

    def validate(self):
        self.validate_required(self.id, 'id')
        self.validate_required(self.status, 'status')
        if self.status:
            self.status.validate()
        self.validate_required(self.artifacts, 'artifacts')
        if self.artifacts:
            for k in self.artifacts:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.id is not None:
            result['id'] = self.id
        if self.context_id is not None:
            result['context_id'] = self.context_id
        if self.status is not None:
            result['status'] = self.status.to_map()
        result['artifacts'] = []
        if self.artifacts is not None:
            for k in self.artifacts:
                result['artifacts'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('id') is not None:
            self.id = m.get('id')
        if m.get('context_id') is not None:
            self.context_id = m.get('context_id')
        if m.get('status') is not None:
            temp_model = TaskStatus()
            self.status = temp_model.from_map(m['status'])
        self.artifacts = []
        if m.get('artifacts') is not None:
            for k in m.get('artifacts'):
                temp_model = Artifact()
                self.artifacts.append(temp_model.from_map(k))
        return self


class FailedScript(TeaModel):
    def __init__(
        self,
        script_index: int = None,
        status: str = None,
        error_message: str = None,
    ):
        self.script_index = script_index
        self.status = status
        self.error_message = error_message

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.script_index is not None:
            result['script_index'] = self.script_index
        if self.status is not None:
            result['status'] = self.status
        if self.error_message is not None:
            result['error_message'] = self.error_message
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('script_index') is not None:
            self.script_index = m.get('script_index')
        if m.get('status') is not None:
            self.status = m.get('status')
        if m.get('error_message') is not None:
            self.error_message = m.get('error_message')
        return self


class MixScript(TeaModel):
    def __init__(
        self,
        script_index: int = None,
        summary: str = None,
        need_original: bool = None,
        direction: str = None,
        shots: List[Shot] = None,
    ):
        self.script_index = script_index
        self.summary = summary
        self.need_original = need_original
        self.direction = direction
        self.shots = shots

    def validate(self):
        if self.shots:
            for k in self.shots:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.script_index is not None:
            result['script_index'] = self.script_index
        if self.summary is not None:
            result['summary'] = self.summary
        if self.need_original is not None:
            result['need_original'] = self.need_original
        if self.direction is not None:
            result['direction'] = self.direction
        result['shots'] = []
        if self.shots is not None:
            for k in self.shots:
                result['shots'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('script_index') is not None:
            self.script_index = m.get('script_index')
        if m.get('summary') is not None:
            self.summary = m.get('summary')
        if m.get('need_original') is not None:
            self.need_original = m.get('need_original')
        if m.get('direction') is not None:
            self.direction = m.get('direction')
        self.shots = []
        if m.get('shots') is not None:
            for k in m.get('shots'):
                temp_model = Shot()
                self.shots.append(temp_model.from_map(k))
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


class ExecAntcloudMarketingagentChatCreativeRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        session_id: str = None,
        entry_type: str = None,
        prompt: str = None,
        reference_style: CreativeAssetRef = None,
        input_elements: List[CreativeAssetRef] = None,
        scene: str = None,
        width: int = None,
        height: int = None,
        extra_params: List[MapStruct] = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 会话ID，如需支持多轮对话，需要传入之前的会话ID
        self.session_id = session_id
        # 服务类型（默认IMAGE_RENDER）
        self.entry_type = entry_type
        # 表达用户意图
        self.prompt = prompt
        # 参考样式
        self.reference_style = reference_style
        # 输入元素
        self.input_elements = input_elements
        # 使用场景
        self.scene = scene
        # 生图宽度
        self.width = width
        # 生图高度
        self.height = height
        # 扩展参数
        self.extra_params = extra_params

    def validate(self):
        self.validate_required(self.prompt, 'prompt')
        if self.reference_style:
            self.reference_style.validate()
        if self.input_elements:
            for k in self.input_elements:
                if k:
                    k.validate()
        if self.extra_params:
            for k in self.extra_params:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.session_id is not None:
            result['session_id'] = self.session_id
        if self.entry_type is not None:
            result['entry_type'] = self.entry_type
        if self.prompt is not None:
            result['prompt'] = self.prompt
        if self.reference_style is not None:
            result['reference_style'] = self.reference_style.to_map()
        result['input_elements'] = []
        if self.input_elements is not None:
            for k in self.input_elements:
                result['input_elements'].append(k.to_map() if k else None)
        if self.scene is not None:
            result['scene'] = self.scene
        if self.width is not None:
            result['width'] = self.width
        if self.height is not None:
            result['height'] = self.height
        result['extra_params'] = []
        if self.extra_params is not None:
            for k in self.extra_params:
                result['extra_params'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('session_id') is not None:
            self.session_id = m.get('session_id')
        if m.get('entry_type') is not None:
            self.entry_type = m.get('entry_type')
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        if m.get('reference_style') is not None:
            temp_model = CreativeAssetRef()
            self.reference_style = temp_model.from_map(m['reference_style'])
        self.input_elements = []
        if m.get('input_elements') is not None:
            for k in m.get('input_elements'):
                temp_model = CreativeAssetRef()
                self.input_elements.append(temp_model.from_map(k))
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        if m.get('width') is not None:
            self.width = m.get('width')
        if m.get('height') is not None:
            self.height = m.get('height')
        self.extra_params = []
        if m.get('extra_params') is not None:
            for k in m.get('extra_params'):
                temp_model = MapStruct()
                self.extra_params.append(temp_model.from_map(k))
        return self


class ExecAntcloudMarketingagentChatCreativeResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        message_id: str = None,
        session_id: str = None,
        role: str = None,
        status: str = None,
        content: str = None,
        assistant_extra: AssistantExtra = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 消息ID
        self.message_id = message_id
        # 所属会话ID
        self.session_id = session_id
        # 消息角色
        self.role = role
        # 消息状态
        self.status = status
        # 消息内容
        self.content = content
        # ASSISTANT消息的额外信息
        self.assistant_extra = assistant_extra

    def validate(self):
        if self.assistant_extra:
            self.assistant_extra.validate()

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
        if self.message_id is not None:
            result['message_id'] = self.message_id
        if self.session_id is not None:
            result['session_id'] = self.session_id
        if self.role is not None:
            result['role'] = self.role
        if self.status is not None:
            result['status'] = self.status
        if self.content is not None:
            result['content'] = self.content
        if self.assistant_extra is not None:
            result['assistant_extra'] = self.assistant_extra.to_map()
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('message_id') is not None:
            self.message_id = m.get('message_id')
        if m.get('session_id') is not None:
            self.session_id = m.get('session_id')
        if m.get('role') is not None:
            self.role = m.get('role')
        if m.get('status') is not None:
            self.status = m.get('status')
        if m.get('content') is not None:
            self.content = m.get('content')
        if m.get('assistant_extra') is not None:
            temp_model = AssistantExtra()
            self.assistant_extra = temp_model.from_map(m['assistant_extra'])
        return self


class ExecAntcloudMarketingagentCreativeChatRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        session_id: str = None,
        entry_type: str = None,
        prompt: str = None,
        reference_style: CreativeAssetRef = None,
        input_elements: List[CreativeAssetRef] = None,
        scene: str = None,
        width: int = None,
        height: int = None,
        extra_params: List[MapStruct] = None,
        product_code: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 会话ID，如需支持多轮对话，需要传入之前的会话ID
        self.session_id = session_id
        # 服务类型（默认IMAGE_RENDER）
        self.entry_type = entry_type
        # 表达用户意图
        self.prompt = prompt
        # 参考样式
        self.reference_style = reference_style
        # 输入元素
        self.input_elements = input_elements
        # 使用场景
        self.scene = scene
        # 生图宽度
        self.width = width
        # 生图高度
        self.height = height
        # 额外参数
        self.extra_params = extra_params
        # 产品码
        self.product_code = product_code

    def validate(self):
        self.validate_required(self.prompt, 'prompt')
        if self.reference_style:
            self.reference_style.validate()
        if self.input_elements:
            for k in self.input_elements:
                if k:
                    k.validate()
        if self.extra_params:
            for k in self.extra_params:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.session_id is not None:
            result['session_id'] = self.session_id
        if self.entry_type is not None:
            result['entry_type'] = self.entry_type
        if self.prompt is not None:
            result['prompt'] = self.prompt
        if self.reference_style is not None:
            result['reference_style'] = self.reference_style.to_map()
        result['input_elements'] = []
        if self.input_elements is not None:
            for k in self.input_elements:
                result['input_elements'].append(k.to_map() if k else None)
        if self.scene is not None:
            result['scene'] = self.scene
        if self.width is not None:
            result['width'] = self.width
        if self.height is not None:
            result['height'] = self.height
        result['extra_params'] = []
        if self.extra_params is not None:
            for k in self.extra_params:
                result['extra_params'].append(k.to_map() if k else None)
        if self.product_code is not None:
            result['product_code'] = self.product_code
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('session_id') is not None:
            self.session_id = m.get('session_id')
        if m.get('entry_type') is not None:
            self.entry_type = m.get('entry_type')
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        if m.get('reference_style') is not None:
            temp_model = CreativeAssetRef()
            self.reference_style = temp_model.from_map(m['reference_style'])
        self.input_elements = []
        if m.get('input_elements') is not None:
            for k in m.get('input_elements'):
                temp_model = CreativeAssetRef()
                self.input_elements.append(temp_model.from_map(k))
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        if m.get('width') is not None:
            self.width = m.get('width')
        if m.get('height') is not None:
            self.height = m.get('height')
        self.extra_params = []
        if m.get('extra_params') is not None:
            for k in m.get('extra_params'):
                temp_model = MapStruct()
                self.extra_params.append(temp_model.from_map(k))
        if m.get('product_code') is not None:
            self.product_code = m.get('product_code')
        return self


class ExecAntcloudMarketingagentCreativeChatResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        message_id: str = None,
        session_id: str = None,
        role: str = None,
        status: str = None,
        content: str = None,
        assistant_extra: AssistantExtra = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 消息ID
        self.message_id = message_id
        # 所属会话ID
        self.session_id = session_id
        # 消息角色
        self.role = role
        # 消息状态
        self.status = status
        # 消息内容
        self.content = content
        # ASSISTANT消息的额外信息
        self.assistant_extra = assistant_extra

    def validate(self):
        if self.assistant_extra:
            self.assistant_extra.validate()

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
        if self.message_id is not None:
            result['message_id'] = self.message_id
        if self.session_id is not None:
            result['session_id'] = self.session_id
        if self.role is not None:
            result['role'] = self.role
        if self.status is not None:
            result['status'] = self.status
        if self.content is not None:
            result['content'] = self.content
        if self.assistant_extra is not None:
            result['assistant_extra'] = self.assistant_extra.to_map()
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('message_id') is not None:
            self.message_id = m.get('message_id')
        if m.get('session_id') is not None:
            self.session_id = m.get('session_id')
        if m.get('role') is not None:
            self.role = m.get('role')
        if m.get('status') is not None:
            self.status = m.get('status')
        if m.get('content') is not None:
            self.content = m.get('content')
        if m.get('assistant_extra') is not None:
            temp_model = AssistantExtra()
            self.assistant_extra = temp_model.from_map(m['assistant_extra'])
        return self


class QueryAntcloudMarketingagentCreativeResultRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        message_id: str = None,
        return_sub_images: bool = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 消息ID
        self.message_id = message_id
        # 是否返回基金长图的子图列表，默认 false。为 true 时，在长图生成完成后返回 assistant_extra.sub_images；不影响长图生成流程。
        self.return_sub_images = return_sub_images

    def validate(self):
        self.validate_required(self.message_id, 'message_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.message_id is not None:
            result['message_id'] = self.message_id
        if self.return_sub_images is not None:
            result['return_sub_images'] = self.return_sub_images
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('message_id') is not None:
            self.message_id = m.get('message_id')
        if m.get('return_sub_images') is not None:
            self.return_sub_images = m.get('return_sub_images')
        return self


class QueryAntcloudMarketingagentCreativeResultResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        session_id: str = None,
        message_id: str = None,
        status: str = None,
        content: str = None,
        assistant_extra: AssistantExtra = None,
        total_credit: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 会话ID
        self.session_id = session_id
        # 消息ID
        self.message_id = message_id
        # 消息状态
        self.status = status
        # 消息内容
        self.content = content
        # agent消息扩展信息
        self.assistant_extra = assistant_extra
        # 当前会话的 Credit 计费总数
        self.total_credit = total_credit

    def validate(self):
        if self.assistant_extra:
            self.assistant_extra.validate()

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
        if self.session_id is not None:
            result['session_id'] = self.session_id
        if self.message_id is not None:
            result['message_id'] = self.message_id
        if self.status is not None:
            result['status'] = self.status
        if self.content is not None:
            result['content'] = self.content
        if self.assistant_extra is not None:
            result['assistant_extra'] = self.assistant_extra.to_map()
        if self.total_credit is not None:
            result['total_credit'] = self.total_credit
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('session_id') is not None:
            self.session_id = m.get('session_id')
        if m.get('message_id') is not None:
            self.message_id = m.get('message_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        if m.get('content') is not None:
            self.content = m.get('content')
        if m.get('assistant_extra') is not None:
            temp_model = AssistantExtra()
            self.assistant_extra = temp_model.from_map(m['assistant_extra'])
        if m.get('total_credit') is not None:
            self.total_credit = m.get('total_credit')
        return self


class QueryAntcloudMarketingagentTaskCreditRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        trace_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 从问数接口返回trace_id值
        self.trace_id = trace_id

    def validate(self):
        self.validate_required(self.trace_id, 'trace_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.trace_id is not None:
            result['trace_id'] = self.trace_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('trace_id') is not None:
            self.trace_id = m.get('trace_id')
        return self


class QueryAntcloudMarketingagentTaskCreditResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        credits: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # credit消耗
        self.credits = credits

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
        if self.credits is not None:
            result['credits'] = self.credits
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('credits') is not None:
            self.credits = m.get('credits')
        return self


class QueryAntcloudMarketingagentCreativeMaterialRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        page_num: int = None,
        page_size: int = None,
        product_code: str = None,
        space_type: str = None,
        material_type: str = None,
        scene: str = None,
        material_usage: str = None,
        industry: str = None,
        publish_platforms: str = None,
        material_size_type: str = None,
        keyword: str = None,
        flatten: bool = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 页码，从1开始
        self.page_num = page_num
        # 每页条数
        self.page_size = page_size
        # Creative 行业产品代码：FUND / RETAIL，查询时缺省为 RETAIL
        self.product_code = product_code
        # 空间类型：PERSONAL / ENTERPRISE
        self.space_type = space_type
        # 素材类型，如 IMAGE / ANIMATION / FONT
        self.material_type = material_type
        # 使用场景
        self.scene = scene
        # 素材用途：REFERENCE_STYLE=参考样式，INPUT_ELEMENT=输入元素
        self.material_usage = material_usage
        # 行业
        self.industry = industry
        # 投放平台，支持多选，多个值使用英文逗号分隔
        self.publish_platforms = publish_platforms
        # 尺寸类型（16:9、9:16、1:1、4:3、3:4、OTHER）
        self.material_size_type = material_size_type
        # 搜索关键词
        self.keyword = keyword
        # 是否平铺展示（true 时展开素材包子素材，不返回素材包父记录）
        self.flatten = flatten

    def validate(self):
        pass

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.page_num is not None:
            result['page_num'] = self.page_num
        if self.page_size is not None:
            result['page_size'] = self.page_size
        if self.product_code is not None:
            result['product_code'] = self.product_code
        if self.space_type is not None:
            result['space_type'] = self.space_type
        if self.material_type is not None:
            result['material_type'] = self.material_type
        if self.scene is not None:
            result['scene'] = self.scene
        if self.material_usage is not None:
            result['material_usage'] = self.material_usage
        if self.industry is not None:
            result['industry'] = self.industry
        if self.publish_platforms is not None:
            result['publish_platforms'] = self.publish_platforms
        if self.material_size_type is not None:
            result['material_size_type'] = self.material_size_type
        if self.keyword is not None:
            result['keyword'] = self.keyword
        if self.flatten is not None:
            result['flatten'] = self.flatten
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('page_num') is not None:
            self.page_num = m.get('page_num')
        if m.get('page_size') is not None:
            self.page_size = m.get('page_size')
        if m.get('product_code') is not None:
            self.product_code = m.get('product_code')
        if m.get('space_type') is not None:
            self.space_type = m.get('space_type')
        if m.get('material_type') is not None:
            self.material_type = m.get('material_type')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        if m.get('material_usage') is not None:
            self.material_usage = m.get('material_usage')
        if m.get('industry') is not None:
            self.industry = m.get('industry')
        if m.get('publish_platforms') is not None:
            self.publish_platforms = m.get('publish_platforms')
        if m.get('material_size_type') is not None:
            self.material_size_type = m.get('material_size_type')
        if m.get('keyword') is not None:
            self.keyword = m.get('keyword')
        if m.get('flatten') is not None:
            self.flatten = m.get('flatten')
        return self


class QueryAntcloudMarketingagentCreativeMaterialResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        total_count: int = None,
        page_num: int = None,
        page_size: int = None,
        page_count: int = None,
        materials: List[CreativeMaterial] = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 总记录数
        self.total_count = total_count
        # 当前页码
        self.page_num = page_num
        # 每页条数
        self.page_size = page_size
        # 总页数
        self.page_count = page_count
        # 当前页素材列表
        self.materials = materials

    def validate(self):
        if self.materials:
            for k in self.materials:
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
        if self.total_count is not None:
            result['total_count'] = self.total_count
        if self.page_num is not None:
            result['page_num'] = self.page_num
        if self.page_size is not None:
            result['page_size'] = self.page_size
        if self.page_count is not None:
            result['page_count'] = self.page_count
        result['materials'] = []
        if self.materials is not None:
            for k in self.materials:
                result['materials'].append(k.to_map() if k else None)
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('total_count') is not None:
            self.total_count = m.get('total_count')
        if m.get('page_num') is not None:
            self.page_num = m.get('page_num')
        if m.get('page_size') is not None:
            self.page_size = m.get('page_size')
        if m.get('page_count') is not None:
            self.page_count = m.get('page_count')
        self.materials = []
        if m.get('materials') is not None:
            for k in m.get('materials'):
                temp_model = CreativeMaterial()
                self.materials.append(temp_model.from_map(k))
        return self


class ExecAntcloudMarketingagentCreativeVideoRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        prompt: str = None,
        input_elements: List[CreativeAssetRef] = None,
        model: str = None,
        scene: str = None,
        ratio: str = None,
        duration: int = None,
        resolution: int = None,
        generate_audio: bool = None,
        expand_script: bool = None,
        generate_subtitle: bool = None,
        media_refs: List[CreativeVideoAssetRef] = None,
        fancy_text: bool = None,
        video_style: str = None,
        voice_persona: str = None,
        bgm_mode: str = None,
        bgm_style: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 视频描述，文生视频、图生视频均不能为空
        self.prompt = prompt
        # 参考图片，最多 5 张；不传或空数组表示文生视频
        self.input_elements = input_elements
        # 模型标识，不传使用服务端默认模型；可用值需与上游确认
        self.model = model
        # STORE_VISIT_VIDEO：探店视频；PRODUCT_PROMOTION_VIDEO：带货视频
        self.scene = scene
        # 支持 9:16、1:1、16:9、4:3、3:4，默认 9:16
        self.ratio = ratio
        # 视频时长，单位秒，4～30 的整数，默认 15
        self.duration = duration
        # 分辨率，支持 480、720、1080，默认 720
        self.resolution = resolution
        # 是否生成音频，默认 true
        self.generate_audio = generate_audio
        # 是否扩写脚本，默认true
        self.expand_script = expand_script
        # 是否生成字幕，默认 true
        self.generate_subtitle = generate_subtitle
        # 统一多模态参考素材；entity_id 与 prompt 中 @{名称,entityId} 对应。source_type 支持 MATERIAL、AFTS、URL；URL 时 path 传外部可访问的绝对 URL，与 input_elements 的外部 URL 用法一致。后端需校验 URL 并解析/转存供算法访问。与 input_elements 不可同时非空；支持图片、音频、视频及跨模态实体绑定。纯音频输入不支持，音频+视频可用。
        self.media_refs = media_refs
        # 是否开启花字
        self.fancy_text = fancy_text
        # 视频风格，可选值为 AI_RECOMMEND（AI推荐，默认）、FOOD_BLOGGER（美食博主风）、LIFE_RECORD（生活记录风）、QUALITY_STORE_VISIT（品质探店风）。
        self.video_style = video_style
        # 配音人设，可选值为 AI_RECOMMEND（AI推荐，默认）、LIVELY_FEMALE（活泼小姐姐）、WARM_FEMALE（温暖女声）、STEADY_MALE（沉稳男声）。
        self.voice_persona = voice_persona
        # 背景音乐模式，支持 AI_RECOMMEND（AI 推荐，默认）、NONE（无背景音乐）和 CUSTOM（指定风格）。CUSTOM 时必须传 bgm_style，其余模式不能传 bgm_style。
        self.bgm_mode = bgm_mode
        # 背景音乐风格，仅在 bgm_mode 为 CUSTOM 时必填。支持 LIGHT_WARM（轻快温暖）、FRESH_NATURAL（清新自然）、ENERGETIC（活力动感）、SOOTHING（舒缓治愈）、QUALITY_ATMOSPHERE（质感氛围）。
        self.bgm_style = bgm_style

    def validate(self):
        self.validate_required(self.prompt, 'prompt')
        if self.input_elements:
            for k in self.input_elements:
                if k:
                    k.validate()
        if self.media_refs:
            for k in self.media_refs:
                if k:
                    k.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.prompt is not None:
            result['prompt'] = self.prompt
        result['input_elements'] = []
        if self.input_elements is not None:
            for k in self.input_elements:
                result['input_elements'].append(k.to_map() if k else None)
        if self.model is not None:
            result['model'] = self.model
        if self.scene is not None:
            result['scene'] = self.scene
        if self.ratio is not None:
            result['ratio'] = self.ratio
        if self.duration is not None:
            result['duration'] = self.duration
        if self.resolution is not None:
            result['resolution'] = self.resolution
        if self.generate_audio is not None:
            result['generate_audio'] = self.generate_audio
        if self.expand_script is not None:
            result['expand_script'] = self.expand_script
        if self.generate_subtitle is not None:
            result['generate_subtitle'] = self.generate_subtitle
        result['media_refs'] = []
        if self.media_refs is not None:
            for k in self.media_refs:
                result['media_refs'].append(k.to_map() if k else None)
        if self.fancy_text is not None:
            result['fancy_text'] = self.fancy_text
        if self.video_style is not None:
            result['video_style'] = self.video_style
        if self.voice_persona is not None:
            result['voice_persona'] = self.voice_persona
        if self.bgm_mode is not None:
            result['bgm_mode'] = self.bgm_mode
        if self.bgm_style is not None:
            result['bgm_style'] = self.bgm_style
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        self.input_elements = []
        if m.get('input_elements') is not None:
            for k in m.get('input_elements'):
                temp_model = CreativeAssetRef()
                self.input_elements.append(temp_model.from_map(k))
        if m.get('model') is not None:
            self.model = m.get('model')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        if m.get('ratio') is not None:
            self.ratio = m.get('ratio')
        if m.get('duration') is not None:
            self.duration = m.get('duration')
        if m.get('resolution') is not None:
            self.resolution = m.get('resolution')
        if m.get('generate_audio') is not None:
            self.generate_audio = m.get('generate_audio')
        if m.get('expand_script') is not None:
            self.expand_script = m.get('expand_script')
        if m.get('generate_subtitle') is not None:
            self.generate_subtitle = m.get('generate_subtitle')
        self.media_refs = []
        if m.get('media_refs') is not None:
            for k in m.get('media_refs'):
                temp_model = CreativeVideoAssetRef()
                self.media_refs.append(temp_model.from_map(k))
        if m.get('fancy_text') is not None:
            self.fancy_text = m.get('fancy_text')
        if m.get('video_style') is not None:
            self.video_style = m.get('video_style')
        if m.get('voice_persona') is not None:
            self.voice_persona = m.get('voice_persona')
        if m.get('bgm_mode') is not None:
            self.bgm_mode = m.get('bgm_mode')
        if m.get('bgm_style') is not None:
            self.bgm_style = m.get('bgm_style')
        return self


class ExecAntcloudMarketingagentCreativeVideoResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 本服务分配的稳定任务 ID，用于查询
        self.task_id = task_id
        # 视频任务状态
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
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
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class QueryAntcloudMarketingagentCreativeVideoRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        task_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 创建接口返回的任务 ID
        self.task_id = task_id

    def validate(self):
        self.validate_required(self.task_id, 'task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.task_id is not None:
            result['task_id'] = self.task_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        return self


class QueryAntcloudMarketingagentCreativeVideoResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
        outputs: List[VideoOutput] = None,
        script: str = None,
        credits: str = None,
        error_message: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 视频任务 ID
        self.task_id = task_id
        # PENDING、PROCESSING、COMPLETED、FAILED
        self.status = status
        # 视频产物列表
        self.outputs = outputs
        # 扩写后的脚本，上游提供时返回
        self.script = script
        # 视频耗费credits
        self.credits = credits
        # 任务失败原因
        self.error_message = error_message

    def validate(self):
        if self.outputs:
            for k in self.outputs:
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
        if self.status is not None:
            result['status'] = self.status
        result['outputs'] = []
        if self.outputs is not None:
            for k in self.outputs:
                result['outputs'].append(k.to_map() if k else None)
        if self.script is not None:
            result['script'] = self.script
        if self.credits is not None:
            result['credits'] = self.credits
        if self.error_message is not None:
            result['error_message'] = self.error_message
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
        self.outputs = []
        if m.get('outputs') is not None:
            for k in m.get('outputs'):
                temp_model = VideoOutput()
                self.outputs.append(temp_model.from_map(k))
        if m.get('script') is not None:
            self.script = m.get('script')
        if m.get('credits') is not None:
            self.credits = m.get('credits')
        if m.get('error_message') is not None:
            self.error_message = m.get('error_message')
        return self


class ExecAntcloudMarketingagentCreativeImageeditRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        product_code: str = None,
        segment_version_id: str = None,
        prompt: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 产品代码，当前仅支持 FUND（基金）。
        self.product_code = product_code
        # 来源子图成功版本 ID，必须属于当前调用用户及租户；可使用子图列表中的成功版本或上一轮编辑成功返回的新版本。
        self.segment_version_id = segment_version_id
        # 本轮图片修改要求，不能为空。源图和输出宽高由服务端根据来源版本解析。
        self.prompt = prompt

    def validate(self):
        self.validate_required(self.product_code, 'product_code')
        self.validate_required(self.segment_version_id, 'segment_version_id')
        self.validate_required(self.prompt, 'prompt')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.product_code is not None:
            result['product_code'] = self.product_code
        if self.segment_version_id is not None:
            result['segment_version_id'] = self.segment_version_id
        if self.prompt is not None:
            result['prompt'] = self.prompt
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('product_code') is not None:
            self.product_code = m.get('product_code')
        if m.get('segment_version_id') is not None:
            self.segment_version_id = m.get('segment_version_id')
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        return self


class ExecAntcloudMarketingagentCreativeImageeditResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        message_id: str = None,
        segment_version_id: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 本次子图编辑任务的独立消息 ID，用于调用子图编辑查询接口获取进度和结果。
        self.message_id = message_id
        # 本次编辑新建的版本 ID。任务提交成功不代表图片生成成功；查询确认成功后可作为下一轮修改来源。
        self.segment_version_id = segment_version_id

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
        if self.message_id is not None:
            result['message_id'] = self.message_id
        if self.segment_version_id is not None:
            result['segment_version_id'] = self.segment_version_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('message_id') is not None:
            self.message_id = m.get('message_id')
        if m.get('segment_version_id') is not None:
            self.segment_version_id = m.get('segment_version_id')
        return self


class QueryAntcloudMarketingagentCreativeImageeditRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        message_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 子图编辑接口返回的独立消息 ID，必须属于当前调用用户及租户。
        self.message_id = message_id

    def validate(self):
        self.validate_required(self.message_id, 'message_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.message_id is not None:
            result['message_id'] = self.message_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('message_id') is not None:
            self.message_id = m.get('message_id')
        return self


class QueryAntcloudMarketingagentCreativeImageeditResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        message_id: str = None,
        segment_version_id: str = None,
        status: str = None,
        result_url: str = None,
        fail_reason: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 本次子图编辑任务的独立消息 ID。
        self.message_id = message_id
        # 本次编辑生成的新版本 ID，任务成功后可作为下一轮编辑的来源版本。
        self.segment_version_id = segment_version_id
        # 任务状态：PROCESSING（处理中）、COMPLETED（成功）、FAILED（失败）。查询接口调用成功不代表任务生成成功。
        self.status = status
        # 编辑成功后的图片地址，仅在 status 为 COMPLETED 时返回。
        self.result_url = result_url
        # 编辑失败原因，在 status 为 FAILED 时返回。
        self.fail_reason = fail_reason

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
        if self.message_id is not None:
            result['message_id'] = self.message_id
        if self.segment_version_id is not None:
            result['segment_version_id'] = self.segment_version_id
        if self.status is not None:
            result['status'] = self.status
        if self.result_url is not None:
            result['result_url'] = self.result_url
        if self.fail_reason is not None:
            result['fail_reason'] = self.fail_reason
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('message_id') is not None:
            self.message_id = m.get('message_id')
        if m.get('segment_version_id') is not None:
            self.segment_version_id = m.get('segment_version_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        if m.get('result_url') is not None:
            self.result_url = m.get('result_url')
        if m.get('fail_reason') is not None:
            self.fail_reason = m.get('fail_reason')
        return self


class ExecAntcloudMarketingagentFileUploadRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # string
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
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        return self


class ExecAntcloudMarketingagentFileUploadResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        file_id: str = None,
        oss_file_path: str = None,
        access_url: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 上传后的 AFTS 文件 ID
        self.file_id = file_id
        # OSS 对象路径
        self.oss_file_path = oss_file_path
        # 图片访问地址，可用于视频生成 input_elements[].url
        self.access_url = access_url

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
        if self.oss_file_path is not None:
            result['oss_file_path'] = self.oss_file_path
        if self.access_url is not None:
            result['access_url'] = self.access_url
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
        if m.get('oss_file_path') is not None:
            self.oss_file_path = m.get('oss_file_path')
        if m.get('access_url') is not None:
            self.access_url = m.get('access_url')
        return self


class ExecAntcloudMarketingagentCreativeScriptRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        prompt: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 待扩写的原始脚本或简要描述，复用现有文生视频的脚本扩写逻辑
        self.prompt = prompt

    def validate(self):
        self.validate_required(self.prompt, 'prompt')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.prompt is not None:
            result['prompt'] = self.prompt
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        return self


class ExecAntcloudMarketingagentCreativeScriptResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 脚本扩写任务标识，用于查询扩写任务
        self.task_id = task_id
        # 脚本扩写任务状态，沿用现有任务状态体系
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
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
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class QueryAntcloudMarketingagentCreativeScriptRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        task_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 发起脚本扩写接口返回的任务标识
        self.task_id = task_id

    def validate(self):
        self.validate_required(self.task_id, 'task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.task_id is not None:
            result['task_id'] = self.task_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        return self


class QueryAntcloudMarketingagentCreativeScriptResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
        expanded_script: str = None,
        error_code: str = None,
        error_message: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 脚本扩写任务标识，用于查询扩写任务
        self.task_id = task_id
        # 脚本扩写任务状态，沿用现有任务状态体系
        self.status = status
        # 扩写后的脚本文本，任务成功时返回
        self.expanded_script = expanded_script
        # 脚本扩写任务失败码，失败时返回
        self.error_code = error_code
        # 脚本扩写任务失败原因，失败时返回
        self.error_message = error_message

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
        if self.expanded_script is not None:
            result['expanded_script'] = self.expanded_script
        if self.error_code is not None:
            result['error_code'] = self.error_code
        if self.error_message is not None:
            result['error_message'] = self.error_message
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
        if m.get('expanded_script') is not None:
            self.expanded_script = m.get('expanded_script')
        if m.get('error_code') is not None:
            self.error_code = m.get('error_code')
        if m.get('error_message') is not None:
            self.error_message = m.get('error_message')
        return self


class ExecAntcloudMarketingagentCreativeScriptexpandRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        prompt: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 待扩写的原始脚本或简要描述
        self.prompt = prompt

    def validate(self):
        self.validate_required(self.prompt, 'prompt')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.prompt is not None:
            result['prompt'] = self.prompt
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        return self


class ExecAntcloudMarketingagentCreativeScriptexpandResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 脚本扩写任务标识，用于查询
        self.task_id = task_id
        # 脚本扩写任务状态，沿用现有任务状态体系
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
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
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class QueryAntcloudMarketingagentCreativeScriptexpandRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        task_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 发起脚本扩写接口返回的任务标识
        self.task_id = task_id

    def validate(self):
        self.validate_required(self.task_id, 'task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.task_id is not None:
            result['task_id'] = self.task_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        return self


class QueryAntcloudMarketingagentCreativeScriptexpandResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
        expanded_script: str = None,
        error_code: str = None,
        error_message: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 脚本扩写任务标识，用于查询
        self.task_id = task_id
        # 脚本扩写任务状态
        self.status = status
        # 扩写后的脚本文本，成功时返回
        self.expanded_script = expanded_script
        # 任务失败码，失败时返回
        self.error_code = error_code
        # 任务失败原因，失败时返回
        self.error_message = error_message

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
        if self.expanded_script is not None:
            result['expanded_script'] = self.expanded_script
        if self.error_code is not None:
            result['error_code'] = self.error_code
        if self.error_message is not None:
            result['error_message'] = self.error_message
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
        if m.get('expanded_script') is not None:
            self.expanded_script = m.get('expanded_script')
        if m.get('error_code') is not None:
            self.error_code = m.get('error_code')
        if m.get('error_message') is not None:
            self.error_message = m.get('error_message')
        return self


class QueryAntcloudMarketingagentCreativeTemplateRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        template_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 模板素材ID，对应creative_material.material_id；仅支持当前租户有权访问的图片或视频参考模板
        self.template_id = template_id

    def validate(self):
        self.validate_required(self.template_id, 'template_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.template_id is not None:
            result['template_id'] = self.template_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('template_id') is not None:
            self.template_id = m.get('template_id')
        return self


class QueryAntcloudMarketingagentCreativeTemplateResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        template_prompt: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 模板提示词，前端可据此回填生成输入
        self.template_prompt = template_prompt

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
        if self.template_prompt is not None:
            result['template_prompt'] = self.template_prompt
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('template_prompt') is not None:
            self.template_prompt = m.get('template_prompt')
        return self


class ExecAntcloudMarketingagentCreativeStoryboardRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        prompt: str = None,
        video_model: str = None,
        ratio: str = None,
        resolution: int = None,
        media_refs: CreativeAssetRef = None,
        session_id: str = None,
        canvas_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # string
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 拆解要求
        self.prompt = prompt
        # 模型
        self.video_model = video_model
        # 画幅
        self.ratio = ratio
        # 分辨率
        self.resolution = resolution
        # 原视频+替换图片
        self.media_refs = media_refs
        # 会话ID
        self.session_id = session_id
        # 画布ID
        self.canvas_id = canvas_id

    def validate(self):
        self.validate_required(self.file_id, 'file_id')
        self.validate_required(self.prompt, 'prompt')
        self.validate_required(self.media_refs, 'media_refs')
        if self.media_refs:
            self.media_refs.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.prompt is not None:
            result['prompt'] = self.prompt
        if self.video_model is not None:
            result['video_model'] = self.video_model
        if self.ratio is not None:
            result['ratio'] = self.ratio
        if self.resolution is not None:
            result['resolution'] = self.resolution
        if self.media_refs is not None:
            result['media_refs'] = self.media_refs.to_map()
        if self.session_id is not None:
            result['session_id'] = self.session_id
        if self.canvas_id is not None:
            result['canvas_id'] = self.canvas_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        if m.get('video_model') is not None:
            self.video_model = m.get('video_model')
        if m.get('ratio') is not None:
            self.ratio = m.get('ratio')
        if m.get('resolution') is not None:
            self.resolution = m.get('resolution')
        if m.get('media_refs') is not None:
            temp_model = CreativeAssetRef()
            self.media_refs = temp_model.from_map(m['media_refs'])
        if m.get('session_id') is not None:
            self.session_id = m.get('session_id')
        if m.get('canvas_id') is not None:
            self.canvas_id = m.get('canvas_id')
        return self


class ExecAntcloudMarketingagentCreativeStoryboardResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        session_id: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 拆解任务ID
        self.task_id = task_id
        # 会话ID，需要回传
        self.session_id = session_id
        # PROCESSING受理成功/FAILED参数被拒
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
        if self.session_id is not None:
            result['session_id'] = self.session_id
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
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('session_id') is not None:
            self.session_id = m.get('session_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class QueryAntcloudMarketingagentCreativeStoryboardRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        task_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # string
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 拆解任务id
        self.task_id = task_id

    def validate(self):
        self.validate_required(self.file_id, 'file_id')
        self.validate_required(self.task_id, 'task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.task_id is not None:
            result['task_id'] = self.task_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        return self


class QueryAntcloudMarketingagentCreativeStoryboardResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
        episode_id: str = None,
        analysis_detail: str = None,
        original_storyboards: str = None,
        new_storyboard_script: str = None,
        current_credit: int = None,
        credit_status: str = None,
        task_duration_seconds: int = None,
        error_message: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 任务id回显
        self.task_id = task_id
        # PROCESSING/COMPLETED/FAILED
        self.status = status
        # 剧集id
        self.episode_id = episode_id
        # 拆解详情
        self.analysis_detail = analysis_detail
        # 原片分镜
        self.original_storyboards = original_storyboards
        # 新分镜脚本
        self.new_storyboard_script = new_storyboard_script
        # 本阶段费用
        self.current_credit = current_credit
        # COMPLETE / PENDING / MISSING_USAGE / INVALID_USAGE / NOT_BILLABLE
        self.credit_status = credit_status
        # 终态任务耗时（秒）
        self.task_duration_seconds = task_duration_seconds
        # FAILED 时返回的失败原因（脱敏文案）
        self.error_message = error_message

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
        if self.episode_id is not None:
            result['episode_id'] = self.episode_id
        if self.analysis_detail is not None:
            result['analysis_detail'] = self.analysis_detail
        if self.original_storyboards is not None:
            result['original_storyboards'] = self.original_storyboards
        if self.new_storyboard_script is not None:
            result['new_storyboard_script'] = self.new_storyboard_script
        if self.current_credit is not None:
            result['current_credit'] = self.current_credit
        if self.credit_status is not None:
            result['credit_status'] = self.credit_status
        if self.task_duration_seconds is not None:
            result['task_duration_seconds'] = self.task_duration_seconds
        if self.error_message is not None:
            result['error_message'] = self.error_message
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
        if m.get('episode_id') is not None:
            self.episode_id = m.get('episode_id')
        if m.get('analysis_detail') is not None:
            self.analysis_detail = m.get('analysis_detail')
        if m.get('original_storyboards') is not None:
            self.original_storyboards = m.get('original_storyboards')
        if m.get('new_storyboard_script') is not None:
            self.new_storyboard_script = m.get('new_storyboard_script')
        if m.get('current_credit') is not None:
            self.current_credit = m.get('current_credit')
        if m.get('credit_status') is not None:
            self.credit_status = m.get('credit_status')
        if m.get('task_duration_seconds') is not None:
            self.task_duration_seconds = m.get('task_duration_seconds')
        if m.get('error_message') is not None:
            self.error_message = m.get('error_message')
        return self


class ExecAntcloudMarketingagentCreativeRemakeRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        storyboard_message_id: str = None,
        new_storyboard_script: str = None,
        session_id: str = None,
        canvas_id: str = None,
        prompt: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # string
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 阶段一 task_id（= 阶段一 messageId），后端据此反查阶段一全部快照
        self.storyboard_message_id = storyboard_message_id
        # 用户编辑后的新分镜脚本（纯字符串）；
        self.new_storyboard_script = new_storyboard_script
        # 拆解返回的会话id
        self.session_id = session_id
        # 画布id
        self.canvas_id = canvas_id
        # 本轮 USER 消息展示文案
        self.prompt = prompt

    def validate(self):
        self.validate_required(self.file_id, 'file_id')
        self.validate_required(self.storyboard_message_id, 'storyboard_message_id')
        self.validate_required(self.new_storyboard_script, 'new_storyboard_script')
        self.validate_required(self.session_id, 'session_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.storyboard_message_id is not None:
            result['storyboard_message_id'] = self.storyboard_message_id
        if self.new_storyboard_script is not None:
            result['new_storyboard_script'] = self.new_storyboard_script
        if self.session_id is not None:
            result['session_id'] = self.session_id
        if self.canvas_id is not None:
            result['canvas_id'] = self.canvas_id
        if self.prompt is not None:
            result['prompt'] = self.prompt
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('storyboard_message_id') is not None:
            self.storyboard_message_id = m.get('storyboard_message_id')
        if m.get('new_storyboard_script') is not None:
            self.new_storyboard_script = m.get('new_storyboard_script')
        if m.get('session_id') is not None:
            self.session_id = m.get('session_id')
        if m.get('canvas_id') is not None:
            self.canvas_id = m.get('canvas_id')
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        return self


class ExecAntcloudMarketingagentCreativeRemakeResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 生视频任务id（内部 messageId
        self.task_id = task_id
        # PROCESSING / FAILED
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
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
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class QueryAntcloudMarketingagentCreativeRemakeRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        task_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # string
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 生视频返回的task_id回传
        self.task_id = task_id

    def validate(self):
        self.validate_required(self.file_id, 'file_id')
        self.validate_required(self.task_id, 'task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.task_id is not None:
            result['task_id'] = self.task_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        return self


class QueryAntcloudMarketingagentCreativeRemakeResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
        outputs: VideoOutput = None,
        current_credit: int = None,
        credit_status: str = None,
        task_duration_seconds: int = None,
        error_message: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 任务id回显
        self.task_id = task_id
        # PROCESSING / COMPLETED / FAILED
        self.status = status
        # 视频产物列表，COMPLETED 时返回非空列表。
        self.outputs = outputs
        # 本阶段视频费用
        self.current_credit = current_credit
        # COMPLETE / PENDING / MISSING_USAGE / INVALID_USAGE / NOT_BILLABLE
        self.credit_status = credit_status
        # 终态耗时（秒）
        self.task_duration_seconds = task_duration_seconds
        # FAILED 时返回的失败原因（脱敏文案）；
        self.error_message = error_message

    def validate(self):
        if self.outputs:
            self.outputs.validate()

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
        if self.outputs is not None:
            result['outputs'] = self.outputs.to_map()
        if self.current_credit is not None:
            result['current_credit'] = self.current_credit
        if self.credit_status is not None:
            result['credit_status'] = self.credit_status
        if self.task_duration_seconds is not None:
            result['task_duration_seconds'] = self.task_duration_seconds
        if self.error_message is not None:
            result['error_message'] = self.error_message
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
        if m.get('outputs') is not None:
            temp_model = VideoOutput()
            self.outputs = temp_model.from_map(m['outputs'])
        if m.get('current_credit') is not None:
            self.current_credit = m.get('current_credit')
        if m.get('credit_status') is not None:
            self.credit_status = m.get('credit_status')
        if m.get('task_duration_seconds') is not None:
            self.task_duration_seconds = m.get('task_duration_seconds')
        if m.get('error_message') is not None:
            self.error_message = m.get('error_message')
        return self


class PushAntcloudMarketingagentCreativeMaterialRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        product_code: str = None,
        material_usage: str = None,
        material_form: str = None,
        material_type: str = None,
        space_type: str = None,
        duration_seconds: str = None,
        name: str = None,
        scene: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # string
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 产品类型
        self.product_code = product_code
        # 素材用途，必填，二选一。INPUT_ELEMENT（输入元素）用于登记创作时直接使用的素材，例如商品原图。REFERENCE_STYLE（参考样式）用于登记供创作时参考风格或构图的素材，例如参考海报。
        self.material_usage = material_usage
        # 固定传 SINGLE，每次登记一个文件。
        self.material_form = material_form
        # 素材文件类型，须与上传文件的扩展名匹配。可选 IMAGE（图片）、VIDEO（视频）、FONT（字体）、ANIMATION（动画）、AUDIO（音频）。
        self.material_type = material_type
        # 素材登记的目标空间。可选 PERSONAL（个人空间）、ENTERPRISE（企业空间）、PLATFORM（平台空间）。写入企业空间或平台空间需具备对应空间的素材管理权限。
        self.space_type = space_type
        # 后续要做 AI 解析就要传,单文件音视频时长
        self.duration_seconds = duration_seconds
        # 素材名， 不传用文件名
        self.name = name
        # 素材使用场景，可省略。填写时选一个编码。
        # 图片与营销场景可选 PRODUCT_IMAGE（商品主图）、PRODUCT_DETAIL_IMAGE（商品详情图）、PRODUCT_ORIGINAL_IMAGE（商品原图）、BANNER（横幅／店招）、SHORT_VIDEO_COVER（自媒体封面）、POSTER（海报／营销活动图）、DIGITAL_HUMAN_IMAGE（数字人形象）、STORE_LOGO（店招／标志）、VIDEO_STICKER（直播贴片）、IMG_OPT（图片优化）。
        # 基金长图与卡片可选 FUND_LONG_IMAGE（基金长图）、SHELF_CARD（货架卡）、FULL_SCREEN_CARD（霸屏卡）、DIRECT_CARD（直达卡）。
        # 视频业务场景可选 GENERAL_VIDEO（通用视频，兼容 GENERAL）、STORE_PROMOTION_VIDEO（门店推广视频，兼容 STORE_PROMO）、PROMOTION_CAMPAIGN_VIDEO（营销活动视频，兼容 SALE_EVENT）、STORE_VISIT_VIDEO（探店视频，兼容 STORE_VISIT）、PRODUCT_PROMOTION_VIDEO（商品推广视频，兼容 PRODUCT_PROMO）。
        # 其他取值有 FONT（字体）、AUDIO（音频）、VIDEO（视频）、IP_IMAGE（IP 形象）、BRAND_VI（品牌视觉识别）、QR_CODE（二维码）、OTHER（其他）。
        self.scene = scene

    def validate(self):
        self.validate_required(self.file_id, 'file_id')
        self.validate_required(self.product_code, 'product_code')
        self.validate_required(self.material_usage, 'material_usage')
        self.validate_required(self.material_form, 'material_form')
        self.validate_required(self.material_type, 'material_type')
        self.validate_required(self.space_type, 'space_type')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.product_code is not None:
            result['product_code'] = self.product_code
        if self.material_usage is not None:
            result['material_usage'] = self.material_usage
        if self.material_form is not None:
            result['material_form'] = self.material_form
        if self.material_type is not None:
            result['material_type'] = self.material_type
        if self.space_type is not None:
            result['space_type'] = self.space_type
        if self.duration_seconds is not None:
            result['duration_seconds'] = self.duration_seconds
        if self.name is not None:
            result['name'] = self.name
        if self.scene is not None:
            result['scene'] = self.scene
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('product_code') is not None:
            self.product_code = m.get('product_code')
        if m.get('material_usage') is not None:
            self.material_usage = m.get('material_usage')
        if m.get('material_form') is not None:
            self.material_form = m.get('material_form')
        if m.get('material_type') is not None:
            self.material_type = m.get('material_type')
        if m.get('space_type') is not None:
            self.space_type = m.get('space_type')
        if m.get('duration_seconds') is not None:
            self.duration_seconds = m.get('duration_seconds')
        if m.get('name') is not None:
            self.name = m.get('name')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        return self


class PushAntcloudMarketingagentCreativeMaterialResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        material_id: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 素材id
        self.material_id = material_id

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
        if self.material_id is not None:
            result['material_id'] = self.material_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('material_id') is not None:
            self.material_id = m.get('material_id')
        return self


class ExecAntcloudMarketingagentTemplateAnalysisRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        material_id: str = None,
        request_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # string
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 视频素材id
        self.material_id = material_id
        # 本次操作幂等键，最多64字符
        self.request_id = request_id

    def validate(self):
        self.validate_required(self.file_id, 'file_id')
        self.validate_required(self.material_id, 'material_id')
        self.validate_required(self.request_id, 'request_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.material_id is not None:
            result['material_id'] = self.material_id
        if self.request_id is not None:
            result['request_id'] = self.request_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('material_id') is not None:
            self.material_id = m.get('material_id')
        if m.get('request_id') is not None:
            self.request_id = m.get('request_id')
        return self


class ExecAntcloudMarketingagentTemplateAnalysisResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 任务id
        self.task_id = task_id
        # PROCESSING（受理成功）/ FAILED（参数被拒）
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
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
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class QueryAntcloudMarketingagentTemplateAnalysisRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        task_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # string
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 任务id
        self.task_id = task_id

    def validate(self):
        self.validate_required(self.file_id, 'file_id')
        self.validate_required(self.task_id, 'task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.task_id is not None:
            result['task_id'] = self.task_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        return self


class QueryAntcloudMarketingagentTemplateAnalysisResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
        analysis_detail: str = None,
        original_storyboards: str = None,
        new_storyboard_script: str = None,
        current_credit: int = None,
        credit_status: str = None,
        error_message: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 任务id回显
        self.task_id = task_id
        # PENDING / PROCESSING / COMPLETED / FAILED
        self.status = status
        # 拆解详情
        self.analysis_detail = analysis_detail
        # 原片逐镜拆解
        self.original_storyboards = original_storyboards
        # 新分镜脚本
        self.new_storyboard_script = new_storyboard_script
        # 本次费用
        self.current_credit = current_credit
        # COMPLETE / PENDING / MISSING_USAGE / INVALID_USAGE / NOT_BILLABLE
        self.credit_status = credit_status
        # FAILED 时返回的脱敏失败文案
        self.error_message = error_message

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
        if self.analysis_detail is not None:
            result['analysis_detail'] = self.analysis_detail
        if self.original_storyboards is not None:
            result['original_storyboards'] = self.original_storyboards
        if self.new_storyboard_script is not None:
            result['new_storyboard_script'] = self.new_storyboard_script
        if self.current_credit is not None:
            result['current_credit'] = self.current_credit
        if self.credit_status is not None:
            result['credit_status'] = self.credit_status
        if self.error_message is not None:
            result['error_message'] = self.error_message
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
        if m.get('analysis_detail') is not None:
            self.analysis_detail = m.get('analysis_detail')
        if m.get('original_storyboards') is not None:
            self.original_storyboards = m.get('original_storyboards')
        if m.get('new_storyboard_script') is not None:
            self.new_storyboard_script = m.get('new_storyboard_script')
        if m.get('current_credit') is not None:
            self.current_credit = m.get('current_credit')
        if m.get('credit_status') is not None:
            self.credit_status = m.get('credit_status')
        if m.get('error_message') is not None:
            self.error_message = m.get('error_message')
        return self


class ExecAntcloudMarketingagentVideoStoryboardRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        prompt: str = None,
        video_model: str = None,
        ratio: str = None,
        resolution: int = None,
        media_refs: List[CreativeVideoAssetRef] = None,
        session_id: str = None,
        origin_video: CreativeVideoAssetRef = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 拆解要求
        self.prompt = prompt
        # 模型
        self.video_model = video_model
        # 画幅
        self.ratio = ratio
        # 分辨率
        self.resolution = resolution
        # 替换图片（可空）
        self.media_refs = media_refs
        # 会话ID
        self.session_id = session_id
        # 原视频
        self.origin_video = origin_video

    def validate(self):
        self.validate_required(self.prompt, 'prompt')
        self.validate_required(self.media_refs, 'media_refs')
        if self.media_refs:
            for k in self.media_refs:
                if k:
                    k.validate()
        self.validate_required(self.origin_video, 'origin_video')
        if self.origin_video:
            self.origin_video.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.prompt is not None:
            result['prompt'] = self.prompt
        if self.video_model is not None:
            result['video_model'] = self.video_model
        if self.ratio is not None:
            result['ratio'] = self.ratio
        if self.resolution is not None:
            result['resolution'] = self.resolution
        result['media_refs'] = []
        if self.media_refs is not None:
            for k in self.media_refs:
                result['media_refs'].append(k.to_map() if k else None)
        if self.session_id is not None:
            result['session_id'] = self.session_id
        if self.origin_video is not None:
            result['origin_video'] = self.origin_video.to_map()
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        if m.get('video_model') is not None:
            self.video_model = m.get('video_model')
        if m.get('ratio') is not None:
            self.ratio = m.get('ratio')
        if m.get('resolution') is not None:
            self.resolution = m.get('resolution')
        self.media_refs = []
        if m.get('media_refs') is not None:
            for k in m.get('media_refs'):
                temp_model = CreativeVideoAssetRef()
                self.media_refs.append(temp_model.from_map(k))
        if m.get('session_id') is not None:
            self.session_id = m.get('session_id')
        if m.get('origin_video') is not None:
            temp_model = CreativeVideoAssetRef()
            self.origin_video = temp_model.from_map(m['origin_video'])
        return self


class ExecAntcloudMarketingagentVideoStoryboardResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        session_id: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 任务id
        self.task_id = task_id
        # 会话ID
        self.session_id = session_id
        # PROCESSING受理成功/FAILED参数被拒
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
        if self.session_id is not None:
            result['session_id'] = self.session_id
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
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('session_id') is not None:
            self.session_id = m.get('session_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class QueryAntcloudMarketingagentVideoStoryboardRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        task_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 拆解任务id
        self.task_id = task_id

    def validate(self):
        self.validate_required(self.task_id, 'task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.task_id is not None:
            result['task_id'] = self.task_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        return self


class QueryAntcloudMarketingagentVideoStoryboardResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
        episode_id: str = None,
        analysis_detail: str = None,
        original_storyboards: str = None,
        new_storyboard_script: str = None,
        current_credit: int = None,
        error_message: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 任务id回显
        self.task_id = task_id
        # PROCESSING/COMPLETED/FAILED
        self.status = status
        # 剧集id
        self.episode_id = episode_id
        # 拆解详情
        self.analysis_detail = analysis_detail
        # 原片分镜
        self.original_storyboards = original_storyboards
        # 新分镜脚本
        self.new_storyboard_script = new_storyboard_script
        # 本阶段费用
        self.current_credit = current_credit
        # FAILED 时返回的失败原因（脱敏文案）
        self.error_message = error_message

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
        if self.episode_id is not None:
            result['episode_id'] = self.episode_id
        if self.analysis_detail is not None:
            result['analysis_detail'] = self.analysis_detail
        if self.original_storyboards is not None:
            result['original_storyboards'] = self.original_storyboards
        if self.new_storyboard_script is not None:
            result['new_storyboard_script'] = self.new_storyboard_script
        if self.current_credit is not None:
            result['current_credit'] = self.current_credit
        if self.error_message is not None:
            result['error_message'] = self.error_message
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
        if m.get('episode_id') is not None:
            self.episode_id = m.get('episode_id')
        if m.get('analysis_detail') is not None:
            self.analysis_detail = m.get('analysis_detail')
        if m.get('original_storyboards') is not None:
            self.original_storyboards = m.get('original_storyboards')
        if m.get('new_storyboard_script') is not None:
            self.new_storyboard_script = m.get('new_storyboard_script')
        if m.get('current_credit') is not None:
            self.current_credit = m.get('current_credit')
        if m.get('error_message') is not None:
            self.error_message = m.get('error_message')
        return self


class QueryAntcloudMarketingagentVideoRemakeRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        task_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 生视频返回的task_id回传
        self.task_id = task_id

    def validate(self):
        self.validate_required(self.task_id, 'task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.task_id is not None:
            result['task_id'] = self.task_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        return self


class QueryAntcloudMarketingagentVideoRemakeResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        outputs: VideoOutput = None,
        status: str = None,
        current_credit: int = None,
        error_message: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 任务id回显
        self.task_id = task_id
        # 视频产物列表，COMPLETED 时返回非空列表。
        self.outputs = outputs
        # PROCESSING / COMPLETED / FAILED
        self.status = status
        # 本阶段视频费用
        self.current_credit = current_credit
        # FAILED 时返回的失败原因（脱敏文案）；
        self.error_message = error_message

    def validate(self):
        if self.outputs:
            self.outputs.validate()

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
        if self.outputs is not None:
            result['outputs'] = self.outputs.to_map()
        if self.status is not None:
            result['status'] = self.status
        if self.current_credit is not None:
            result['current_credit'] = self.current_credit
        if self.error_message is not None:
            result['error_message'] = self.error_message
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
        if m.get('outputs') is not None:
            temp_model = VideoOutput()
            self.outputs = temp_model.from_map(m['outputs'])
        if m.get('status') is not None:
            self.status = m.get('status')
        if m.get('current_credit') is not None:
            self.current_credit = m.get('current_credit')
        if m.get('error_message') is not None:
            self.error_message = m.get('error_message')
        return self


class ExecAntcloudMarketingagentVideoRemakeRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        storyboard_message_id: str = None,
        new_storyboard_script: str = None,
        session_id: str = None,
        prompt: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 阶段一 task_id（= 阶段一 messageId）
        self.storyboard_message_id = storyboard_message_id
        # 用户编辑后的新分镜脚本（纯字符串）；
        self.new_storyboard_script = new_storyboard_script
        # 拆解返回的会话id
        self.session_id = session_id
        # 本轮 USER 消息展示文案
        self.prompt = prompt

    def validate(self):
        self.validate_required(self.storyboard_message_id, 'storyboard_message_id')
        self.validate_required(self.new_storyboard_script, 'new_storyboard_script')
        self.validate_required(self.session_id, 'session_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.storyboard_message_id is not None:
            result['storyboard_message_id'] = self.storyboard_message_id
        if self.new_storyboard_script is not None:
            result['new_storyboard_script'] = self.new_storyboard_script
        if self.session_id is not None:
            result['session_id'] = self.session_id
        if self.prompt is not None:
            result['prompt'] = self.prompt
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('storyboard_message_id') is not None:
            self.storyboard_message_id = m.get('storyboard_message_id')
        if m.get('new_storyboard_script') is not None:
            self.new_storyboard_script = m.get('new_storyboard_script')
        if m.get('session_id') is not None:
            self.session_id = m.get('session_id')
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        return self


class ExecAntcloudMarketingagentVideoRemakeResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 生视频任务id（内部 messageId
        self.task_id = task_id
        # PROCESSING / FAILED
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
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
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class ExecAntcloudMarketingagentVideotemplateAnalysisRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        request_id: str = None,
        origin_video: CreativeVideoAssetRef = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 本次操作幂等键，最多64字符
        self.request_id = request_id
        # 原视频
        self.origin_video = origin_video

    def validate(self):
        self.validate_required(self.request_id, 'request_id')
        self.validate_required(self.origin_video, 'origin_video')
        if self.origin_video:
            self.origin_video.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.request_id is not None:
            result['request_id'] = self.request_id
        if self.origin_video is not None:
            result['origin_video'] = self.origin_video.to_map()
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('request_id') is not None:
            self.request_id = m.get('request_id')
        if m.get('origin_video') is not None:
            temp_model = CreativeVideoAssetRef()
            self.origin_video = temp_model.from_map(m['origin_video'])
        return self


class ExecAntcloudMarketingagentVideotemplateAnalysisResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 任务id
        self.task_id = task_id
        # PROCESSING（受理成功）/ FAILED（参数被拒）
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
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
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class QueryAntcloudMarketingagentVideotemplateAnalysisRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        task_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 任务id
        self.task_id = task_id

    def validate(self):
        self.validate_required(self.task_id, 'task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.task_id is not None:
            result['task_id'] = self.task_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        return self


class QueryAntcloudMarketingagentVideotemplateAnalysisResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
        analysis_detail: str = None,
        original_storyboards: str = None,
        new_storyboard_script: str = None,
        current_credit: int = None,
        error_message: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 任务id回显
        self.task_id = task_id
        # PENDING / PROCESSING / COMPLETED / FAILED
        self.status = status
        # 开场钩子/整体风格/整体节奏/BGM卡点/情绪曲线/字幕节奏/CTA/卡点时间轴(秒)/口播旁白，换行拼接；空项显示 -\
        self.analysis_detail = analysis_detail
        # 原片逐镜拆解
        self.original_storyboards = original_storyboards
        # 新分镜脚本
        self.new_storyboard_script = new_storyboard_script
        # 本次费用
        self.current_credit = current_credit
        # FAILED 时返回的脱敏失败文案
        self.error_message = error_message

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
        if self.analysis_detail is not None:
            result['analysis_detail'] = self.analysis_detail
        if self.original_storyboards is not None:
            result['original_storyboards'] = self.original_storyboards
        if self.new_storyboard_script is not None:
            result['new_storyboard_script'] = self.new_storyboard_script
        if self.current_credit is not None:
            result['current_credit'] = self.current_credit
        if self.error_message is not None:
            result['error_message'] = self.error_message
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
        if m.get('analysis_detail') is not None:
            self.analysis_detail = m.get('analysis_detail')
        if m.get('original_storyboards') is not None:
            self.original_storyboards = m.get('original_storyboards')
        if m.get('new_storyboard_script') is not None:
            self.new_storyboard_script = m.get('new_storyboard_script')
        if m.get('current_credit') is not None:
            self.current_credit = m.get('current_credit')
        if m.get('error_message') is not None:
            self.error_message = m.get('error_message')
        return self


class PushAntcloudMarketingagentCreativeMaterialtemplateRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        product_code: str = None,
        material_type: str = None,
        space_type: str = None,
        duration_seconds: str = None,
        request_id: str = None,
        name: str = None,
        scene: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # string
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # Creative 产品编码。可选 RETAIL（零售）或 FUND（基金）。
        self.product_code = product_code
        # 固定传 VIDEO。支持 MP4、MOV、WEBM，文件扩展名须与类型一致，单文件最大 100 MiB。
        self.material_type = material_type
        # 目标空间。可选 PERSONAL（个人空间）、ENTERPRISE（企业空间）、PLATFORM（平台空间）。写入企业空间或平台空间需要对应空间的素材管理权限。
        self.space_type = space_type
        # 视频实际时长，必填。以秒为单位传十进制字符串，取值大于 0 且不超过 30，支持小数。
        self.duration_seconds = duration_seconds
        # 每次上传视频均必填，由调用方生成，最多 64 个字符。同一用户在同一租户重试同一次上传时沿用原值，以复用原任务。新文件或新请求使用新值。
        self.request_id = request_id
        # 模板展示名称。省略时使用上传文件的原文件名。
        self.name = name
        # 选填一个视频场景。GENERAL_VIDEO（通用视频，兼容 GENERAL）、STORE_PROMOTION_VIDEO（门店推广视频，兼容 STORE_PROMO）、PROMOTION_CAMPAIGN_VIDEO（营销活动视频，兼容 SALE_EVENT）、STORE_VISIT_VIDEO（探店视频，兼容 STORE_VISIT）、PRODUCT_PROMOTION_VIDEO（商品推广视频，兼容 PRODUCT_PROMO）。
        self.scene = scene

    def validate(self):
        self.validate_required(self.file_id, 'file_id')
        self.validate_required(self.product_code, 'product_code')
        self.validate_required(self.material_type, 'material_type')
        self.validate_required(self.space_type, 'space_type')
        self.validate_required(self.duration_seconds, 'duration_seconds')
        self.validate_required(self.request_id, 'request_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.product_code is not None:
            result['product_code'] = self.product_code
        if self.material_type is not None:
            result['material_type'] = self.material_type
        if self.space_type is not None:
            result['space_type'] = self.space_type
        if self.duration_seconds is not None:
            result['duration_seconds'] = self.duration_seconds
        if self.request_id is not None:
            result['request_id'] = self.request_id
        if self.name is not None:
            result['name'] = self.name
        if self.scene is not None:
            result['scene'] = self.scene
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('product_code') is not None:
            self.product_code = m.get('product_code')
        if m.get('material_type') is not None:
            self.material_type = m.get('material_type')
        if m.get('space_type') is not None:
            self.space_type = m.get('space_type')
        if m.get('duration_seconds') is not None:
            self.duration_seconds = m.get('duration_seconds')
        if m.get('request_id') is not None:
            self.request_id = m.get('request_id')
        if m.get('name') is not None:
            self.name = m.get('name')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        return self


class PushAntcloudMarketingagentCreativeMaterialtemplateResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 上传受理后唯一的业务出参。调用 antcloud.marketingagent.creative.materialtemplate.query 查询任务。查询确认处理成功并将模板存为参考素材后，才返回可引用的 material_id。上传时不登记参考素材。
        self.task_id = task_id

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
        return self


class QueryAntcloudMarketingagentCreativeMaterialtemplateRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        task_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 模板上传接口 antcloud.marketingagent.creative.materialtemplate.push 受理视频 AI 解析后返回的任务 ID。仅原发起用户在同一租户下可查询。任务不存在、无权访问或来源不符时统一返回 NOT_FOUND。
        self.task_id = task_id

    def validate(self):
        self.validate_required(self.task_id, 'task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.task_id is not None:
            result['task_id'] = self.task_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        return self


class QueryAntcloudMarketingagentCreativeMaterialtemplateResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        status: str = None,
        material_id: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # PENDING（排队中）、PROCESSING（处理中）、FAILED（处理失败）、SUBMIT_UNKNOWN（提交结果待核查，请勿重复提交）。查询时确认任务处理成功后，才存为参考素材；保存成功返回 COMPLETED 和 material_id。其他状态只返回 status。
        self.status = status
        # 仅当 status 为 COMPLETED 时返回。查询确认处理成功后，将模板存为参考素材（REFERENCE_STYLE）所得的素材 ID，可用于后续创作引用。按 task_id 仅保存一份，重复或并发查询均复用同一 material_id。
        self.material_id = material_id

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
        if self.status is not None:
            result['status'] = self.status
        if self.material_id is not None:
            result['material_id'] = self.material_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('status') is not None:
            self.status = m.get('status')
        if m.get('material_id') is not None:
            self.material_id = m.get('material_id')
        return self


class ExecAntcloudMarketingagentMixScriptRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        prompt: str = None,
        scene: str = None,
        media_refs: List[CreativeVideoAssetRef] = None,
        ref_video: CreativeVideoAssetRef = None,
        video_count: int = None,
        duration: int = None,
        ratio: str = None,
        resolution: int = None,
        generate_audio: bool = None,
        generate_subtitle: bool = None,
        voice_persona: str = None,
        bgm_mode: str = None,
        bgm_style: str = None,
        video_model: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 混剪主题描述；引用素材使用 @{名称,entityId}，保留原始换行
        self.prompt = prompt
        # 混剪场景：THEME（主题编排）/ REMAKE（复刻混剪）
        self.scene = scene
        # 参与混剪的素材列表，至少 1 项，可为图片、视频、音频
        self.media_refs = media_refs
        # REMAKE 场景必填且 material_type 必须为 VIDEO；THEME 场景不能传
        self.ref_video = ref_video
        # 生成脚本条数，1~20，默认 5
        self.video_count = video_count
        # 单条成片目标时长，10~60 秒，默认 15
        self.duration = duration
        # 画幅，默认 9:16
        self.ratio = ratio
        # 分辨率档位 480 / 720 / 1080，默认 720
        self.resolution = resolution
        # 是否生成配音，默认 true
        self.generate_audio = generate_audio
        # 是否生成字幕，默认 true；显式传 false 才关闭
        self.generate_subtitle = generate_subtitle
        # 配音人设：AI_RECOMMEND（默认）/ STEADY_MALE / WARM_FEMALE / LIVELY_FEMALE
        self.voice_persona = voice_persona
        # 背景音乐模式：AI_RECOMMEND（默认）/ CUSTOM / NONE
        self.bgm_mode = bgm_mode
        # bgm_mode=CUSTOM 时必填：LIGHT_WARM / FRESH_NATURAL / ENERGETIC / SOOTHING / QUALITY_ATMOSPHERE
        self.bgm_style = bgm_style
        # 视频模型 ID；不传由服务端按配置选择默认模型
        self.video_model = video_model

    def validate(self):
        self.validate_required(self.prompt, 'prompt')
        self.validate_required(self.scene, 'scene')
        self.validate_required(self.media_refs, 'media_refs')
        if self.media_refs:
            for k in self.media_refs:
                if k:
                    k.validate()
        if self.ref_video:
            self.ref_video.validate()

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.prompt is not None:
            result['prompt'] = self.prompt
        if self.scene is not None:
            result['scene'] = self.scene
        result['media_refs'] = []
        if self.media_refs is not None:
            for k in self.media_refs:
                result['media_refs'].append(k.to_map() if k else None)
        if self.ref_video is not None:
            result['ref_video'] = self.ref_video.to_map()
        if self.video_count is not None:
            result['video_count'] = self.video_count
        if self.duration is not None:
            result['duration'] = self.duration
        if self.ratio is not None:
            result['ratio'] = self.ratio
        if self.resolution is not None:
            result['resolution'] = self.resolution
        if self.generate_audio is not None:
            result['generate_audio'] = self.generate_audio
        if self.generate_subtitle is not None:
            result['generate_subtitle'] = self.generate_subtitle
        if self.voice_persona is not None:
            result['voice_persona'] = self.voice_persona
        if self.bgm_mode is not None:
            result['bgm_mode'] = self.bgm_mode
        if self.bgm_style is not None:
            result['bgm_style'] = self.bgm_style
        if self.video_model is not None:
            result['video_model'] = self.video_model
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        if m.get('scene') is not None:
            self.scene = m.get('scene')
        self.media_refs = []
        if m.get('media_refs') is not None:
            for k in m.get('media_refs'):
                temp_model = CreativeVideoAssetRef()
                self.media_refs.append(temp_model.from_map(k))
        if m.get('ref_video') is not None:
            temp_model = CreativeVideoAssetRef()
            self.ref_video = temp_model.from_map(m['ref_video'])
        if m.get('video_count') is not None:
            self.video_count = m.get('video_count')
        if m.get('duration') is not None:
            self.duration = m.get('duration')
        if m.get('ratio') is not None:
            self.ratio = m.get('ratio')
        if m.get('resolution') is not None:
            self.resolution = m.get('resolution')
        if m.get('generate_audio') is not None:
            self.generate_audio = m.get('generate_audio')
        if m.get('generate_subtitle') is not None:
            self.generate_subtitle = m.get('generate_subtitle')
        if m.get('voice_persona') is not None:
            self.voice_persona = m.get('voice_persona')
        if m.get('bgm_mode') is not None:
            self.bgm_mode = m.get('bgm_mode')
        if m.get('bgm_style') is not None:
            self.bgm_style = m.get('bgm_style')
        if m.get('video_model') is not None:
            self.video_model = m.get('video_model')
        return self


class ExecAntcloudMarketingagentMixScriptResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 脚本任务标识，用于查询脚本和后续重生成、出片；按不透明字符串原样保存
        self.task_id = task_id
        # 受理成功为 PROCESSING；参数被拒时按 result_code / result_msg 处理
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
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
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class QueryAntcloudMarketingagentMixScriptRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        task_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # mix.script.exec 或 mix.regenerate.exec 返回的脚本 task_id
        self.task_id = task_id

    def validate(self):
        self.validate_required(self.task_id, 'task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.task_id is not None:
            result['task_id'] = self.task_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        return self


class QueryAntcloudMarketingagentMixScriptResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
        script_version: int = None,
        video_count: int = None,
        media_report: MediaReport = None,
        scripts: List[MixScript] = None,
        analysis_detail: str = None,
        original_storyboards: str = None,
        current_credit: int = None,
        error_message: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 脚本任务 ID
        self.task_id = task_id
        # PROCESSING / COMPLETED / FAILED / SUBMIT_UNKNOWN
        self.status = status
        # 脚本版本；首次为 1，每次重生成加 1
        self.script_version = script_version
        # 本次任务生成脚本条数
        self.video_count = video_count
        # 素材解析汇总
        self.media_report = media_report
        # 混剪脚本列表
        self.scripts = scripts
        # 复刻场景的参考视频拆解详情；THEME 为空或不返回
        self.analysis_detail = analysis_detail
        # 复刻场景的原片逐镜拆解；THEME 为空或不返回
        self.original_storyboards = original_storyboards
        # 本次脚本阶段费用，整数；向上取整，未知时不返回
        self.current_credit = current_credit
        # FAILED 或 SUBMIT_UNKNOWN 时的脱敏失败原因
        self.error_message = error_message

    def validate(self):
        if self.media_report:
            self.media_report.validate()
        if self.scripts:
            for k in self.scripts:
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
        if self.status is not None:
            result['status'] = self.status
        if self.script_version is not None:
            result['script_version'] = self.script_version
        if self.video_count is not None:
            result['video_count'] = self.video_count
        if self.media_report is not None:
            result['media_report'] = self.media_report.to_map()
        result['scripts'] = []
        if self.scripts is not None:
            for k in self.scripts:
                result['scripts'].append(k.to_map() if k else None)
        if self.analysis_detail is not None:
            result['analysis_detail'] = self.analysis_detail
        if self.original_storyboards is not None:
            result['original_storyboards'] = self.original_storyboards
        if self.current_credit is not None:
            result['current_credit'] = self.current_credit
        if self.error_message is not None:
            result['error_message'] = self.error_message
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
        if m.get('script_version') is not None:
            self.script_version = m.get('script_version')
        if m.get('video_count') is not None:
            self.video_count = m.get('video_count')
        if m.get('media_report') is not None:
            temp_model = MediaReport()
            self.media_report = temp_model.from_map(m['media_report'])
        self.scripts = []
        if m.get('scripts') is not None:
            for k in m.get('scripts'):
                temp_model = MixScript()
                self.scripts.append(temp_model.from_map(k))
        if m.get('analysis_detail') is not None:
            self.analysis_detail = m.get('analysis_detail')
        if m.get('original_storyboards') is not None:
            self.original_storyboards = m.get('original_storyboards')
        if m.get('current_credit') is not None:
            self.current_credit = m.get('current_credit')
        if m.get('error_message') is not None:
            self.error_message = m.get('error_message')
        return self


class ExecAntcloudMarketingagentMixRegenerateRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        script_task_id: str = None,
        regen_scope: str = None,
        script_indexes: List[int] = None,
        optimization_direction: str = None,
        prompt: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 作为基底的脚本任务 ID；须为当前最新已完成脚本
        self.script_task_id = script_task_id
        # all（全部重写）/ partial（局部重写）
        self.regen_scope = regen_scope
        # partial 时必填，从 1 开始、不可重复，且必须存在于脚本快照；all 时不能传
        self.script_indexes = script_indexes
        # 重写方向，例如“更强调价格优势，节奏更快”
        self.optimization_direction = optimization_direction
        # 新的主题描述；不传沿用基底脚本的主题
        self.prompt = prompt

    def validate(self):
        self.validate_required(self.script_task_id, 'script_task_id')
        self.validate_required(self.regen_scope, 'regen_scope')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.script_task_id is not None:
            result['script_task_id'] = self.script_task_id
        if self.regen_scope is not None:
            result['regen_scope'] = self.regen_scope
        if self.script_indexes is not None:
            result['script_indexes'] = self.script_indexes
        if self.optimization_direction is not None:
            result['optimization_direction'] = self.optimization_direction
        if self.prompt is not None:
            result['prompt'] = self.prompt
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('script_task_id') is not None:
            self.script_task_id = m.get('script_task_id')
        if m.get('regen_scope') is not None:
            self.regen_scope = m.get('regen_scope')
        if m.get('script_indexes') is not None:
            self.script_indexes = m.get('script_indexes')
        if m.get('optimization_direction') is not None:
            self.optimization_direction = m.get('optimization_direction')
        if m.get('prompt') is not None:
            self.prompt = m.get('prompt')
        return self


class ExecAntcloudMarketingagentMixRegenerateResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 新的脚本任务标识，用于查询脚本和后续重生成、出片
        self.task_id = task_id
        # 受理成功为 PROCESSING；参数被拒时按 result_code / result_msg 处理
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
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
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class ExecAntcloudMarketingagentMixRenderRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        script_task_id: str = None,
        script_indexes: List[int] = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 已完成的脚本任务 ID
        self.script_task_id = script_task_id
        # 要出片的脚本序号，从 1 开始、不可重复且必须存在于脚本快照；不传为全量出片
        self.script_indexes = script_indexes

    def validate(self):
        self.validate_required(self.script_task_id, 'script_task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.script_task_id is not None:
            result['script_task_id'] = self.script_task_id
        if self.script_indexes is not None:
            result['script_indexes'] = self.script_indexes
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('script_task_id') is not None:
            self.script_task_id = m.get('script_task_id')
        if m.get('script_indexes') is not None:
            self.script_indexes = m.get('script_indexes')
        return self


class ExecAntcloudMarketingagentMixRenderResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 视频渲染任务标识，用于查询
        self.task_id = task_id
        # 受理成功为 PROCESSING；参数被拒时按 result_code / result_msg 处理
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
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
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class QueryAntcloudMarketingagentMixRenderRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        task_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # mix.render.exec 返回的渲染 task_id
        self.task_id = task_id

    def validate(self):
        self.validate_required(self.task_id, 'task_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.task_id is not None:
            result['task_id'] = self.task_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('task_id') is not None:
            self.task_id = m.get('task_id')
        return self


class QueryAntcloudMarketingagentMixRenderResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        task_id: str = None,
        status: str = None,
        outputs: List[VideoOutput] = None,
        failed_scripts: List[FailedScript] = None,
        generated_count: int = None,
        current_credit: int = None,
        error_message: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 渲染任务 ID
        self.task_id = task_id
        # PROCESSING / COMPLETED / FAILED / SUBMIT_UNKNOWN
        self.status = status
        # 成功生成的成片列表，按脚本序号升序返回
        self.outputs = outputs
        # 未生成成片的脚本列表
        self.failed_scripts = failed_scripts
        # 成功生成视频条数
        self.generated_count = generated_count
        # 仅本次渲染阶段费用，整数；向上取整，未知时不返回
        self.current_credit = current_credit
        # FAILED 或 SUBMIT_UNKNOWN 时的脱敏失败原因
        self.error_message = error_message

    def validate(self):
        if self.outputs:
            for k in self.outputs:
                if k:
                    k.validate()
        if self.failed_scripts:
            for k in self.failed_scripts:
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
        if self.task_id is not None:
            result['task_id'] = self.task_id
        if self.status is not None:
            result['status'] = self.status
        result['outputs'] = []
        if self.outputs is not None:
            for k in self.outputs:
                result['outputs'].append(k.to_map() if k else None)
        result['failed_scripts'] = []
        if self.failed_scripts is not None:
            for k in self.failed_scripts:
                result['failed_scripts'].append(k.to_map() if k else None)
        if self.generated_count is not None:
            result['generated_count'] = self.generated_count
        if self.current_credit is not None:
            result['current_credit'] = self.current_credit
        if self.error_message is not None:
            result['error_message'] = self.error_message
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
        self.outputs = []
        if m.get('outputs') is not None:
            for k in m.get('outputs'):
                temp_model = VideoOutput()
                self.outputs.append(temp_model.from_map(k))
        self.failed_scripts = []
        if m.get('failed_scripts') is not None:
            for k in m.get('failed_scripts'):
                temp_model = FailedScript()
                self.failed_scripts.append(temp_model.from_map(k))
        if m.get('generated_count') is not None:
            self.generated_count = m.get('generated_count')
        if m.get('current_credit') is not None:
            self.current_credit = m.get('current_credit')
        if m.get('error_message') is not None:
            self.error_message = m.get('error_message')
        return self


class InitAntcloudMarketingagentCreativeChunkRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        file_name: str = None,
        total_bytes: int = None,
        request_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 文件名
        self.file_name = file_name
        # 文件总字节数
        self.total_bytes = total_bytes
        # 调用方幂等请求ID
        self.request_id = request_id

    def validate(self):
        self.validate_required(self.file_name, 'file_name')
        self.validate_required(self.total_bytes, 'total_bytes')
        self.validate_required(self.request_id, 'request_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.file_name is not None:
            result['file_name'] = self.file_name
        if self.total_bytes is not None:
            result['total_bytes'] = self.total_bytes
        if self.request_id is not None:
            result['request_id'] = self.request_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('file_name') is not None:
            self.file_name = m.get('file_name')
        if m.get('total_bytes') is not None:
            self.total_bytes = m.get('total_bytes')
        if m.get('request_id') is not None:
            self.request_id = m.get('request_id')
        return self


class InitAntcloudMarketingagentCreativeChunkResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        uploaded_indices: List[int] = None,
        upload_id: str = None,
        chunk_size: int = None,
        total_chunks: int = None,
        status: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 已上传分片序号列表（从0开始）
        self.uploaded_indices = uploaded_indices
        # 分片上传会话ID
        self.upload_id = upload_id
        # 每片字节数（默认8MiB）
        self.chunk_size = chunk_size
        # 总分片数
        self.total_chunks = total_chunks
        # 会话状态：ACTIVE/COMPLETED/EXPIRED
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
        if self.uploaded_indices is not None:
            result['uploaded_indices'] = self.uploaded_indices
        if self.upload_id is not None:
            result['upload_id'] = self.upload_id
        if self.chunk_size is not None:
            result['chunk_size'] = self.chunk_size
        if self.total_chunks is not None:
            result['total_chunks'] = self.total_chunks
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
        if m.get('uploaded_indices') is not None:
            self.uploaded_indices = m.get('uploaded_indices')
        if m.get('upload_id') is not None:
            self.upload_id = m.get('upload_id')
        if m.get('chunk_size') is not None:
            self.chunk_size = m.get('chunk_size')
        if m.get('total_chunks') is not None:
            self.total_chunks = m.get('total_chunks')
        if m.get('status') is not None:
            self.status = m.get('status')
        return self


class PushAntcloudMarketingagentCreativeChunkRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        file_object: BinaryIO = None,
        file_object_name: str = None,
        file_id: str = None,
        upload_id: str = None,
        index: int = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # string
        # 待上传文件
        self.file_object = file_object
        # 待上传文件名
        self.file_object_name = file_object_name
        self.file_id = file_id
        # 分片上传会话ID
        self.upload_id = upload_id
        # 分片序号（从0开始）
        self.index = index

    def validate(self):
        self.validate_required(self.file_id, 'file_id')
        self.validate_required(self.upload_id, 'upload_id')
        self.validate_required(self.index, 'index')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.file_object is not None:
            result['fileObject'] = self.file_object
        if self.file_object_name is not None:
            result['fileObjectName'] = self.file_object_name
        if self.file_id is not None:
            result['file_id'] = self.file_id
        if self.upload_id is not None:
            result['upload_id'] = self.upload_id
        if self.index is not None:
            result['index'] = self.index
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('fileObject') is not None:
            self.file_object = m.get('fileObject')
        if m.get('fileObjectName') is not None:
            self.file_object_name = m.get('fileObjectName')
        if m.get('file_id') is not None:
            self.file_id = m.get('file_id')
        if m.get('upload_id') is not None:
            self.upload_id = m.get('upload_id')
        if m.get('index') is not None:
            self.index = m.get('index')
        return self


class PushAntcloudMarketingagentCreativeChunkResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        received_chunks: int = None,
        total_chunks: int = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # 已接收分片数
        self.received_chunks = received_chunks
        # 总分片数
        self.total_chunks = total_chunks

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
        if self.received_chunks is not None:
            result['received_chunks'] = self.received_chunks
        if self.total_chunks is not None:
            result['total_chunks'] = self.total_chunks
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('req_msg_id') is not None:
            self.req_msg_id = m.get('req_msg_id')
        if m.get('result_code') is not None:
            self.result_code = m.get('result_code')
        if m.get('result_msg') is not None:
            self.result_msg = m.get('result_msg')
        if m.get('received_chunks') is not None:
            self.received_chunks = m.get('received_chunks')
        if m.get('total_chunks') is not None:
            self.total_chunks = m.get('total_chunks')
        return self


class SaveAntcloudMarketingagentCreativeChunkRequest(TeaModel):
    def __init__(
        self,
        auth_token: str = None,
        upload_id: str = None,
    ):
        # OAuth模式下的授权token
        self.auth_token = auth_token
        # 分片上传会话ID
        self.upload_id = upload_id

    def validate(self):
        self.validate_required(self.upload_id, 'upload_id')

    def to_map(self):
        _map = super().to_map()
        if _map is not None:
            return _map

        result = dict()
        if self.auth_token is not None:
            result['auth_token'] = self.auth_token
        if self.upload_id is not None:
            result['upload_id'] = self.upload_id
        return result

    def from_map(self, m: dict = None):
        m = m or dict()
        if m.get('auth_token') is not None:
            self.auth_token = m.get('auth_token')
        if m.get('upload_id') is not None:
            self.upload_id = m.get('upload_id')
        return self


class SaveAntcloudMarketingagentCreativeChunkResponse(TeaModel):
    def __init__(
        self,
        req_msg_id: str = None,
        result_code: str = None,
        result_msg: str = None,
        file_id: str = None,
        oss_file_path: str = None,
        access_url: str = None,
    ):
        # 请求唯一ID，用于链路跟踪和问题排查
        self.req_msg_id = req_msg_id
        # 结果码，一般OK表示调用成功
        self.result_code = result_code
        # 异常信息的文本描述
        self.result_msg = result_msg
        # AFTS文件ID
        self.file_id = file_id
        # 最终OSS文件路径
        self.oss_file_path = oss_file_path
        # 文件访问地址
        self.access_url = access_url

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
        if self.oss_file_path is not None:
            result['oss_file_path'] = self.oss_file_path
        if self.access_url is not None:
            result['access_url'] = self.access_url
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
        if m.get('oss_file_path') is not None:
            self.oss_file_path = m.get('oss_file_path')
        if m.get('access_url') is not None:
            self.access_url = m.get('access_url')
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


