// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    public class ExecAntcloudMarketingagentCreativeVideoRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        // 视频描述，文生视频、图生视频均不能为空
        [NameInMap("prompt")]
        [Validation(Required=true)]
        public string Prompt { get; set; }

        // 参考图片，最多 5 张；不传或空数组表示文生视频
        [NameInMap("input_elements")]
        [Validation(Required=false)]
        public List<CreativeAssetRef> InputElements { get; set; }

        // 模型标识，不传使用服务端默认模型；可用值需与上游确认
        [NameInMap("model")]
        [Validation(Required=false)]
        public string Model { get; set; }

        // STORE_VISIT_VIDEO：探店视频；PRODUCT_PROMOTION_VIDEO：带货视频
        [NameInMap("scene")]
        [Validation(Required=false)]
        public string Scene { get; set; }

        // 支持 9:16、1:1、16:9、4:3、3:4，默认 9:16
        [NameInMap("ratio")]
        [Validation(Required=false)]
        public string Ratio { get; set; }

        // 视频时长，单位秒，4～30 的整数，默认 15
        [NameInMap("duration")]
        [Validation(Required=false)]
        public long? Duration { get; set; }

        // 分辨率，支持 480、720、1080，默认 720
        [NameInMap("resolution")]
        [Validation(Required=false)]
        public long? Resolution { get; set; }

        // 是否生成音频，默认 true
        [NameInMap("generate_audio")]
        [Validation(Required=false)]
        public bool? GenerateAudio { get; set; }

        // 是否扩写脚本，默认true
        [NameInMap("expand_script")]
        [Validation(Required=false)]
        public bool? ExpandScript { get; set; }

        // 是否生成字幕，默认 true
        [NameInMap("generate_subtitle")]
        [Validation(Required=false)]
        public bool? GenerateSubtitle { get; set; }

        // 统一多模态参考素材；entity_id 与 prompt 中 @{名称,entityId} 对应。source_type 支持 MATERIAL、AFTS、URL；URL 时 path 传外部可访问的绝对 URL，与 input_elements 的外部 URL 用法一致。后端需校验 URL 并解析/转存供算法访问。与 input_elements 不可同时非空；支持图片、音频、视频及跨模态实体绑定。纯音频输入不支持，音频+视频可用。
        [NameInMap("media_refs")]
        [Validation(Required=false)]
        public List<CreativeVideoAssetRef> MediaRefs { get; set; }

        // 是否开启花字
        [NameInMap("fancy_text")]
        [Validation(Required=false)]
        public bool? FancyText { get; set; }

        // 视频风格，可选值为 AI_RECOMMEND（AI推荐，默认）、FOOD_BLOGGER（美食博主风）、LIFE_RECORD（生活记录风）、QUALITY_STORE_VISIT（品质探店风）。
        [NameInMap("video_style")]
        [Validation(Required=false)]
        public string VideoStyle { get; set; }

        // 配音人设，可选值为 AI_RECOMMEND（AI推荐，默认）、LIVELY_FEMALE（活泼小姐姐）、WARM_FEMALE（温暖女声）、STEADY_MALE（沉稳男声）。
        [NameInMap("voice_persona")]
        [Validation(Required=false)]
        public string VoicePersona { get; set; }

        // 背景音乐模式，支持 AI_RECOMMEND（AI 推荐，默认）、NONE（无背景音乐）和 CUSTOM（指定风格）。CUSTOM 时必须传 bgm_style，其余模式不能传 bgm_style。
        [NameInMap("bgm_mode")]
        [Validation(Required=false)]
        public string BgmMode { get; set; }

        // 背景音乐风格，仅在 bgm_mode 为 CUSTOM 时必填。支持 LIGHT_WARM（轻快温暖）、FRESH_NATURAL（清新自然）、ENERGETIC（活力动感）、SOOTHING（舒缓治愈）、QUALITY_ATMOSPHERE（质感氛围）。
        [NameInMap("bgm_style")]
        [Validation(Required=false)]
        public string BgmStyle { get; set; }

    }

}
