// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.gesaas_spi.models;

import com.aliyun.tea.*;

public class ParkingOrder extends TeaModel {
    // 订单编码
    /**
     * <strong>example:</strong>
     * <p>ORC1798234932684395</p>
     */
    @NameInMap("order_no")
    @Validation(required = true)
    public String orderNo;

    // 数据来源渠道
    /**
     * <strong>example:</strong>
     * <p>huitingche</p>
     */
    @NameInMap("channel")
    @Validation(required = true)
    public String channel;

    // 车场编号
    /**
     * <strong>example:</strong>
     * <p>1798234932684395</p>
     */
    @NameInMap("parking_lot_code")
    @Validation(required = true)
    public String parkingLotCode;

    // 车场类型 1-路侧 2-路外
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("parking_lot_type")
    public Long parkingLotType;

    // 车场名称
    /**
     * <strong>example:</strong>
     * <p>xxx地下停车场</p>
     */
    @NameInMap("parking_lot_name")
    @Validation(required = true)
    public String parkingLotName;

    // 实际停车位置
    /**
     * <strong>example:</strong>
     * <p>xx市xx区xx街 x停车场</p>
     */
    @NameInMap("parking_location")
    public String parkingLocation;

    // 车牌颜色 01.黄底黑字 02.蓝底白字 06.黑底白字07.黄绿双色66.新能源 23.白底黑字 99.其他
    /**
     * <strong>example:</strong>
     * <p>02</p>
     */
    @NameInMap("plate_color")
    @Validation(required = true)
    public String plateColor;

    // 车牌号
    /**
     * <strong>example:</strong>
     * <p>鲁B01C01</p>
     */
    @NameInMap("plate_number")
    @Validation(required = true)
    public String plateNumber;

    // 车牌关联手机号
    /**
     * <strong>example:</strong>
     * <p>15770010001</p>
     */
    @NameInMap("plate_phone")
    public String platePhone;

    // 离场时间
    /**
     * <strong>example:</strong>
     * <p>2026-06-10 10:09:01</p>
     */
    @NameInMap("exit_time")
    @Validation(required = true)
    public String exitTime;

    // 订单金额
    /**
     * <strong>example:</strong>
     * <p>20.01</p>
     */
    @NameInMap("order_amount")
    @Validation(required = true)
    public String orderAmount;

    // 订单创建时间
    /**
     * <strong>example:</strong>
     * <p>2026-06-10 10:09:01</p>
     */
    @NameInMap("order_create_time")
    @Validation(required = true)
    public String orderCreateTime;

    // 停车时长（分钟）
    /**
     * <strong>example:</strong>
     * <p>32.6</p>
     */
    @NameInMap("minutes")
    @Validation(required = true)
    public String minutes;

    // 入场时间
    /**
     * <strong>example:</strong>
     * <p>2026-06-10 08:09:01</p>
     */
    @NameInMap("into_time")
    @Validation(required = true)
    public String intoTime;

    public static ParkingOrder build(java.util.Map<String, ?> map) throws Exception {
        ParkingOrder self = new ParkingOrder();
        return TeaModel.build(map, self);
    }

    public ParkingOrder setOrderNo(String orderNo) {
        this.orderNo = orderNo;
        return this;
    }
    public String getOrderNo() {
        return this.orderNo;
    }

    public ParkingOrder setChannel(String channel) {
        this.channel = channel;
        return this;
    }
    public String getChannel() {
        return this.channel;
    }

    public ParkingOrder setParkingLotCode(String parkingLotCode) {
        this.parkingLotCode = parkingLotCode;
        return this;
    }
    public String getParkingLotCode() {
        return this.parkingLotCode;
    }

    public ParkingOrder setParkingLotType(Long parkingLotType) {
        this.parkingLotType = parkingLotType;
        return this;
    }
    public Long getParkingLotType() {
        return this.parkingLotType;
    }

    public ParkingOrder setParkingLotName(String parkingLotName) {
        this.parkingLotName = parkingLotName;
        return this;
    }
    public String getParkingLotName() {
        return this.parkingLotName;
    }

    public ParkingOrder setParkingLocation(String parkingLocation) {
        this.parkingLocation = parkingLocation;
        return this;
    }
    public String getParkingLocation() {
        return this.parkingLocation;
    }

    public ParkingOrder setPlateColor(String plateColor) {
        this.plateColor = plateColor;
        return this;
    }
    public String getPlateColor() {
        return this.plateColor;
    }

    public ParkingOrder setPlateNumber(String plateNumber) {
        this.plateNumber = plateNumber;
        return this;
    }
    public String getPlateNumber() {
        return this.plateNumber;
    }

    public ParkingOrder setPlatePhone(String platePhone) {
        this.platePhone = platePhone;
        return this;
    }
    public String getPlatePhone() {
        return this.platePhone;
    }

    public ParkingOrder setExitTime(String exitTime) {
        this.exitTime = exitTime;
        return this;
    }
    public String getExitTime() {
        return this.exitTime;
    }

    public ParkingOrder setOrderAmount(String orderAmount) {
        this.orderAmount = orderAmount;
        return this;
    }
    public String getOrderAmount() {
        return this.orderAmount;
    }

    public ParkingOrder setOrderCreateTime(String orderCreateTime) {
        this.orderCreateTime = orderCreateTime;
        return this;
    }
    public String getOrderCreateTime() {
        return this.orderCreateTime;
    }

    public ParkingOrder setMinutes(String minutes) {
        this.minutes = minutes;
        return this;
    }
    public String getMinutes() {
        return this.minutes;
    }

    public ParkingOrder setIntoTime(String intoTime) {
        this.intoTime = intoTime;
        return this;
    }
    public String getIntoTime() {
        return this.intoTime;
    }

}
