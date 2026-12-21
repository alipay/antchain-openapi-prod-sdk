<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

use AntChain\CREATIVERENDER\Models\ShotClip;

class Shot extends Model {
    protected $_name = [
        'shotNumber' => 'shot_number',
        'mediaId' => 'media_id',
        'shotDetail' => 'shot_detail',
        'clips' => 'clips',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->shotNumber) {
            $res['shot_number'] = $this->shotNumber;
        }
        if (null !== $this->mediaId) {
            $res['media_id'] = $this->mediaId;
        }
        if (null !== $this->shotDetail) {
            $res['shot_detail'] = $this->shotDetail;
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
     * @return Shot
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['shot_number'])){
            $model->shotNumber = $map['shot_number'];
        }
        if(isset($map['media_id'])){
            $model->mediaId = $map['media_id'];
        }
        if(isset($map['shot_detail'])){
            $model->shotDetail = $map['shot_detail'];
        }
        if(isset($map['clips'])){
            if(!empty($map['clips'])){
                $model->clips = [];
                $n = 0;
                foreach($map['clips'] as $item) {
                    $model->clips[$n++] = null !== $item ? ShotClip::fromMap($item) : $item;
                }
            }
        }
        return $model;
    }
    /**
     * @example 
     * @var int
     */
    public $shotNumber;

    /**
     * @example 
     * @var string
     */
    public $mediaId;

    /**
     * @example 
     * @var string
     */
    public $shotDetail;

    /**
     * @example 
     * @var ShotClip[]
     */
    public $clips;

}
