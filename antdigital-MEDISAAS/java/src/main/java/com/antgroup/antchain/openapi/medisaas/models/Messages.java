// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.medisaas.models;

import com.aliyun.tea.*;

public class Messages extends TeaModel {
    // system / user / assistant
    /**
     * <strong>example:</strong>
     * <p>user</p>
     */
    @NameInMap("role")
    @Validation(required = true)
    public String role;

    // 消息内容
    /**
     * <strong>example:</strong>
     * <p>你好</p>
     */
    @NameInMap("content")
    @Validation(required = true)
    public String content;

    public static Messages build(java.util.Map<String, ?> map) throws Exception {
        Messages self = new Messages();
        return TeaModel.build(map, self);
    }

    public Messages setRole(String role) {
        this.role = role;
        return this;
    }
    public String getRole() {
        return this.role;
    }

    public Messages setContent(String content) {
        this.content = content;
        return this;
    }
    public String getContent() {
        return this.content;
    }

}
