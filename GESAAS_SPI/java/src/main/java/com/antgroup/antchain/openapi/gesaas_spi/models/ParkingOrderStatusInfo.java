// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.gesaas_spi.models;

import com.aliyun.tea.*;

public class ParkingOrderStatusInfo extends TeaModel {
    // 订单编码
    /**
     * <strong>example:</strong>
     * <p>1798234932684395</p>
     */
    @NameInMap("order_no")
    @Validation(required = true)
    public String orderNo;

    // 订单状态 0-待支付 1-支付中 2-已支付 3-作废 4-支付失败
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("status")
    @Validation(required = true)
    public Long status;

    // 车牌颜色
    /**
     * <strong>example:</strong>
     * <p>01</p>
     */
    @NameInMap("plate_color")
    public String plateColor;

    // 车牌号
    /**
     * <strong>example:</strong>
     * <p>鲁B01C01</p>
     */
    @NameInMap("plate_number")
    public String plateNumber;

    // 支付金额
    /**
     * <strong>example:</strong>
     * <p>23.89</p>
     */
    @NameInMap("pay_amount")
    @Validation(required = true)
    public String payAmount;

    // 支付时间
    /**
     * <strong>example:</strong>
     * <p>2026-06-10 10:09:01</p>
     */
    @NameInMap("pay_time")
    public String payTime;

    public static ParkingOrderStatusInfo build(java.util.Map<String, ?> map) throws Exception {
        ParkingOrderStatusInfo self = new ParkingOrderStatusInfo();
        return TeaModel.build(map, self);
    }

    public ParkingOrderStatusInfo setOrderNo(String orderNo) {
        this.orderNo = orderNo;
        return this;
    }
    public String getOrderNo() {
        return this.orderNo;
    }

    public ParkingOrderStatusInfo setStatus(Long status) {
        this.status = status;
        return this;
    }
    public Long getStatus() {
        return this.status;
    }

    public ParkingOrderStatusInfo setPlateColor(String plateColor) {
        this.plateColor = plateColor;
        return this;
    }
    public String getPlateColor() {
        return this.plateColor;
    }

    public ParkingOrderStatusInfo setPlateNumber(String plateNumber) {
        this.plateNumber = plateNumber;
        return this;
    }
    public String getPlateNumber() {
        return this.plateNumber;
    }

    public ParkingOrderStatusInfo setPayAmount(String payAmount) {
        this.payAmount = payAmount;
        return this;
    }
    public String getPayAmount() {
        return this.payAmount;
    }

    public ParkingOrderStatusInfo setPayTime(String payTime) {
        this.payTime = payTime;
        return this;
    }
    public String getPayTime() {
        return this.payTime;
    }

}
