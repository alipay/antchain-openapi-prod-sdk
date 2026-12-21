// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class ExpertCatalogItem extends TeaModel {
    // 专家ID
    /**
     * <strong>example:</strong>
     * <p>expert_xxxxxxxx</p>
     */
    @NameInMap("expert_id")
    @Validation(required = true)
    public String expertId;

    // 专家名称
    /**
     * <strong>example:</strong>
     * <p>客服专家</p>
     */
    @NameInMap("name")
    @Validation(required = true)
    public String name;

    // 专家说明
    @NameInMap("description")
    public String description;

    public static ExpertCatalogItem build(java.util.Map<String, ?> map) throws Exception {
        ExpertCatalogItem self = new ExpertCatalogItem();
        return TeaModel.build(map, self);
    }

    public ExpertCatalogItem setExpertId(String expertId) {
        this.expertId = expertId;
        return this;
    }
    public String getExpertId() {
        return this.expertId;
    }

    public ExpertCatalogItem setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public ExpertCatalogItem setDescription(String description) {
        this.description = description;
        return this;
    }
    public String getDescription() {
        return this.description;
    }

}
