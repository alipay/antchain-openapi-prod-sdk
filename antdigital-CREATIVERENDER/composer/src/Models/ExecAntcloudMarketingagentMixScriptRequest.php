<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

use AntChain\CREATIVERENDER\Models\CreativeVideoAssetRef;

class ExecAntcloudMarketingagentMixScriptRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'prompt' => 'prompt',
        'scene' => 'scene',
        'mediaRefs' => 'media_refs',
        'refVideo' => 'ref_video',
        'videoCount' => 'video_count',
        'duration' => 'duration',
        'ratio' => 'ratio',
        'resolution' => 'resolution',
        'generateAudio' => 'generate_audio',
        'generateSubtitle' => 'generate_subtitle',
        'voicePersona' => 'voice_persona',
        'bgmMode' => 'bgm_mode',
        'bgmStyle' => 'bgm_style',
        'videoModel' => 'video_model',
    ];
    public function validate() {
        Model::validateRequired('prompt', $this->prompt, true);
        Model::validateRequired('scene', $this->scene, true);
        Model::validateRequired('mediaRefs', $this->mediaRefs, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->prompt) {
            $res['prompt'] = $this->prompt;
        }
        if (null !== $this->scene) {
            $res['scene'] = $this->scene;
        }
        if (null !== $this->mediaRefs) {
            $res['media_refs'] = [];
            if(null !== $this->mediaRefs && is_array($this->mediaRefs)){
                $n = 0;
                foreach($this->mediaRefs as $item){
                    $res['media_refs'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        if (null !== $this->refVideo) {
            $res['ref_video'] = null !== $this->refVideo ? $this->refVideo->toMap() : null;
        }
        if (null !== $this->videoCount) {
            $res['video_count'] = $this->videoCount;
        }
        if (null !== $this->duration) {
            $res['duration'] = $this->duration;
        }
        if (null !== $this->ratio) {
            $res['ratio'] = $this->ratio;
        }
        if (null !== $this->resolution) {
            $res['resolution'] = $this->resolution;
        }
        if (null !== $this->generateAudio) {
            $res['generate_audio'] = $this->generateAudio;
        }
        if (null !== $this->generateSubtitle) {
            $res['generate_subtitle'] = $this->generateSubtitle;
        }
        if (null !== $this->voicePersona) {
            $res['voice_persona'] = $this->voicePersona;
        }
        if (null !== $this->bgmMode) {
            $res['bgm_mode'] = $this->bgmMode;
        }
        if (null !== $this->bgmStyle) {
            $res['bgm_style'] = $this->bgmStyle;
        }
        if (null !== $this->videoModel) {
            $res['video_model'] = $this->videoModel;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ExecAntcloudMarketingagentMixScriptRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['prompt'])){
            $model->prompt = $map['prompt'];
        }
        if(isset($map['scene'])){
            $model->scene = $map['scene'];
        }
        if(isset($map['media_refs'])){
            if(!empty($map['media_refs'])){
                $model->mediaRefs = [];
                $n = 0;
                foreach($map['media_refs'] as $item) {
                    $model->mediaRefs[$n++] = null !== $item ? CreativeVideoAssetRef::fromMap($item) : $item;
                }
            }
        }
        if(isset($map['ref_video'])){
            $model->refVideo = CreativeVideoAssetRef::fromMap($map['ref_video']);
        }
        if(isset($map['video_count'])){
            $model->videoCount = $map['video_count'];
        }
        if(isset($map['duration'])){
            $model->duration = $map['duration'];
        }
        if(isset($map['ratio'])){
            $model->ratio = $map['ratio'];
        }
        if(isset($map['resolution'])){
            $model->resolution = $map['resolution'];
        }
        if(isset($map['generate_audio'])){
            $model->generateAudio = $map['generate_audio'];
        }
        if(isset($map['generate_subtitle'])){
            $model->generateSubtitle = $map['generate_subtitle'];
        }
        if(isset($map['voice_persona'])){
            $model->voicePersona = $map['voice_persona'];
        }
        if(isset($map['bgm_mode'])){
            $model->bgmMode = $map['bgm_mode'];
        }
        if(isset($map['bgm_style'])){
            $model->bgmStyle = $map['bgm_style'];
        }
        if(isset($map['video_model'])){
            $model->videoModel = $map['video_model'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    // 混剪主题描述；引用素材使用 @{名称,entityId}，保留原始换行
    /**
     * @var string
     */
    public $prompt;

    // 混剪场景：THEME（主题编排）/ REMAKE（复刻混剪）
    /**
     * @var string
     */
    public $scene;

    // 参与混剪的素材列表，至少 1 项，可为图片、视频、音频
    /**
     * @var CreativeVideoAssetRef[]
     */
    public $mediaRefs;

    // REMAKE 场景必填且 material_type 必须为 VIDEO；THEME 场景不能传
    /**
     * @var CreativeVideoAssetRef
     */
    public $refVideo;

    // 生成脚本条数，1~20，默认 5
    /**
     * @var int
     */
    public $videoCount;

    // 单条成片目标时长，10~60 秒，默认 15
    /**
     * @var int
     */
    public $duration;

    // 画幅，默认 9:16
    /**
     * @var string
     */
    public $ratio;

    // 分辨率档位 480 / 720 / 1080，默认 720
    /**
     * @var int
     */
    public $resolution;

    // 是否生成配音，默认 true
    /**
     * @var bool
     */
    public $generateAudio;

    // 是否生成字幕，默认 true；显式传 false 才关闭
    /**
     * @var bool
     */
    public $generateSubtitle;

    // 配音人设：AI_RECOMMEND（默认）/ STEADY_MALE / WARM_FEMALE / LIVELY_FEMALE
    /**
     * @var string
     */
    public $voicePersona;

    // 背景音乐模式：AI_RECOMMEND（默认）/ CUSTOM / NONE
    /**
     * @var string
     */
    public $bgmMode;

    // bgm_mode=CUSTOM 时必填：LIGHT_WARM / FRESH_NATURAL / ENERGETIC / SOOTHING / QUALITY_ATMOSPHERE
    /**
     * @var string
     */
    public $bgmStyle;

    // 视频模型 ID；不传由服务端按配置选择默认模型
    /**
     * @var string
     */
    public $videoModel;

}
