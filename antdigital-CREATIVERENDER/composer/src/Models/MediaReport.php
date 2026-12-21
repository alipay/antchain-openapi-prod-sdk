<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

use AntChain\CREATIVERENDER\Models\MediaItem;

class MediaReport extends Model {
    protected $_name = [
        'imageCount' => 'image_count',
        'videoCount' => 'video_count',
        'audioCount' => 'audio_count',
        'items' => 'items',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->imageCount) {
            $res['image_count'] = $this->imageCount;
        }
        if (null !== $this->videoCount) {
            $res['video_count'] = $this->videoCount;
        }
        if (null !== $this->audioCount) {
            $res['audio_count'] = $this->audioCount;
        }
        if (null !== $this->items) {
            $res['items'] = [];
            if(null !== $this->items && is_array($this->items)){
                $n = 0;
                foreach($this->items as $item){
                    $res['items'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        return $res;
    }
    /**
     * @param array $map
     * @return MediaReport
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['image_count'])){
            $model->imageCount = $map['image_count'];
        }
        if(isset($map['video_count'])){
            $model->videoCount = $map['video_count'];
        }
        if(isset($map['audio_count'])){
            $model->audioCount = $map['audio_count'];
        }
        if(isset($map['items'])){
            if(!empty($map['items'])){
                $model->items = [];
                $n = 0;
                foreach($map['items'] as $item) {
                    $model->items[$n++] = null !== $item ? MediaItem::fromMap($item) : $item;
                }
            }
        }
        return $model;
    }
    /**
     * @example 
     * @var int
     */
    public $imageCount;

    /**
     * @example 
     * @var int
     */
    public $videoCount;

    /**
     * @example 
     * @var int
     */
    public $audioCount;

    /**
     * @example 
     * @var MediaItem[]
     */
    public $items;

}
