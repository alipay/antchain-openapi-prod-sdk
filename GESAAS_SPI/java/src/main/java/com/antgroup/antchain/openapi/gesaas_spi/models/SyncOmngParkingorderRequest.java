// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.gesaas_spi.models;

import com.aliyun.tea.*;

public class SyncOmngParkingorderRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 请求ID
    @NameInMap("request_id")
    @Validation(required = true)
    public String requestId;

    // 订单信息
    @NameInMap("order_list")
    @Validation(required = true)
    public java.util.List<ParkingOrder> orderList;

    public static SyncOmngParkingorderRequest build(java.util.Map<String, ?> map) throws Exception {
        SyncOmngParkingorderRequest self = new SyncOmngParkingorderRequest();
        return TeaModel.build(map, self);
    }

    public SyncOmngParkingorderRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public SyncOmngParkingorderRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public SyncOmngParkingorderRequest setRequestId(String requestId) {
        this.requestId = requestId;
        return this;
    }
    public String getRequestId() {
        return this.requestId;
    }

    public SyncOmngParkingorderRequest setOrderList(java.util.List<ParkingOrder> orderList) {
        this.orderList = orderList;
        return this;
    }
    public java.util.List<ParkingOrder> getOrderList() {
        return this.orderList;
    }

}
