// This file is auto-generated, don't edit it. Thanks.

using System;
using System.Collections.Generic;
using System.IO;

using Tea;

namespace AntChain.SDK.CREATIVERENDER.Models
{
    public class ExecAntcloudMarketingagentMixScriptRequest : TeaModel {
        // OAuth模式下的授权token
        [NameInMap("auth_token")]
        [Validation(Required=false)]
        public string AuthToken { get; set; }

        // 混剪主题描述；引用素材使用 @{名称,entityId}，保留原始换行
        [NameInMap("prompt")]
        [Validation(Required=true)]
        public string Prompt { get; set; }

        // 混剪场景：THEME（主题编排）/ REMAKE（复刻混剪）
        [NameInMap("scene")]
        [Validation(Required=true)]
        public string Scene { get; set; }

        // 参与混剪的素材列表，至少 1 项，可为图片、视频、音频
        [NameInMap("media_refs")]
        [Validation(Required=true)]
        public List<CreativeVideoAssetRef> MediaRefs { get; set; }

        // REMAKE 场景必填且 material_type 必须为 VIDEO；THEME 场景不能传
        [NameInMap("ref_video")]
        [Validation(Required=false)]
        public CreativeVideoAssetRef RefVideo { get; set; }

        // 生成脚本条数，1~20，默认 5
        [NameInMap("video_count")]
        [Validation(Required=false)]
        public long? VideoCount { get; set; }

        // 单条成片目标时长，10~60 秒，默认 15
        [NameInMap("duration")]
        [Validation(Required=false)]
        public long? Duration { get; set; }

        // 画幅，默认 9:16
        [NameInMap("ratio")]
        [Validation(Required=false)]
        public string Ratio { get; set; }

        // 分辨率档位 480 / 720 / 1080，默认 720
        [NameInMap("resolution")]
        [Validation(Required=false)]
        public long? Resolution { get; set; }

        // 是否生成配音，默认 true
        [NameInMap("generate_audio")]
        [Validation(Required=false)]
        public bool? GenerateAudio { get; set; }

        // 是否生成字幕，默认 true；显式传 false 才关闭
        [NameInMap("generate_subtitle")]
        [Validation(Required=false)]
        public bool? GenerateSubtitle { get; set; }

        // 配音人设：AI_RECOMMEND（默认）/ STEADY_MALE / WARM_FEMALE / LIVELY_FEMALE
        [NameInMap("voice_persona")]
        [Validation(Required=false)]
        public string VoicePersona { get; set; }

        // 背景音乐模式：AI_RECOMMEND（默认）/ CUSTOM / NONE
        [NameInMap("bgm_mode")]
        [Validation(Required=false)]
        public string BgmMode { get; set; }

        // bgm_mode=CUSTOM 时必填：LIGHT_WARM / FRESH_NATURAL / ENERGETIC / SOOTHING / QUALITY_ATMOSPHERE
        [NameInMap("bgm_style")]
        [Validation(Required=false)]
        public string BgmStyle { get; set; }

        // 视频模型 ID；不传由服务端按配置选择默认模型
        [NameInMap("video_model")]
        [Validation(Required=false)]
        public string VideoModel { get; set; }

    }

}
