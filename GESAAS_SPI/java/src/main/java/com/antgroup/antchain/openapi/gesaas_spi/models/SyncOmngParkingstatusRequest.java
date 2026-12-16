// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.gesaas_spi.models;

import com.aliyun.tea.*;

public class SyncOmngParkingstatusRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 请求ID
    @NameInMap("request_id")
    @Validation(required = true)
    public String requestId;

    // 停车缴费订单状态信息
    @NameInMap("order_list")
    @Validation(required = true)
    public java.util.List<ParkingOrderStatusInfo> orderList;

    public static SyncOmngParkingstatusRequest build(java.util.Map<String, ?> map) throws Exception {
        SyncOmngParkingstatusRequest self = new SyncOmngParkingstatusRequest();
        return TeaModel.build(map, self);
    }

    public SyncOmngParkingstatusRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public SyncOmngParkingstatusRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public SyncOmngParkingstatusRequest setRequestId(String requestId) {
        this.requestId = requestId;
        return this;
    }
    public String getRequestId() {
        return this.requestId;
    }

    public SyncOmngParkingstatusRequest setOrderList(java.util.List<ParkingOrderStatusInfo> orderList) {
        this.orderList = orderList;
        return this;
    }
    public java.util.List<ParkingOrderStatusInfo> getOrderList() {
        return this.orderList;
    }

}
