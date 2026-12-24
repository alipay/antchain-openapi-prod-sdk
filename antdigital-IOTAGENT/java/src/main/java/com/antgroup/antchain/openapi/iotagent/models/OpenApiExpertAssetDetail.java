// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class OpenApiExpertAssetDetail extends TeaModel {
    // 资产名称
    /**
     * <strong>example:</strong>
     * <p>英语练习助手</p>
     */
    @NameInMap("name")
    @Validation(required = true)
    public String name;

    // 资产描述
    /**
     * <strong>example:</strong>
     * <p>面向英语口语练习的技能</p>
     */
    @NameInMap("description")
    @Validation(required = true)
    public String description;

    public static OpenApiExpertAssetDetail build(java.util.Map<String, ?> map) throws Exception {
        OpenApiExpertAssetDetail self = new OpenApiExpertAssetDetail();
        return TeaModel.build(map, self);
    }

    public OpenApiExpertAssetDetail setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public OpenApiExpertAssetDetail setDescription(String description) {
        this.description = description;
        return this;
    }
    public String getDescription() {
        return this.description;
    }

}
