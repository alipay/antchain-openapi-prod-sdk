// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ato.models;

import com.aliyun.tea.*;

public class CloseAcctTradeorderRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 平台的统一社会信用代码，长度大于0小于等于200
    @NameInMap("platform_id")
    @Validation(required = true)
    public String platformId;

    // 签约单号，长度不可超过50
    @NameInMap("order_id")
    @Validation(required = true)
    public String orderId;

    // 交易订单号，长度大于6小于50
    @NameInMap("acct_trade_order_id")
    @Validation(required = true)
    public String acctTradeOrderId;

    // 关闭原因：PENALTY_PAID_OTHER（违约款已通过其他途径支付）、PLATFORM_TERMINATE（平台终止）
    @NameInMap("close_reason")
    @Validation(required = true)
    public String closeReason;

    // 关闭描述，长度小于等于64
    @NameInMap("close_desc")
    public String closeDesc;

    public static CloseAcctTradeorderRequest build(java.util.Map<String, ?> map) throws Exception {
        CloseAcctTradeorderRequest self = new CloseAcctTradeorderRequest();
        return TeaModel.build(map, self);
    }

    public CloseAcctTradeorderRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public CloseAcctTradeorderRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public CloseAcctTradeorderRequest setPlatformId(String platformId) {
        this.platformId = platformId;
        return this;
    }
    public String getPlatformId() {
        return this.platformId;
    }

    public CloseAcctTradeorderRequest setOrderId(String orderId) {
        this.orderId = orderId;
        return this;
    }
    public String getOrderId() {
        return this.orderId;
    }

    public CloseAcctTradeorderRequest setAcctTradeOrderId(String acctTradeOrderId) {
        this.acctTradeOrderId = acctTradeOrderId;
        return this;
    }
    public String getAcctTradeOrderId() {
        return this.acctTradeOrderId;
    }

    public CloseAcctTradeorderRequest setCloseReason(String closeReason) {
        this.closeReason = closeReason;
        return this;
    }
    public String getCloseReason() {
        return this.closeReason;
    }

    public CloseAcctTradeorderRequest setCloseDesc(String closeDesc) {
        this.closeDesc = closeDesc;
        return this;
    }
    public String getCloseDesc() {
        return this.closeDesc;
    }

}
