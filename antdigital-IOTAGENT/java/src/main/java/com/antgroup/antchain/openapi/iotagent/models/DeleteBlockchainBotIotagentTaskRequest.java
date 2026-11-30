// This file is auto-generated, don't edit it. Thanks.
package com.antgroup.antchain.openapi.iotagent.models;

import com.aliyun.tea.*;

public class DeleteBlockchainBotIotagentTaskRequest extends TeaModel {
    // OAuth模式下的授权token
    @NameInMap("auth_token")
    public String authToken;

    @NameInMap("product_instance_id")
    public String productInstanceId;

    // 任务 ID（对话轨迹或 task.list 获取）
    @NameInMap("task_id")
    @Validation(required = true)
    public String taskId;

    public static DeleteBlockchainBotIotagentTaskRequest build(java.util.Map<String, ?> map) throws Exception {
        DeleteBlockchainBotIotagentTaskRequest self = new DeleteBlockchainBotIotagentTaskRequest();
        return TeaModel.build(map, self);
    }

    public DeleteBlockchainBotIotagentTaskRequest setAuthToken(String authToken) {
        this.authToken = authToken;
        return this;
    }
    public String getAuthToken() {
        return this.authToken;
    }

    public DeleteBlockchainBotIotagentTaskRequest setProductInstanceId(String productInstanceId) {
        this.productInstanceId = productInstanceId;
        return this;
    }
    public String getProductInstanceId() {
        return this.productInstanceId;
    }

    public DeleteBlockchainBotIotagentTaskRequest setTaskId(String taskId) {
        this.taskId = taskId;
        return this;
    }
    public String getTaskId() {
        return this.taskId;
    }

}
