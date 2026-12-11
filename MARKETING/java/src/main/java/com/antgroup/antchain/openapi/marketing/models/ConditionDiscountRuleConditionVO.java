// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.marketing.models;

import com.aliyun.tea.*;

public class ConditionDiscountRuleConditionVO extends TeaModel {
    // 定价条件编码，对应请求中 specs[].key，例如 MODEL。
    /**
     * <strong>example:</strong>
     * <p>MODEL</p>
     */
    @NameInMap("condition_code")
    @Validation(required = true)
    public String conditionCode;

    // 规则运算符。EQU 表示相等，IN 表示属于取值列表。
    /**
     * <strong>example:</strong>
     * <p>EQU</p>
     */
    @NameInMap("operator")
    @Validation(required = true)
    public String operator;

    // 配置允许的全部规格取值编码，可能包含本次请求未选中的值。EQU 下只有一个值。
    /**
     * <strong>example:</strong>
     * <p>[                                 &quot;qwen3.7&quot;,                                 &quot;happyhorse-1.1-r2v&quot;                             ]</p>
     */
    @NameInMap("values")
    @Validation(required = true)
    public java.util.List<String> values;

    // 条件配置时的展示名称快照，例如「模型」或「模型提供商」，用于界面展示。
    /**
     * <strong>example:</strong>
     * <p>模型</p>
     */
    @NameInMap("condition_name_snapshot")
    @Validation(required = true)
    public String conditionNameSnapshot;

    // 已保存的规格值展示快照。使用 valueCode 与 values 中的编码关联。
    /**
     * <strong>example:</strong>
     * <p>[{&quot;valueNameSnapshot&quot;:&quot;qwen3.7&quot;,&quot;valueCode&quot;:&quot;qwen3.7&quot;,&quot;$type&quot;:&quot;cn.com.antcloud.acmarketingcore.common.service.facade.vo.conditiondiscount.ConditionDiscountRuleValueSnapshotVO&quot;},{&quot;valueNameSnapshot&quot;:&quot;happyhorse-1.1-r2v&quot;,&quot;valueCode&quot;:&quot;happyhorse-1.1-r2v&quot;}]</p>
     */
    @NameInMap("value_snapshots")
    @Validation(required = true)
    public java.util.List<ConditionDiscountRuleValueSnapshotVO> valueSnapshots;

    public static ConditionDiscountRuleConditionVO build(java.util.Map<String, ?> map) throws Exception {
        ConditionDiscountRuleConditionVO self = new ConditionDiscountRuleConditionVO();
        return TeaModel.build(map, self);
    }

    public ConditionDiscountRuleConditionVO setConditionCode(String conditionCode) {
        this.conditionCode = conditionCode;
        return this;
    }
    public String getConditionCode() {
        return this.conditionCode;
    }

    public ConditionDiscountRuleConditionVO setOperator(String operator) {
        this.operator = operator;
        return this;
    }
    public String getOperator() {
        return this.operator;
    }

    public ConditionDiscountRuleConditionVO setValues(java.util.List<String> values) {
        this.values = values;
        return this;
    }
    public java.util.List<String> getValues() {
        return this.values;
    }

    public ConditionDiscountRuleConditionVO setConditionNameSnapshot(String conditionNameSnapshot) {
        this.conditionNameSnapshot = conditionNameSnapshot;
        return this;
    }
    public String getConditionNameSnapshot() {
        return this.conditionNameSnapshot;
    }

    public ConditionDiscountRuleConditionVO setValueSnapshots(java.util.List<ConditionDiscountRuleValueSnapshotVO> valueSnapshots) {
        this.valueSnapshots = valueSnapshots;
        return this;
    }
    public java.util.List<ConditionDiscountRuleValueSnapshotVO> getValueSnapshots() {
        return this.valueSnapshots;
    }

}
