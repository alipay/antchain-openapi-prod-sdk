// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.marketing.models;

import com.aliyun.tea.*;

public class DiscountSpecValueVO extends TeaModel {
    // 商品定价规格的条件编码，例如 MODEL、PROVIDER
    /**
     * <strong>example:</strong>
     * <p>MODEL</p>
     */
    @NameInMap("key")
    @Validation(required = true)
    public String key;

    // 本次查询的规格取值编码，例如 qwen3.7、default。使用商品配置中的原始编码，按字符串精确匹配。
    /**
     * <strong>example:</strong>
     * <p>qwen3.7</p>
     */
    @NameInMap("value")
    @Validation(required = true)
    public String value;

    public static DiscountSpecValueVO build(java.util.Map<String, ?> map) throws Exception {
        DiscountSpecValueVO self = new DiscountSpecValueVO();
        return TeaModel.build(map, self);
    }

    public DiscountSpecValueVO setKey(String key) {
        this.key = key;
        return this;
    }
    public String getKey() {
        return this.key;
    }

    public DiscountSpecValueVO setValue(String value) {
        this.value = value;
        return this;
    }
    public String getValue() {
        return this.value;
    }

}
