// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.marketing.models;

import com.aliyun.tea.*;

public class QueryDiscountActivityRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    // 商品内部编码，例如 SYTJFM01237225。
    @NameInMap("commodity_code")
    @Validation(required = true)
    public String commodityCode;

    // 活动渠道。OFFICIAL_SITE 为官网折扣，CONTRACT 为合同折扣。
    @NameInMap("activity_type")
    @Validation(required = true)
    public String activityType;

    // 查询活动有效期的业务时点，Unix 毫秒时间戳。省略时使用服务端当前时间。
    @NameInMap("biz_time")
    @Validation(pattern = "\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})")
    public String bizTime;

    // true 查询规格折扣，false 查询整商品折扣。
    @NameInMap("spec_discount")
    @Validation(required = true)
    public Boolean specDiscount;

    // specDiscount=true 时至少传一组规格键值。false 时可省略，传入时也不参与匹配。
    @NameInMap("specs")
    @Validation(required = true)
    public java.util.List<DiscountSpecValueVO> specs;

    public static QueryDiscountActivityRequest build(java.util.Map<String, ?> map) throws Exception {
        QueryDiscountActivityRequest self = new QueryDiscountActivityRequest();
        return TeaModel.build(map, self);
    }

    public QueryDiscountActivityRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public QueryDiscountActivityRequest setCommodityCode(String commodityCode) {
        this.commodityCode = commodityCode;
        return this;
    }
    public String getCommodityCode() {
        return this.commodityCode;
    }

    public QueryDiscountActivityRequest setActivityType(String activityType) {
        this.activityType = activityType;
        return this;
    }
    public String getActivityType() {
        return this.activityType;
    }

    public QueryDiscountActivityRequest setBizTime(String bizTime) {
        this.bizTime = bizTime;
        return this;
    }
    public String getBizTime() {
        return this.bizTime;
    }

    public QueryDiscountActivityRequest setSpecDiscount(Boolean specDiscount) {
        this.specDiscount = specDiscount;
        return this;
    }
    public Boolean getSpecDiscount() {
        return this.specDiscount;
    }

    public QueryDiscountActivityRequest setSpecs(java.util.List<DiscountSpecValueVO> specs) {
        this.specs = specs;
        return this;
    }
    public java.util.List<DiscountSpecValueVO> getSpecs() {
        return this.specs;
    }

}
