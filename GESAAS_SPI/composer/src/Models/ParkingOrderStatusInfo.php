<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\GESAAS_SPI\Models;

use AlibabaCloud\Tea\Model;

class ParkingOrderStatusInfo extends Model {
    protected $_name = [
        'orderNo' => 'order_no',
        'status' => 'status',
        'plateColor' => 'plate_color',
        'plateNumber' => 'plate_number',
        'payAmount' => 'pay_amount',
        'payTime' => 'pay_time',
    ];
    public function validate() {
        Model::validateRequired('orderNo', $this->orderNo, true);
        Model::validateRequired('status', $this->status, true);
        Model::validateRequired('payAmount', $this->payAmount, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->orderNo) {
            $res['order_no'] = $this->orderNo;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->plateColor) {
            $res['plate_color'] = $this->plateColor;
        }
        if (null !== $this->plateNumber) {
            $res['plate_number'] = $this->plateNumber;
        }
        if (null !== $this->payAmount) {
            $res['pay_amount'] = $this->payAmount;
        }
        if (null !== $this->payTime) {
            $res['pay_time'] = $this->payTime;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ParkingOrderStatusInfo
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['order_no'])){
            $model->orderNo = $map['order_no'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['plate_color'])){
            $model->plateColor = $map['plate_color'];
        }
        if(isset($map['plate_number'])){
            $model->plateNumber = $map['plate_number'];
        }
        if(isset($map['pay_amount'])){
            $model->payAmount = $map['pay_amount'];
        }
        if(isset($map['pay_time'])){
            $model->payTime = $map['pay_time'];
        }
        return $model;
    }
    // 订单编码
    /**
     * @example 1798234932684395
     * @var string
     */
    public $orderNo;

    // 订单状态 0-待支付 1-支付中 2-已支付 3-作废 4-支付失败
    /**
     * @example 1
     * @var int
     */
    public $status;

    // 车牌颜色
    /**
     * @example 01
     * @var string
     */
    public $plateColor;

    // 车牌号
    /**
     * @example 鲁B01C01
     * @var string
     */
    public $plateNumber;

    // 支付金额
    /**
     * @example 23.89
     * @var string
     */
    public $payAmount;

    // 支付时间
    /**
     * @example 2026-06-10 10:09:01
     * @var string
     */
    public $payTime;

}
