// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.ato.models;

import com.aliyun.tea.*;

public class ResetAcctTradeorderbreachRequest extends TeaModel {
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

    // 撤销类型：BREACH_REVOCATION（平台主动撤销违约）、BUYER_WITHDRAW（买家主动撤销违约）
    @NameInMap("revoke_type")
    @Validation(required = true)
    public String revokeType;

    // 撤销描述，长度小于等于64
    @NameInMap("revoke_desc")
    public String revokeDesc;

    public static ResetAcctTradeorderbreachRequest build(java.util.Map<String, ?> map) throws Exception {
        ResetAcctTradeorderbreachRequest self = new ResetAcctTradeorderbreachRequest();
        return TeaModel.build(map, self);
    }

    public ResetAcctTradeorderbreachRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ResetAcctTradeorderbreachRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ResetAcctTradeorderbreachRequest setPlatformId(String platformId) {
        this.platformId = platformId;
        return this;
    }
    public String getPlatformId() {
        return this.platformId;
    }

    public ResetAcctTradeorderbreachRequest setOrderId(String orderId) {
        this.orderId = orderId;
        return this;
    }
    public String getOrderId() {
        return this.orderId;
    }

    public ResetAcctTradeorderbreachRequest setAcctTradeOrderId(String acctTradeOrderId) {
        this.acctTradeOrderId = acctTradeOrderId;
        return this;
    }
    public String getAcctTradeOrderId() {
        return this.acctTradeOrderId;
    }

    public ResetAcctTradeorderbreachRequest setRevokeType(String revokeType) {
        this.revokeType = revokeType;
        return this;
    }
    public String getRevokeType() {
        return this.revokeType;
    }

    public ResetAcctTradeorderbreachRequest setRevokeDesc(String revokeDesc) {
        this.revokeDesc = revokeDesc;
        return this;
    }
    public String getRevokeDesc() {
        return this.revokeDesc;
    }

}
