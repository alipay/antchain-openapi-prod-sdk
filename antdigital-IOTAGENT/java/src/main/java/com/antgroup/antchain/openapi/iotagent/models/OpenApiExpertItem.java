// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class OpenApiExpertItem extends TeaModel {
    // 专家插件ID，即 ai_plugin.plugin_id，客户端按不透明字符串透传
    /**
     * <strong>example:</strong>
     * <p>computer-use</p>
     */
    @NameInMap("expert_id")
    @Validation(required = true)
    public String expertId;

    // 专家名称
    /**
     * <strong>example:</strong>
     * <p>电脑操作专家</p>
     */
    @NameInMap("name")
    @Validation(required = true)
    public String name;

    // 专家说明
    /**
     * <strong>example:</strong>
     * <p>使用已授权的客户端工具检查页面</p>
     */
    @NameInMap("description")
    @Validation(required = true)
    public String description;

    // 乐观修订号，从1开始
    /**
     * <strong>example:</strong>
     * <p>1</p>
     */
    @NameInMap("revision")
    @Validation(required = true)
    public String revision;

    // 是否可召唤
    /**
     * <strong>example:</strong>
     * <p>true</p>
     */
    @NameInMap("enabled")
    @Validation(required = true)
    public Boolean enabled;

    // 依赖状态：READY/DISABLED/DEPENDENCY_UNAVAILABLE
    /**
     * <strong>example:</strong>
     * <p>READY</p>
     */
    @NameInMap("availability")
    @Validation(required = true)
    public String availability;

    public static OpenApiExpertItem build(java.util.Map<String, ?> map) throws Exception {
        OpenApiExpertItem self = new OpenApiExpertItem();
        return TeaModel.build(map, self);
    }

    public OpenApiExpertItem setExpertId(String expertId) {
        this.expertId = expertId;
        return this;
    }
    public String getExpertId() {
        return this.expertId;
    }

    public OpenApiExpertItem setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public OpenApiExpertItem setDescription(String description) {
        this.description = description;
        return this;
    }
    public String getDescription() {
        return this.description;
    }

    public OpenApiExpertItem setRevision(String revision) {
        this.revision = revision;
        return this;
    }
    public String getRevision() {
        return this.revision;
    }

    public OpenApiExpertItem setEnabled(Boolean enabled) {
        this.enabled = enabled;
        return this;
    }
    public Boolean getEnabled() {
        return this.enabled;
    }

    public OpenApiExpertItem setAvailability(String availability) {
        this.availability = availability;
        return this;
    }
    public String getAvailability() {
        return this.availability;
    }

}
