<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\GESAAS_SPI\Models;

use AlibabaCloud\Tea\Model;

use AntChain\GESAAS_SPI\Models\FailOrderDetail;

class OrderSyncResult extends Model {
    protected $_name = [
        'totalCount' => 'total_count',
        'successCount' => 'success_count',
        'failCount' => 'fail_count',
        'failList' => 'fail_list',
    ];
    public function validate() {
        Model::validateRequired('totalCount', $this->totalCount, true);
        Model::validateRequired('successCount', $this->successCount, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->totalCount) {
            $res['total_count'] = $this->totalCount;
        }
        if (null !== $this->successCount) {
            $res['success_count'] = $this->successCount;
        }
        if (null !== $this->failCount) {
            $res['fail_count'] = $this->failCount;
        }
        if (null !== $this->failList) {
            $res['fail_list'] = [];
            if(null !== $this->failList && is_array($this->failList)){
                $n = 0;
                foreach($this->failList as $item){
                    $res['fail_list'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        return $res;
    }
    /**
     * @param array $map
     * @return OrderSyncResult
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['total_count'])){
            $model->totalCount = $map['total_count'];
        }
        if(isset($map['success_count'])){
            $model->successCount = $map['success_count'];
        }
        if(isset($map['fail_count'])){
            $model->failCount = $map['fail_count'];
        }
        if(isset($map['fail_list'])){
            if(!empty($map['fail_list'])){
                $model->failList = [];
                $n = 0;
                foreach($map['fail_list'] as $item) {
                    $model->failList[$n++] = null !== $item ? FailOrderDetail::fromMap($item) : $item;
                }
            }
        }
        return $model;
    }
    // 订单总数
    /**
     * @example 20
     * @var int
     */
    public $totalCount;

    // 成功数量
    /**
     * @example 12
     * @var int
     */
    public $successCount;

    // 失败数量
    /**
     * @example 8
     * @var int
     */
    public $failCount;

    // 失败订单列表
    /**
     * @example undefined
     * @var FailOrderDetail[]
     */
    public $failList;

}
