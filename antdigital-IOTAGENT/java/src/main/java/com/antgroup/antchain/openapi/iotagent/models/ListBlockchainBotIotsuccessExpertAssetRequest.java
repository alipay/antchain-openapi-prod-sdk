// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class ListBlockchainBotIotsuccessExpertAssetRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 云实例ID，认证租户内归属校验
    @NameInMap("instance_id")
    @Validation(required = true)
    public String instanceId;

    // 资产类型：SKILL/MCP
    @NameInMap("type")
    @Validation(required = true)
    public String type;

    // 页码，从1开始
    @NameInMap("page_num")
    public Long pageNum;

    // 每页条数，上限100
    @NameInMap("page_size")
    public Long pageSize;

    // 名称或说明关键字
    @NameInMap("keyword")
    public String keyword;

    public static ListBlockchainBotIotsuccessExpertAssetRequest build(java.util.Map<String, ?> map) throws Exception {
        ListBlockchainBotIotsuccessExpertAssetRequest self = new ListBlockchainBotIotsuccessExpertAssetRequest();
        return TeaModel.build(map, self);
    }

    public ListBlockchainBotIotsuccessExpertAssetRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public ListBlockchainBotIotsuccessExpertAssetRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public ListBlockchainBotIotsuccessExpertAssetRequest setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

    public ListBlockchainBotIotsuccessExpertAssetRequest setType(String type) {
        this.type = type;
        return this;
    }
    public String getType() {
        return this.type;
    }

    public ListBlockchainBotIotsuccessExpertAssetRequest setPageNum(Long pageNum) {
        this.pageNum = pageNum;
        return this;
    }
    public Long getPageNum() {
        return this.pageNum;
    }

    public ListBlockchainBotIotsuccessExpertAssetRequest setPageSize(Long pageSize) {
        this.pageSize = pageSize;
        return this;
    }
    public Long getPageSize() {
        return this.pageSize;
    }

    public ListBlockchainBotIotsuccessExpertAssetRequest setKeyword(String keyword) {
        this.keyword = keyword;
        return this;
    }
    public String getKeyword() {
        return this.keyword;
    }

}
