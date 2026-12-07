// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.resolveservice.models;

import com.aliyun.tea.*;

public class QueryCustomerOutcallRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 客户号
    @NameInMap("customer_account")
    @Validation(required = true)
    public String customerAccount;

    // 产品类型
    @NameInMap("product_type")
    @Validation(required = true)
    public String productType;

    // 本次计划拨打的手机号。多个号码时按号码逐个查询。
    @NameInMap("phone")
    @Validation(required = true)
    public String phone;

    // 拨打号码与客户的关系：1=本人，0=非本人（联系人/三方）。传其他值服务端按非本人处理
    @NameInMap("relation")
    @Validation(required = true)
    public String relation;

    // 本请求是否调用频次校验：默认 true（调用）；传 false 时本请求只查询逾期状态（原逻辑，不校验频次、不计数），不影响其他请求。频次校验实际生效需机构已在放开名单内（见 §5）
    @NameInMap("freq_check")
    public String freqCheck;

    public static QueryCustomerOutcallRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryCustomerOutcallRequest self = new QueryCustomerOutcallRequest();
        return TeaModel.build(map, self);
    }

    public QueryCustomerOutcallRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryCustomerOutcallRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public QueryCustomerOutcallRequest setCustomerAccount(String customerAccount) {
        this.customerAccount = customerAccount;
        return this;
    }
    public String getCustomerAccount() {
        return this.customerAccount;
    }

    public QueryCustomerOutcallRequest setProductType(String productType) {
        this.productType = productType;
        return this;
    }
    public String getProductType() {
        return this.productType;
    }

    public QueryCustomerOutcallRequest setPhone(String phone) {
        this.phone = phone;
        return this;
    }
    public String getPhone() {
        return this.phone;
    }

    public QueryCustomerOutcallRequest setRelation(String relation) {
        this.relation = relation;
        return this;
    }
    public String getRelation() {
        return this.relation;
    }

    public QueryCustomerOutcallRequest setFreqCheck(String freqCheck) {
        this.freqCheck = freqCheck;
        return this;
    }
    public String getFreqCheck() {
        return this.freqCheck;
    }

}
