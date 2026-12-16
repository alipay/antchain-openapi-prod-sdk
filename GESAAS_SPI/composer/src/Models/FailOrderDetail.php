<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\GESAAS_SPI\Models;

use AlibabaCloud\Tea\Model;

class FailOrderDetail extends Model {
    protected $_name = [
        'orderNo' => 'order_no',
        'reason' => 'reason',
    ];
    public function validate() {
        Model::validateRequired('orderNo', $this->orderNo, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->orderNo) {
            $res['order_no'] = $this->orderNo;
        }
        if (null !== $this->reason) {
            $res['reason'] = $this->reason;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return FailOrderDetail
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['order_no'])){
            $model->orderNo = $map['order_no'];
        }
        if(isset($map['reason'])){
            $model->reason = $map['reason'];
        }
        return $model;
    }
    // 订单号
    /**
     * @example 1798234932684395
     * @var string
     */
    public $orderNo;

    // 失败原因
    /**
     * @example 订单处理失败
     * @var string
     */
    public $reason;

}
