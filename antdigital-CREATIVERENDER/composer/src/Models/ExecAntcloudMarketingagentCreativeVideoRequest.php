<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

use AntChain\CREATIVERENDER\Models\CreativeAssetRef;
use AntChain\CREATIVERENDER\Models\CreativeVideoAssetRef;

class ExecAntcloudMarketingagentCreativeVideoRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'prompt' => 'prompt',
        'inputElements' => 'input_elements',
        'model' => 'model',
        'scene' => 'scene',
        'ratio' => 'ratio',
        'duration' => 'duration',
        'resolution' => 'resolution',
        'generateAudio' => 'generate_audio',
        'expandScript' => 'expand_script',
        'generateSubtitle' => 'generate_subtitle',
        'mediaRefs' => 'media_refs',
        'fancyText' => 'fancy_text',
        'videoStyle' => 'video_style',
        'voicePersona' => 'voice_persona',
        'bgmMode' => 'bgm_mode',
        'bgmStyle' => 'bgm_style',
    ];
    public function validate() {
        Model::validateRequired('prompt', $this->prompt, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->prompt) {
            $res['prompt'] = $this->prompt;
        }
        if (null !== $this->inputElements) {
            $res['input_elements'] = [];
            if(null !== $this->inputElements && is_array($this->inputElements)){
                $n = 0;
                foreach($this->inputElements as $item){
                    $res['input_elements'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        if (null !== $this->model) {
            $res['model'] = $this->model;
        }
        if (null !== $this->scene) {
            $res['scene'] = $this->scene;
        }
        if (null !== $this->ratio) {
            $res['ratio'] = $this->ratio;
        }
        if (null !== $this->duration) {
            $res['duration'] = $this->duration;
        }
        if (null !== $this->resolution) {
            $res['resolution'] = $this->resolution;
        }
        if (null !== $this->generateAudio) {
            $res['generate_audio'] = $this->generateAudio;
        }
        if (null !== $this->expandScript) {
            $res['expand_script'] = $this->expandScript;
        }
        if (null !== $this->generateSubtitle) {
            $res['generate_subtitle'] = $this->generateSubtitle;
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
        if (null !== $this->fancyText) {
            $res['fancy_text'] = $this->fancyText;
        }
        if (null !== $this->videoStyle) {
            $res['video_style'] = $this->videoStyle;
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
        return $res;
    }
    /**
     * @param array $map
     * @return ExecAntcloudMarketingagentCreativeVideoRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['prompt'])){
            $model->prompt = $map['prompt'];
        }
        if(isset($map['input_elements'])){
            if(!empty($map['input_elements'])){
                $model->inputElements = [];
                $n = 0;
                foreach($map['input_elements'] as $item) {
                    $model->inputElements[$n++] = null !== $item ? CreativeAssetRef::fromMap($item) : $item;
                }
            }
        }
        if(isset($map['model'])){
            $model->model = $map['model'];
        }
        if(isset($map['scene'])){
            $model->scene = $map['scene'];
        }
        if(isset($map['ratio'])){
            $model->ratio = $map['ratio'];
        }
        if(isset($map['duration'])){
            $model->duration = $map['duration'];
        }
        if(isset($map['resolution'])){
            $model->resolution = $map['resolution'];
        }
        if(isset($map['generate_audio'])){
            $model->generateAudio = $map['generate_audio'];
        }
        if(isset($map['expand_script'])){
            $model->expandScript = $map['expand_script'];
        }
        if(isset($map['generate_subtitle'])){
            $model->generateSubtitle = $map['generate_subtitle'];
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
        if(isset($map['fancy_text'])){
            $model->fancyText = $map['fancy_text'];
        }
        if(isset($map['video_style'])){
            $model->videoStyle = $map['video_style'];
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
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    // 视频描述，文生视频、图生视频均不能为空
    /**
     * @var string
     */
    public $prompt;

    // 参考图片，最多 5 张；不传或空数组表示文生视频
    /**
     * @var CreativeAssetRef[]
     */
    public $inputElements;

    // 模型标识，不传使用服务端默认模型；可用值需与上游确认
    /**
     * @var string
     */
    public $model;

    // STORE_VISIT_VIDEO：探店视频；PRODUCT_PROMOTION_VIDEO：带货视频
    /**
     * @var string
     */
    public $scene;

    // 支持 9:16、1:1、16:9、4:3、3:4，默认 9:16
    /**
     * @var string
     */
    public $ratio;

    // 视频时长，单位秒，4～30 的整数，默认 15
    /**
     * @var int
     */
    public $duration;

    // 分辨率，支持 480、720、1080，默认 720
    /**
     * @var int
     */
    public $resolution;

    // 是否生成音频，默认 true
    /**
     * @var bool
     */
    public $generateAudio;

    // 是否扩写脚本，默认true
    /**
     * @var bool
     */
    public $expandScript;

    // 是否生成字幕，默认 true
    /**
     * @var bool
     */
    public $generateSubtitle;

    // 统一多模态参考素材；entity_id 与 prompt 中 @{名称,entityId} 对应。source_type 支持 MATERIAL、AFTS、URL；URL 时 path 传外部可访问的绝对 URL，与 input_elements 的外部 URL 用法一致。后端需校验 URL 并解析/转存供算法访问。与 input_elements 不可同时非空；支持图片、音频、视频及跨模态实体绑定。纯音频输入不支持，音频+视频可用。
    /**
     * @var CreativeVideoAssetRef[]
     */
    public $mediaRefs;

    // 是否开启花字
    /**
     * @var bool
     */
    public $fancyText;

    // 视频风格，可选值为 AI_RECOMMEND（AI推荐，默认）、FOOD_BLOGGER（美食博主风）、LIFE_RECORD（生活记录风）、QUALITY_STORE_VISIT（品质探店风）。
    /**
     * @var string
     */
    public $videoStyle;

    // 配音人设，可选值为 AI_RECOMMEND（AI推荐，默认）、LIVELY_FEMALE（活泼小姐姐）、WARM_FEMALE（温暖女声）、STEADY_MALE（沉稳男声）。
    /**
     * @var string
     */
    public $voicePersona;

    // 背景音乐模式，支持 AI_RECOMMEND（AI 推荐，默认）、NONE（无背景音乐）和 CUSTOM（指定风格）。CUSTOM 时必须传 bgm_style，其余模式不能传 bgm_style。
    /**
     * @var string
     */
    public $bgmMode;

    // 背景音乐风格，仅在 bgm_mode 为 CUSTOM 时必填。支持 LIGHT_WARM（轻快温暖）、FRESH_NATURAL（清新自然）、ENERGETIC（活力动感）、SOOTHING（舒缓治愈）、QUALITY_ATMOSPHERE（质感氛围）。
    /**
     * @var string
     */
    public $bgmStyle;

}
