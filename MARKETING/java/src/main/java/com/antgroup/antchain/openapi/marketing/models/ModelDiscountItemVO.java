// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.marketing.models;

import com.aliyun.tea.*;

public class ModelDiscountItemVO extends TeaModel {
    // 当前折扣明细适用的商品内部编码。
    /**
     * <strong>example:</strong>
     * <p>SYTJFM01237225</p>
     */
    @NameInMap("commodity_code")
    @Validation(required = true)
    public String commodityCode;

    // 十进制折扣系数，取值范围为 (0, 1]。"0.8" 表示八折，即原价乘以 0.8。
    /**
     * <strong>example:</strong>
     * <p>0.8</p>
     */
    @NameInMap("discount_value")
    @Validation(required = true)
    public String discountValue;

    // 该折扣规则组配置的完整规格条件。整商品折扣时为空数组。
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("conditions")
    @Validation(required = true)
    public java.util.List<ConditionDiscountRuleConditionVO> conditions;

    public static ModelDiscountItemVO build(java.util.Map<String, ?> map) throws Exception {
        ModelDiscountItemVO self = new ModelDiscountItemVO();
        return TeaModel.build(map, self);
    }

    public ModelDiscountItemVO setCommodityCode(String commodityCode) {
        this.commodityCode = commodityCode;
        return this;
    }
    public String getCommodityCode() {
        return this.commodityCode;
    }

    public ModelDiscountItemVO setDiscountValue(String discountValue) {
        this.discountValue = discountValue;
        return this;
    }
    public String getDiscountValue() {
        return this.discountValue;
    }

    public ModelDiscountItemVO setConditions(java.util.List<ConditionDiscountRuleConditionVO> conditions) {
        this.conditions = conditions;
        return this;
    }
    public java.util.List<ConditionDiscountRuleConditionVO> getConditions() {
        return this.conditions;
    }

}
