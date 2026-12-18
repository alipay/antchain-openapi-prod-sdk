// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.creativerender.models;

import com.aliyun.tea.*;

public class ExecAntcloudMarketingagentMixScriptRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // 混剪主题描述；引用素材使用 @{名称,entityId}，保留原始换行
    @NameInMap("prompt")
    @Validation(required = true)
    public String prompt;

    // 混剪场景：THEME（主题编排）/ REMAKE（复刻混剪）
    @NameInMap("scene")
    @Validation(required = true)
    public String scene;

    // 参与混剪的素材列表，至少 1 项，可为图片、视频、音频
    @NameInMap("media_refs")
    @Validation(required = true)
    public java.util.List<CreativeVideoAssetRef> mediaRefs;

    // REMAKE 场景必填且 material_type 必须为 VIDEO；THEME 场景不能传
    @NameInMap("ref_video")
    public CreativeVideoAssetRef refVideo;

    // 生成脚本条数，1~20，默认 5
    @NameInMap("video_count")
    public Long videoCount;

    // 单条成片目标时长，10~60 秒，默认 15
    @NameInMap("duration")
    public Long duration;

    // 画幅，默认 9:16
    @NameInMap("ratio")
    public String ratio;

    // 分辨率档位 480 / 720 / 1080，默认 720
    @NameInMap("resolution")
    public Long resolution;

    // 是否生成配音，默认 true
    @NameInMap("generate_audio")
    public Boolean generateAudio;

    // 是否生成字幕，默认 true；显式传 false 才关闭
    @NameInMap("generate_subtitle")
    public Boolean generateSubtitle;

    // 配音人设：AI_RECOMMEND（默认）/ STEADY_MALE / WARM_FEMALE / LIVELY_FEMALE
    @NameInMap("voice_persona")
    public String voicePersona;

    // 背景音乐模式：AI_RECOMMEND（默认）/ CUSTOM / NONE
    @NameInMap("bgm_mode")
    public String bgmMode;

    // bgm_mode=CUSTOM 时必填：LIGHT_WARM / FRESH_NATURAL / ENERGETIC / SOOTHING / QUALITY_ATMOSPHERE
    @NameInMap("bgm_style")
    public String bgmStyle;

    // 视频模型 ID；不传由服务端按配置选择默认模型
    @NameInMap("video_model")
    public String videoModel;

    public static ExecAntcloudMarketingagentMixScriptRequest build(java.util.Map<String, ?> map) throws Exception {
        ExecAntcloudMarketingagentMixScriptRequest self = new ExecAntcloudMarketingagentMixScriptRequest();
        return TeaModel.build(map, self);
    }

    public ExecAntcloudMarketingagentMixScriptRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setPrompt(String prompt) {
        this.prompt = prompt;
        return this;
    }
    public String getPrompt() {
        return this.prompt;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setScene(String scene) {
        this.scene = scene;
        return this;
    }
    public String getScene() {
        return this.scene;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setMediaRefs(java.util.List<CreativeVideoAssetRef> mediaRefs) {
        this.mediaRefs = mediaRefs;
        return this;
    }
    public java.util.List<CreativeVideoAssetRef> getMediaRefs() {
        return this.mediaRefs;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setRefVideo(CreativeVideoAssetRef refVideo) {
        this.refVideo = refVideo;
        return this;
    }
    public CreativeVideoAssetRef getRefVideo() {
        return this.refVideo;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setVideoCount(Long videoCount) {
        this.videoCount = videoCount;
        return this;
    }
    public Long getVideoCount() {
        return this.videoCount;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setDuration(Long duration) {
        this.duration = duration;
        return this;
    }
    public Long getDuration() {
        return this.duration;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setRatio(String ratio) {
        this.ratio = ratio;
        return this;
    }
    public String getRatio() {
        return this.ratio;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setResolution(Long resolution) {
        this.resolution = resolution;
        return this;
    }
    public Long getResolution() {
        return this.resolution;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setGenerateAudio(Boolean generateAudio) {
        this.generateAudio = generateAudio;
        return this;
    }
    public Boolean getGenerateAudio() {
        return this.generateAudio;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setGenerateSubtitle(Boolean generateSubtitle) {
        this.generateSubtitle = generateSubtitle;
        return this;
    }
    public Boolean getGenerateSubtitle() {
        return this.generateSubtitle;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setVoicePersona(String voicePersona) {
        this.voicePersona = voicePersona;
        return this;
    }
    public String getVoicePersona() {
        return this.voicePersona;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setBgmMode(String bgmMode) {
        this.bgmMode = bgmMode;
        return this;
    }
    public String getBgmMode() {
        return this.bgmMode;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setBgmStyle(String bgmStyle) {
        this.bgmStyle = bgmStyle;
        return this;
    }
    public String getBgmStyle() {
        return this.bgmStyle;
    }

    public ExecAntcloudMarketingagentMixScriptRequest setVideoModel(String videoModel) {
        this.videoModel = videoModel;
        return this;
    }
    public String getVideoModel() {
        return this.videoModel;
    }

}
