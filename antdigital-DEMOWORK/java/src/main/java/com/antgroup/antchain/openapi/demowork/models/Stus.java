// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.demowork.models;

import com.aliyun.tea.*;

public class Stus extends TeaModel {
    // 名字
    /**
     * <strong>example:</strong>
     * <p>567</p>
     */
    @NameInMap("name")
    @Validation(required = true)
    public String name;

    // 学号
    /**
     * <strong>example:</strong>
     * <p>0988</p>
     */
    @NameInMap("no")
    public String no;

    public static Stus build(java.util.Map<String, ?> map) throws Exception {
        Stus self = new Stus();
        return TeaModel.build(map, self);
    }

    public Stus setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public Stus setNo(String no) {
        this.no = no;
        return this;
    }
    public String getNo() {
        return this.no;
    }

}
