// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class OpenApiExpertAssetItem extends TeaModel {
    // 资产插件ID
    /**
     * <strong>example:</strong>
     * <p>computer-endpoint-mcp</p>
     */
    @NameInMap("plugin_id")
    @Validation(required = true)
    public String pluginId;

    // 资产名称
    /**
     * <strong>example:</strong>
     * <p>电脑操作端点</p>
     */
    @NameInMap("name")
    @Validation(required = true)
    public String name;

    // 资产类型：SKILL/MCP
    /**
     * <strong>example:</strong>
     * <p>MCP</p>
     */
    @NameInMap("type")
    @Validation(required = true)
    public String type;

    // 资产修订号
    /**
     * <strong>example:</strong>
     * <p>3</p>
     */
    @NameInMap("revision")
    @Validation(required = true)
    public String revision;

    public static OpenApiExpertAssetItem build(java.util.Map<String, ?> map) throws Exception {
        OpenApiExpertAssetItem self = new OpenApiExpertAssetItem();
        return TeaModel.build(map, self);
    }

    public OpenApiExpertAssetItem setPluginId(String pluginId) {
        this.pluginId = pluginId;
        return this;
    }
    public String getPluginId() {
        return this.pluginId;
    }

    public OpenApiExpertAssetItem setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public OpenApiExpertAssetItem setType(String type) {
        this.type = type;
        return this;
    }
    public String getType() {
        return this.type;
    }

    public OpenApiExpertAssetItem setRevision(String revision) {
        this.revision = revision;
        return this;
    }
    public String getRevision() {
        return this.revision;
    }

}
