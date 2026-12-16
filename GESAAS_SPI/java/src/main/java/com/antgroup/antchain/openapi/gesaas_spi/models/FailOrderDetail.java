// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.gesaas_spi.models;

import com.aliyun.tea.*;

public class FailOrderDetail extends TeaModel {
    // 订单号
    /**
     * <strong>example:</strong>
     * <p>1798234932684395</p>
     */
    @NameInMap("order_no")
    @Validation(required = true)
    public String orderNo;

    // 失败原因
    /**
     * <strong>example:</strong>
     * <p>订单处理失败</p>
     */
    @NameInMap("reason")
    public String reason;

    public static FailOrderDetail build(java.util.Map<String, ?> map) throws Exception {
        FailOrderDetail self = new FailOrderDetail();
        return TeaModel.build(map, self);
    }

    public FailOrderDetail setOrderNo(String orderNo) {
        this.orderNo = orderNo;
        return this;
    }
    public String getOrderNo() {
        return this.orderNo;
    }

    public FailOrderDetail setReason(String reason) {
        this.reason = reason;
        return this;
    }
    public String getReason() {
        return this.reason;
    }

}
