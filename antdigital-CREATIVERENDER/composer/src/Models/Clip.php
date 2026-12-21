<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

class Clip extends Model {
    protected $_name = [
        'clipId' => 'clip_id',
        'frameUrl' => 'frame_url',
        'inSec' => 'in_sec',
        'outSec' => 'out_sec',
        'caption' => 'caption',
        'aesScore' => 'aes_score',
        'subjectTag' => 'subject_tag',
        'cutBy' => 'cut_by',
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
        if (null !== $this->inSec) {
            $res['in_sec'] = $this->inSec;
        }
        if (null !== $this->outSec) {
            $res['out_sec'] = $this->outSec;
        }
        if (null !== $this->caption) {
            $res['caption'] = $this->caption;
        }
        if (null !== $this->aesScore) {
            $res['aes_score'] = $this->aesScore;
        }
        if (null !== $this->subjectTag) {
            $res['subject_tag'] = $this->subjectTag;
        }
        if (null !== $this->cutBy) {
            $res['cut_by'] = $this->cutBy;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return Clip
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['clip_id'])){
            $model->clipId = $map['clip_id'];
        }
        if(isset($map['frame_url'])){
            $model->frameUrl = $map['frame_url'];
        }
        if(isset($map['in_sec'])){
            $model->inSec = $map['in_sec'];
        }
        if(isset($map['out_sec'])){
            $model->outSec = $map['out_sec'];
        }
        if(isset($map['caption'])){
            $model->caption = $map['caption'];
        }
        if(isset($map['aes_score'])){
            $model->aesScore = $map['aes_score'];
        }
        if(isset($map['subject_tag'])){
            $model->subjectTag = $map['subject_tag'];
        }
        if(isset($map['cut_by'])){
            $model->cutBy = $map['cut_by'];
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

    /**
     * @example 
     * @var int
     */
    public $inSec;

    /**
     * @example 
     * @var int
     */
    public $outSec;

    /**
     * @example 
     * @var string
     */
    public $caption;

    /**
     * @example 
     * @var int
     */
    public $aesScore;

    /**
     * @example 
     * @var string
     */
    public $subjectTag;

    /**
     * @example 
     * @var string
     */
    public $cutBy;

}
