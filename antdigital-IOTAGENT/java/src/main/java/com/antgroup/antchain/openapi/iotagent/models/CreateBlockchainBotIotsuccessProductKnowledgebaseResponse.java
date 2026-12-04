// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class CreateBlockchainBotIotsuccessProductKnowledgebaseResponse extends TeaModel {
    // 请求唯一ID，用于链路跟踪和问题排查
    @NameInMap("req_msg_id")
    public String reqMsgId;

    // 结果码，一般OK表示调用成功
    @NameInMap("result_code")
    public String resultCode;

    // 异常信息的文本描述
    @NameInMap("result_msg")
    public String resultMsg;

    @NameInMap("kb_id")
    @Validation(required = true)
    public String kbId;

    // 映射kbName
    @NameInMap("name")
    @Validation(required = true)
    public String name;

    // 映射kbDescription
    @NameInMap("description")
    public String description;

    // 枚举:OFFICIAL,CUSTOM
    @NameInMap("provider")
    @Validation(required = true)
    public String provider;

    @NameInMap("enable")
    @Validation(required = true)
    public Boolean enable;

    // 映射docCount
    @NameInMap("content_count")
    @Validation(required = true)
    public Long contentCount;

    @NameInMap("paragraph_count")
    @Validation(required = true)
    public Long paragraphCount;

    // 沿现有关联查询聚合；不新增版本账本
    @NameInMap("associated_product_keys")
    @Validation(required = true)
    public java.util.List<String> associatedProductKeys;

    // 归属实例ID（按实例创建的知识库）；租户范围库为 null
    @NameInMap("instance_id")
    public String instanceId;

    public static CreateBlockchainBotIotsuccessProductKnowledgebaseResponse build(java.util.Map<String, ?> map) throws Exception {
        CreateBlockchainBotIotsuccessProductKnowledgebaseResponse self = new CreateBlockchainBotIotsuccessProductKnowledgebaseResponse();
        return TeaModel.build(map, self);
    }

    public CreateBlockchainBotIotsuccessProductKnowledgebaseResponse setReqMsgId(String reqMsgId) {
        this.reqMsgId = reqMsgId;
        return this;
    }
    public String getReqMsgId() {
        return this.reqMsgId;
    }

    public CreateBlockchainBotIotsuccessProductKnowledgebaseResponse setResultCode(String resultCode) {
        this.resultCode = resultCode;
        return this;
    }
    public String getResultCode() {
        return this.resultCode;
    }

    public CreateBlockchainBotIotsuccessProductKnowledgebaseResponse setResultMsg(String resultMsg) {
        this.resultMsg = resultMsg;
        return this;
    }
    public String getResultMsg() {
        return this.resultMsg;
    }

    public CreateBlockchainBotIotsuccessProductKnowledgebaseResponse setKbId(String kbId) {
        this.kbId = kbId;
        return this;
    }
    public String getKbId() {
        return this.kbId;
    }

    public CreateBlockchainBotIotsuccessProductKnowledgebaseResponse setName(String name) {
        this.name = name;
        return this;
    }
    public String getName() {
        return this.name;
    }

    public CreateBlockchainBotIotsuccessProductKnowledgebaseResponse setDescription(String description) {
        this.description = description;
        return this;
    }
    public String getDescription() {
        return this.description;
    }

    public CreateBlockchainBotIotsuccessProductKnowledgebaseResponse setProvider(String provider) {
        this.provider = provider;
        return this;
    }
    public String getProvider() {
        return this.provider;
    }

    public CreateBlockchainBotIotsuccessProductKnowledgebaseResponse setEnable(Boolean enable) {
        this.enable = enable;
        return this;
    }
    public Boolean getEnable() {
        return this.enable;
    }

    public CreateBlockchainBotIotsuccessProductKnowledgebaseResponse setContentCount(Long contentCount) {
        this.contentCount = contentCount;
        return this;
    }
    public Long getContentCount() {
        return this.contentCount;
    }

    public CreateBlockchainBotIotsuccessProductKnowledgebaseResponse setParagraphCount(Long paragraphCount) {
        this.paragraphCount = paragraphCount;
        return this;
    }
    public Long getParagraphCount() {
        return this.paragraphCount;
    }

    public CreateBlockchainBotIotsuccessProductKnowledgebaseResponse setAssociatedProductKeys(java.util.List<String> associatedProductKeys) {
        this.associatedProductKeys = associatedProductKeys;
        return this;
    }
    public java.util.List<String> getAssociatedProductKeys() {
        return this.associatedProductKeys;
    }

    public CreateBlockchainBotIotsuccessProductKnowledgebaseResponse setInstanceId(String instanceId) {
        this.instanceId = instanceId;
        return this;
    }
    public String getInstanceId() {
        return this.instanceId;
    }

}
