// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class TurnUsageBillingItem extends TeaModel {
    // 计费项标识
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("billing_item_id")
    @Validation(required = true)
    public String billingItemId;

    // 模型名
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("model")
    public String model;

    // 该组汇总
    /**
     * <strong>example:</strong>
     * <p>undefined</p>
     */
    @NameInMap("total_usage")
    @Validation(required = true)
    public TurnUsageTotal totalUsage;

    public static TurnUsageBillingItem build(java.util.Map<String, ?> map) throws Exception {
        TurnUsageBillingItem self = new TurnUsageBillingItem();
        return TeaModel.build(map, self);
    }

    public TurnUsageBillingItem setBillingItemId(String billingItemId) {
        this.billingItemId = billingItemId;
        return this;
    }
    public String getBillingItemId() {
        return this.billingItemId;
    }

    public TurnUsageBillingItem setModel(String model) {
        this.model = model;
        return this;
    }
    public String getModel() {
        return this.model;
    }

    public TurnUsageBillingItem setTotalUsage(TurnUsageTotal totalUsage) {
        this.totalUsage = totalUsage;
        return this;
    }
    public TurnUsageTotal getTotalUsage() {
        return this.totalUsage;
    }

}
