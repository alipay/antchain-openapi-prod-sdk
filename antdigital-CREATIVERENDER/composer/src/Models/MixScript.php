<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

use AntChain\CREATIVERENDER\Models\Shot;

class MixScript extends Model {
    protected $_name = [
        'scriptIndex' => 'script_index',
        'summary' => 'summary',
        'needOriginal' => 'need_original',
        'direction' => 'direction',
        'shots' => 'shots',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->scriptIndex) {
            $res['script_index'] = $this->scriptIndex;
        }
        if (null !== $this->summary) {
            $res['summary'] = $this->summary;
        }
        if (null !== $this->needOriginal) {
            $res['need_original'] = $this->needOriginal;
        }
        if (null !== $this->direction) {
            $res['direction'] = $this->direction;
        }
        if (null !== $this->shots) {
            $res['shots'] = [];
            if(null !== $this->shots && is_array($this->shots)){
                $n = 0;
                foreach($this->shots as $item){
                    $res['shots'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        return $res;
    }
    /**
     * @param array $map
     * @return MixScript
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['script_index'])){
            $model->scriptIndex = $map['script_index'];
        }
        if(isset($map['summary'])){
            $model->summary = $map['summary'];
        }
        if(isset($map['need_original'])){
            $model->needOriginal = $map['need_original'];
        }
        if(isset($map['direction'])){
            $model->direction = $map['direction'];
        }
        if(isset($map['shots'])){
            if(!empty($map['shots'])){
                $model->shots = [];
                $n = 0;
                foreach($map['shots'] as $item) {
                    $model->shots[$n++] = null !== $item ? Shot::fromMap($item) : $item;
                }
            }
        }
        return $model;
    }
    /**
     * @example 
     * @var int
     */
    public $scriptIndex;

    /**
     * @example 
     * @var string
     */
    public $summary;

    /**
     * @example 
     * @var bool
     */
    public $needOriginal;

    /**
     * @example 
     * @var string
     */
    public $direction;

    /**
     * @example 
     * @var Shot[]
     */
    public $shots;

}
