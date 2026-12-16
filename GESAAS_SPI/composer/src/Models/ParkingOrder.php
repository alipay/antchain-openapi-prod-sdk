<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\GESAAS_SPI\Models;

use AlibabaCloud\Tea\Model;

class ParkingOrder extends Model {
    protected $_name = [
        'orderNo' => 'order_no',
        'channel' => 'channel',
        'parkingLotCode' => 'parking_lot_code',
        'parkingLotType' => 'parking_lot_type',
        'parkingLotName' => 'parking_lot_name',
        'parkingLocation' => 'parking_location',
        'plateColor' => 'plate_color',
        'plateNumber' => 'plate_number',
        'platePhone' => 'plate_phone',
        'exitTime' => 'exit_time',
        'orderAmount' => 'order_amount',
        'orderCreateTime' => 'order_create_time',
        'minutes' => 'minutes',
        'intoTime' => 'into_time',
    ];
    public function validate() {
        Model::validateRequired('orderNo', $this->orderNo, true);
        Model::validateRequired('channel', $this->channel, true);
        Model::validateRequired('parkingLotCode', $this->parkingLotCode, true);
        Model::validateRequired('parkingLotName', $this->parkingLotName, true);
        Model::validateRequired('plateColor', $this->plateColor, true);
        Model::validateRequired('plateNumber', $this->plateNumber, true);
        Model::validateRequired('exitTime', $this->exitTime, true);
        Model::validateRequired('orderAmount', $this->orderAmount, true);
        Model::validateRequired('orderCreateTime', $this->orderCreateTime, true);
        Model::validateRequired('minutes', $this->minutes, true);
        Model::validateRequired('intoTime', $this->intoTime, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->orderNo) {
            $res['order_no'] = $this->orderNo;
        }
        if (null !== $this->channel) {
            $res['channel'] = $this->channel;
        }
        if (null !== $this->parkingLotCode) {
            $res['parking_lot_code'] = $this->parkingLotCode;
        }
        if (null !== $this->parkingLotType) {
            $res['parking_lot_type'] = $this->parkingLotType;
        }
        if (null !== $this->parkingLotName) {
            $res['parking_lot_name'] = $this->parkingLotName;
        }
        if (null !== $this->parkingLocation) {
            $res['parking_location'] = $this->parkingLocation;
        }
        if (null !== $this->plateColor) {
            $res['plate_color'] = $this->plateColor;
        }
        if (null !== $this->plateNumber) {
            $res['plate_number'] = $this->plateNumber;
        }
        if (null !== $this->platePhone) {
            $res['plate_phone'] = $this->platePhone;
        }
        if (null !== $this->exitTime) {
            $res['exit_time'] = $this->exitTime;
        }
        if (null !== $this->orderAmount) {
            $res['order_amount'] = $this->orderAmount;
        }
        if (null !== $this->orderCreateTime) {
            $res['order_create_time'] = $this->orderCreateTime;
        }
        if (null !== $this->minutes) {
            $res['minutes'] = $this->minutes;
        }
        if (null !== $this->intoTime) {
            $res['into_time'] = $this->intoTime;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ParkingOrder
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['order_no'])){
            $model->orderNo = $map['order_no'];
        }
        if(isset($map['channel'])){
            $model->channel = $map['channel'];
        }
        if(isset($map['parking_lot_code'])){
            $model->parkingLotCode = $map['parking_lot_code'];
        }
        if(isset($map['parking_lot_type'])){
            $model->parkingLotType = $map['parking_lot_type'];
        }
        if(isset($map['parking_lot_name'])){
            $model->parkingLotName = $map['parking_lot_name'];
        }
        if(isset($map['parking_location'])){
            $model->parkingLocation = $map['parking_location'];
        }
        if(isset($map['plate_color'])){
            $model->plateColor = $map['plate_color'];
        }
        if(isset($map['plate_number'])){
            $model->plateNumber = $map['plate_number'];
        }
        if(isset($map['plate_phone'])){
            $model->platePhone = $map['plate_phone'];
        }
        if(isset($map['exit_time'])){
            $model->exitTime = $map['exit_time'];
        }
        if(isset($map['order_amount'])){
            $model->orderAmount = $map['order_amount'];
        }
        if(isset($map['order_create_time'])){
            $model->orderCreateTime = $map['order_create_time'];
        }
        if(isset($map['minutes'])){
            $model->minutes = $map['minutes'];
        }
        if(isset($map['into_time'])){
            $model->intoTime = $map['into_time'];
        }
        return $model;
    }
    // 订单编码
    /**
     * @example ORC1798234932684395
     * @var string
     */
    public $orderNo;

    // 数据来源渠道
    /**
     * @example huitingche
     * @var string
     */
    public $channel;

    // 车场编号
    /**
     * @example 1798234932684395
     * @var string
     */
    public $parkingLotCode;

    // 车场类型 1-路侧 2-路外
    /**
     * @example 1
     * @var int
     */
    public $parkingLotType;

    // 车场名称
    /**
     * @example xxx地下停车场
     * @var string
     */
    public $parkingLotName;

    // 实际停车位置
    /**
     * @example xx市xx区xx街 x停车场
     * @var string
     */
    public $parkingLocation;

    // 车牌颜色 01.黄底黑字 02.蓝底白字 06.黑底白字07.黄绿双色66.新能源 23.白底黑字 99.其他
    /**
     * @example 02
     * @var string
     */
    public $plateColor;

    // 车牌号
    /**
     * @example 鲁B01C01
     * @var string
     */
    public $plateNumber;

    // 车牌关联手机号
    /**
     * @example 15770010001
     * @var string
     */
    public $platePhone;

    // 离场时间
    /**
     * @example 2026-06-10 10:09:01
     * @var string
     */
    public $exitTime;

    // 订单金额
    /**
     * @example 20.01
     * @var string
     */
    public $orderAmount;

    // 订单创建时间
    /**
     * @example 2026-06-10 10:09:01
     * @var string
     */
    public $orderCreateTime;

    // 停车时长（分钟）
    /**
     * @example 32.6
     * @var string
     */
    public $minutes;

    // 入场时间
    /**
     * @example 2026-06-10 08:09:01
     * @var string
     */
    public $intoTime;

}
