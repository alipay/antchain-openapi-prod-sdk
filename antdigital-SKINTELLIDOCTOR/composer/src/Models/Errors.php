<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\SKINTELLIDOCTOR\Models;

use AlibabaCloud\Tea\Model;

class Errors extends Model {
    protected $_name = [
        'index' => 'index',
        'dataid' => 'dataid',
        'reason' => 'reason',
    ];
    public function validate() {
        Model::validateRequired('index', $this->index, true);
        Model::validateRequired('dataid', $this->dataid, true);
        Model::validateRequired('reason', $this->reason, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->index) {
            $res['index'] = $this->index;
        }
        if (null !== $this->dataid) {
            $res['dataid'] = $this->dataid;
        }
        if (null !== $this->reason) {
            $res['reason'] = $this->reason;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return Errors
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['index'])){
            $model->index = $map['index'];
        }
        if(isset($map['dataid'])){
            $model->dataid = $map['dataid'];
        }
        if(isset($map['reason'])){
            $model->reason = $map['reason'];
        }
        return $model;
    }
    // 在 dataList 中的位置（0-based），方便定位是哪条数据出了问题
    /**
     * @example 1
     * @var int
     */
    public $index;

    // 被拒绝数据的 dataId
    /**
     * @example xxx
     * @var string
     */
    public $dataid;

    // 拒绝原因
    /**
     * @example xxx
     * @var string
     */
    public $reason;

}
