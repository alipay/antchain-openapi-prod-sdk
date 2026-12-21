<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

class ShotClip extends Model {
    protected $_name = [
        'clipId' => 'clip_id',
        'frameUrl' => 'frame_url',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->clipId) {
            $res['clip_id'] = $this->clipId;
        }
        if (null !== $this->frameUrl) {
            $res['frame_url'] = $this->frameUrl;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ShotClip
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['clip_id'])){
            $model->clipId = $map['clip_id'];
        }
        if(isset($map['frame_url'])){
            $model->frameUrl = $map['frame_url'];
        }
        return $model;
    }
    /**
     * @example 
     * @var string
     */
    public $clipId;

    /**
     * @example 
     * @var string
     */
    public $frameUrl;

}
