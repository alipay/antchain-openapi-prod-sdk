// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.marketing.models;

import com.aliyun.tea.*;

public class ModelDiscountQueryRequest extends TeaModel {
    // 商品内部编码
    /**
     * <strong>example:</strong>
     * <p>SYTJFM01237225</p>
     */
    @NameInMap("commodity_code")
    @Validation(required = true)
    public String commodityCode;

    // 活动渠道
    /**
     * <strong>example:</strong>
     * <p>OFFICIAL_SITE</p>
     */
    @NameInMap("activity_type")
    @Validation(required = true)
    public String activityType;

    // 查询活动有效期的业务时点，Unix 毫秒时间戳。省略时使用服务端当前时间。
    /**
     * <strong>example:</strong>
     * <p>1796714545000</p>
     */
    @NameInMap("biz_time")
    @Validation(required = true, pattern = "\\d{4}[-]\\d{1,2}[-]\\d{1,2}[T]\\d{2}:\\d{2}:\\d{2}([Z]|([\\.]\\d{1,9})?[\\+]\\d{2}[\\:]?\\d{2})")
    public String bizTime;

    // true 查询规格折扣，false 查询整商品折扣。
    /**
     * <strong>example:</strong>
     * <p>true</p>
     */
    @NameInMap("spec_discount")
    @Validation(required = true)
    public Boolean specDiscount;

    // specDiscount=true 时至少传一组规格键值。false 时可省略，传入时也不参与匹配。
    /**
     * <strong>example:</strong>
     * <p>[       {&quot;key&quot;: &quot;MODEL&quot;, &quot;value&quot;: &quot;qwen3.7&quot;},       {&quot;key&quot;: &quot;PROVIDER&quot;, &quot;value&quot;: &quot;default&quot;}     ]</p>
     */
    @NameInMap("specs")
    public java.util.List<DiscountSpecValueVO> specs;

    public static ModelDiscountQueryRequest build(java.util.Map<String, ?> map) throws Exception {
        ModelDiscountQueryRequest self = new ModelDiscountQueryRequest();
        return TeaModel.build(map, self);
    }

    public ModelDiscountQueryRequest setCommodityCode(String commodityCode) {
        this.commodityCode = commodityCode;
        return this;
    }
    public String getCommodityCode() {
        return this.commodityCode;
    }

    public ModelDiscountQueryRequest setActivityType(String activityType) {
        this.activityType = activityType;
        return this;
    }
    public String getActivityType() {
        return this.activityType;
    }

    public ModelDiscountQueryRequest setBizTime(String bizTime) {
        this.bizTime = bizTime;
        return this;
    }
    public String getBizTime() {
        return this.bizTime;
    }

    public ModelDiscountQueryRequest setSpecDiscount(Boolean specDiscount) {
        this.specDiscount = specDiscount;
        return this;
    }
    public Boolean getSpecDiscount() {
        return this.specDiscount;
    }

    public ModelDiscountQueryRequest setSpecs(java.util.List<DiscountSpecValueVO> specs) {
        this.specs = specs;
        return this;
    }
    public java.util.List<DiscountSpecValueVO> getSpecs() {
        return this.specs;
    }

}
