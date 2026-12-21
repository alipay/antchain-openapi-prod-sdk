<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

use AntChain\CREATIVERENDER\Models\Clip;

class MediaItem extends Model {
    protected $_name = [
        'mediaId' => 'media_id',
        'entityId' => 'entity_id',
        'type' => 'type',
        'mediaUrl' => 'media_url',
        'mediaCaption' => 'media_caption',
        'usable' => 'usable',
        'optimize' => 'optimize',
        'evalResult' => 'eval_result',
        'weight' => 'weight',
        'clips' => 'clips',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->mediaId) {
            $res['media_id'] = $this->mediaId;
        }
        if (null !== $this->entityId) {
            $res['entity_id'] = $this->entityId;
        }
        if (null !== $this->type) {
            $res['type'] = $this->type;
        }
        if (null !== $this->mediaUrl) {
            $res['media_url'] = $this->mediaUrl;
        }
        if (null !== $this->mediaCaption) {
            $res['media_caption'] = $this->mediaCaption;
        }
        if (null !== $this->usable) {
            $res['usable'] = $this->usable;
        }
        if (null !== $this->optimize) {
            $res['optimize'] = $this->optimize;
        }
        if (null !== $this->evalResult) {
            $res['eval_result'] = $this->evalResult;
        }
        if (null !== $this->weight) {
            $res['weight'] = $this->weight;
        }
        if (null !== $this->clips) {
            $res['clips'] = [];
            if(null !== $this->clips && is_array($this->clips)){
                $n = 0;
                foreach($this->clips as $item){
                    $res['clips'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        return $res;
    }
    /**
     * @param array $map
     * @return MediaItem
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['media_id'])){
            $model->mediaId = $map['media_id'];
        }
        if(isset($map['entity_id'])){
            $model->entityId = $map['entity_id'];
        }
        if(isset($map['type'])){
            $model->type = $map['type'];
        }
        if(isset($map['media_url'])){
            $model->mediaUrl = $map['media_url'];
        }
        if(isset($map['media_caption'])){
            $model->mediaCaption = $map['media_caption'];
        }
        if(isset($map['usable'])){
            $model->usable = $map['usable'];
        }
        if(isset($map['optimize'])){
            $model->optimize = $map['optimize'];
        }
        if(isset($map['eval_result'])){
            $model->evalResult = $map['eval_result'];
        }
        if(isset($map['weight'])){
            $model->weight = $map['weight'];
        }
        if(isset($map['clips'])){
            if(!empty($map['clips'])){
                $model->clips = [];
                $n = 0;
                foreach($map['clips'] as $item) {
                    $model->clips[$n++] = null !== $item ? Clip::fromMap($item) : $item;
                }
            }
        }
        return $model;
    }
    /**
     * @example 
     * @var string
     */
    public $mediaId;

    /**
     * @example 
     * @var string
     */
    public $entityId;

    /**
     * @example 
     * @var string
     */
    public $type;

    /**
     * @example 
     * @var string
     */
    public $mediaUrl;

    /**
     * @example 
     * @var string
     */
    public $mediaCaption;

    /**
     * @example 
     * @var bool
     */
    public $usable;

    /**
     * @example 
     * @var string
     */
    public $optimize;

    /**
     * @example 
     * @var string
     */
    public $evalResult;

    /**
     * @example 
     * @var int
     */
    public $weight;

    /**
     * @example 
     * @var Clip[]
     */
    public $clips;

}
