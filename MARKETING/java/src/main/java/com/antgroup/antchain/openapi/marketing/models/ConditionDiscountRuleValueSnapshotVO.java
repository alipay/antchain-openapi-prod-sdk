// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.marketing.models;

import com.aliyun.tea.*;

public class ConditionDiscountRuleValueSnapshotVO extends TeaModel {
    // 规格值编码，与同一条件 values 中的编码对应。
    /**
     * <strong>example:</strong>
     * <p>qwen3.7</p>
     */
    @NameInMap("value_code")
    @Validation(required = true)
    public String valueCode;

    // 规则保存时的规格值展示名称。
    /**
     * <strong>example:</strong>
     * <p>qwen3.7</p>
     */
    @NameInMap("value_name_snapshot")
    @Validation(required = true)
    public String valueNameSnapshot;

    public static ConditionDiscountRuleValueSnapshotVO build(java.util.Map<String, ?> map) throws Exception {
        ConditionDiscountRuleValueSnapshotVO self = new ConditionDiscountRuleValueSnapshotVO();
        return TeaModel.build(map, self);
    }

    public ConditionDiscountRuleValueSnapshotVO setValueCode(String valueCode) {
        this.valueCode = valueCode;
        return this;
    }
    public String getValueCode() {
        return this.valueCode;
    }

    public ConditionDiscountRuleValueSnapshotVO setValueNameSnapshot(String valueNameSnapshot) {
        this.valueNameSnapshot = valueNameSnapshot;
        return this;
    }
    public String getValueNameSnapshot() {
        return this.valueNameSnapshot;
    }

}
