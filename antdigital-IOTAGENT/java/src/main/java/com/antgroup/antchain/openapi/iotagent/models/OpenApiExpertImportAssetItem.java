// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class OpenApiExpertImportAssetItem extends TeaModel {
    // 专家包内依赖声明的 localId
    /**
     * <strong>example:</strong>
     * <p>computer</p>
     */
    @NameInMap("local_id")
    @Validation(required = true)
    public String localId;

    // 新建或复用的资产插件ID
    /**
     * <strong>example:</strong>
     * <p>computer-endpoint-mcp</p>
     */
    @NameInMap("plugin_id")
    @Validation(required = true)
    public String pluginId;

    // 资产类型：SKILL/MCP
    /**
     * <strong>example:</strong>
     * <p>MCP</p>
     */
    @NameInMap("type")
    @Validation(required = true)
    public String type;

    // 是否复用已有资产（false 为本次新建）
    /**
     * <strong>example:</strong>
     * <p>false</p>
     */
    @NameInMap("reused")
    @Validation(required = true)
    public Boolean reused;

    public static OpenApiExpertImportAssetItem build(java.util.Map<String, ?> map) throws Exception {
        OpenApiExpertImportAssetItem self = new OpenApiExpertImportAssetItem();
        return TeaModel.build(map, self);
    }

    public OpenApiExpertImportAssetItem setLocalId(String localId) {
        this.localId = localId;
        return this;
    }
    public String getLocalId() {
        return this.localId;
    }

    public OpenApiExpertImportAssetItem setPluginId(String pluginId) {
        this.pluginId = pluginId;
        return this;
    }
    public String getPluginId() {
        return this.pluginId;
    }

    public OpenApiExpertImportAssetItem setType(String type) {
        this.type = type;
        return this;
    }
    public String getType() {
        return this.type;
    }

    public OpenApiExpertImportAssetItem setReused(Boolean reused) {
        this.reused = reused;
        return this;
    }
    public Boolean getReused() {
        return this.reused;
    }

}
