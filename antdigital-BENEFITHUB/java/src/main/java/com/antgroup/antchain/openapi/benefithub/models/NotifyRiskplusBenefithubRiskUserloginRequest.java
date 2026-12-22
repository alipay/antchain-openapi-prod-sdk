// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.benefithub.models;

import com.aliyun.tea.*;

public class NotifyRiskplusBenefithubRiskUserloginRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 已授权的商品编码
    @NameInMap("commodity_code")
    @Validation(required = true)
    public String commodityCode;

    // 客户订单号，渠道内唯一
    @NameInMap("order_no")
    @Validation(required = true)
    public String orderNo;

    // 用户姓名
    @NameInMap("user_name")
    @Validation(required = true)
    public String userName;

    // 用户身份证号
    @NameInMap("cert_no")
    @Validation(required = true)
    public String certNo;

    // 用户手机号
    @NameInMap("mobile")
    @Validation(required = true)
    public String mobile;

    // 额外的扩展参数
    @NameInMap("extra_params")
    public String extraParams;

    public static NotifyRiskplusBenefithubRiskUserloginRequest build(java.util.Map<String, ?> map) throws Exception {
        NotifyRiskplusBenefithubRiskUserloginRequest self = new NotifyRiskplusBenefithubRiskUserloginRequest();
        return TeaModel.build(map, self);
    }

    public NotifyRiskplusBenefithubRiskUserloginRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public NotifyRiskplusBenefithubRiskUserloginRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public NotifyRiskplusBenefithubRiskUserloginRequest setCommodityCode(String commodityCode) {
        this.commodityCode = commodityCode;
        return this;
    }
    public String getCommodityCode() {
        return this.commodityCode;
    }

    public NotifyRiskplusBenefithubRiskUserloginRequest setOrderNo(String orderNo) {
        this.orderNo = orderNo;
        return this;
    }
    public String getOrderNo() {
        return this.orderNo;
    }

    public NotifyRiskplusBenefithubRiskUserloginRequest setUserName(String userName) {
        this.userName = userName;
        return this;
    }
    public String getUserName() {
        return this.userName;
    }

    public NotifyRiskplusBenefithubRiskUserloginRequest setCertNo(String certNo) {
        this.certNo = certNo;
        return this;
    }
    public String getCertNo() {
        return this.certNo;
    }

    public NotifyRiskplusBenefithubRiskUserloginRequest setMobile(String mobile) {
        this.mobile = mobile;
        return this;
    }
    public String getMobile() {
        return this.mobile;
    }

    public NotifyRiskplusBenefithubRiskUserloginRequest setExtraParams(String extraParams) {
        this.extraParams = extraParams;
        return this;
    }
    public String getExtraParams() {
        return this.extraParams;
    }

}
