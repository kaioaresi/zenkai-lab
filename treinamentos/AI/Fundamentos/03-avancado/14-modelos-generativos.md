# Modulo 14 - Modelos Generativos

> "De discriminar para criar: modelos que geram novos dados."

---

## 14.1 Modelos Generativos vs Discriminativos

```
Discriminativo: P(y|x) - qual a classe dada a entrada?
  "Esta imagem e um gato ou cachorro?"

Generativo: P(x) ou P(x|y) - como os dados sao gerados?
  "Gere uma imagem de gato"
```

| Tipo | Objetivo | Exemplos |
|------|----------|---------|
| **Discriminativo** | Separar classes | Logistic Regression, CNN classifier |
| **Generativo** | Modelar distribuicao dos dados | GANs, VAEs, Diffusion, LLMs |

---

## 14.2 GANs (Generative Adversarial Networks)

### A Ideia: Jogo de Dois Jogadores

```
Gerador (G):     Ruido z -> G(z) -> Imagem falsa
                                       |
Discriminador (D):                     v
                     Imagem real  -> D -> Real ou Falso?
                     Imagem falsa -> D -> Real ou Falso?
```

- **Generator**: aprende a criar imagens realistas a partir de ruido
- **Discriminator**: aprende a distinguir real de falso
- Treino adversarial: G tenta enganar D, D tenta nao ser enganado
- Equilibrio de Nash: G gera imagens indistinguiveis de reais

### Matematicamente
```
min_G max_D  E[log D(x)] + E[log(1 - D(G(z)))]
```

### Evolucao das GANs
| Modelo | Ano | Inovacao |
|--------|-----|---------|
| **GAN** | 2014 | Conceito original |
| **DCGAN** | 2015 | Arquitetura convolucional estavel |
| **WGAN** | 2017 | Wasserstein distance, treino mais estavel |
| **ProGAN** | 2017 | Treino progressivo (resolucao crescente) |
| **StyleGAN** | 2018 | Controle de estilo, faces hiper-realistas |
| **StyleGAN2/3** | 2020-21 | Qualidade SOTA para faces |

### Problemas Classicos
- **Mode collapse**: gerador produz apenas poucas variacoes
- **Training instability**: dificil balancear G e D
- **No explicit density**: nao modela P(x) diretamente

> Referencia: Goodfellow et al. (2014) - GANs:
> https://arxiv.org/abs/1406.2661

> Referencia: StyleGAN: https://arxiv.org/abs/1812.04948

---

## 14.3 VAEs (Variational Autoencoders)

### Autoencoders (Base)
```
Input x -> [Encoder] -> Latent z (comprimido) -> [Decoder] -> Reconstrucao x'

Objetivo: x' ≈ x (reconstruir fielmente)
```

### VAE: Autoencoder Probabilistico
- Encoder produz **distribuicao** (media mu e variancia sigma), nao vetor fixo
- Amostra z da distribuicao: z = mu + sigma * epsilon (epsilon ~ N(0,1))
- Reparameterization trick: permite backpropagation atraves da amostragem

```
Loss = Reconstrucao (quao bem reconstruiu) + KL Divergence (quao proximo de N(0,1))
```

### Vantagens vs GANs
| VAE | GAN |
|-----|-----|
| Treino estavel | Treino instavel |
| Espaco latente suave (interpolacao) | Espaco latente nao estruturado |
| Modela P(x) explicitamente | Nao modela P(x) |
| Imagens levemente borradas | Imagens mais nitidas |

> Referencia: Kingma & Welling (2013) - VAE:
> https://arxiv.org/abs/1312.6114

> Tutorial visual: https://lilianweng.github.io/posts/2018-08-12-vae/

---

## 14.4 Diffusion Models - O Estado da Arte

### A Grande Ideia
```
Forward process (destruir):  imagem limpa -> adicionar ruido -> ... -> ruido puro
Reverse process (criar):     ruido puro -> remover ruido -> ... -> imagem limpa

Treino: ensinar rede neural a REMOVER ruido em cada passo
Geracao: comecar com ruido puro, aplicar denoising iterativo
```

```
Forward (fixo):
  x0 (imagem) -> x1 -> x2 -> ... -> xT (ruido gaussiano)

Reverse (aprendido por rede neural, tipicamente U-Net):
  xT (ruido) -> xT-1 -> xT-2 -> ... -> x0 (imagem gerada)
```

### Por que Dominam
1. **Qualidade superior**: superam GANs em fidelidade e diversidade
2. **Treino estavel**: objetivo simples (prever ruido), sem adversarial
3. **Controlabilidade**: text conditioning, inpainting, editing
4. **Teoria solida**: baseados em processos estocasticos bem estudados

### Modelos Principais
| Modelo | Organizacao | Destaque |
|--------|-------------|----------|
| **DALL-E 2/3** | OpenAI | Text-to-image, alta qualidade |
| **Stable Diffusion** | Stability AI | Open source, comunidade massiva |
| **Midjourney** | Midjourney | Estetica artistica |
| **Imagen** | Google | Alta fidelidade, text alignment |
| **Flux** | Black Forest Labs | Ultimo SOTA open source |

### Latent Diffusion (Stable Diffusion)
```
Texto -> [CLIP Text Encoder] -> text embeddings
                                      |
Ruido -> [U-Net Denoiser] <----------+ (text conditioning)
              |
         Latent space (comprimido)
              |
         [VAE Decoder] -> Imagem final
```

- Diffusion no **espaco latente** (nao no espaco de pixels)
- Muito mais eficiente: opera em latent space comprimido ~8x em cada dimensao (ex: 512x512 pixels -> 64x64 latent, ~64x menos pixels)

> Referencia: Ho et al. (2020) - DDPM:
> https://arxiv.org/abs/2006.11239

> Referencia: Rombach et al. (2022) - Latent Diffusion / Stable Diffusion:
> https://arxiv.org/abs/2112.10752

> Tutorial visual: https://lilianweng.github.io/posts/2021-07-11-diffusion-models/

---

## 14.5 Modelos Multimodais

Modelos que processam e geram **multiplas modalidades** (texto, imagem, audio, video).

### CLIP (Contrastive Language-Image Pre-training)
```
Imagem -> [Image Encoder] -> embedding_img  ]
                                             } -> maximizar similaridade
Texto  -> [Text Encoder]  -> embedding_txt  ]     de pares corretos
```
- Treina em 400M pares (imagem, texto) da web
- Zero-shot classification: compara imagem com descricoes de classes
- Base para condicionamento texto->imagem em Diffusion Models
- Paper: https://arxiv.org/abs/2103.00020

### GPT-4V / Claude Vision / Gemini
- LLMs que tambem processam imagens como input
- Imagem -> patch embeddings -> mesma sequencia dos tokens de texto
- Capacidades: descrever imagens, OCR, raciocinio visual, diagramas

### Modelos de Video
- **Sora** (OpenAI): geracao de video a partir de texto
- **Runway Gen-2/3**: edicao e geracao de video
- Desafio: consistencia temporal (objetos devem persistir entre frames)

### Modelos de Audio
- **Whisper** (OpenAI): speech-to-text SOTA
  - Paper: https://arxiv.org/abs/2212.04356
- **MusicLM** (Google): geracao de musica a partir de texto
- **Bark**: text-to-speech com emocao e efeitos sonoros

---

## 14.6 Geracao Controlada

| Tecnica | O que faz | Exemplo |
|---------|-----------|---------|
| **Text conditioning** | Guia geracao por texto | "um gato astronauta" |
| **ControlNet** | Guia por esqueleto/borda/mapa | Pose -> imagem |
| **Inpainting** | Preencher regiao removida | Remover objeto de foto |
| **Outpainting** | Expandir imagem alem das bordas | Estender paisagem |
| **Image-to-image** | Transformar uma imagem em outra | Sketch -> foto |
| **Style transfer** | Aplicar estilo de uma imagem em outra | Foto no estilo Van Gogh |
| **Super-resolution** | Aumentar resolucao | 256px -> 2048px |

---

## Referencias Oficiais do Modulo

1. Goodfellow (2014) - GANs: https://arxiv.org/abs/1406.2661
2. Kingma & Welling (2013) - VAE: https://arxiv.org/abs/1312.6114
3. Ho et al. (2020) - DDPM (Diffusion): https://arxiv.org/abs/2006.11239
4. Rombach et al. (2022) - Latent Diffusion: https://arxiv.org/abs/2112.10752
5. Radford et al. (2021) - CLIP: https://arxiv.org/abs/2103.00020
6. Lilian Weng - Diffusion Models: https://lilianweng.github.io/posts/2021-07-11-diffusion-models/
7. Lilian Weng - VAE: https://lilianweng.github.io/posts/2018-08-12-vae/
8. Hugging Face Diffusers: https://huggingface.co/docs/diffusers/

---

## Exercicios Teoricos

**ET-01**: Explique o "jogo" entre Generator e Discriminator em GANs. O que e mode collapse e por que acontece?

**ET-02**: Qual a diferenca fundamental entre GANs e VAEs? Por que VAEs produzem imagens mais borradas?

**ET-03**: Explique o processo de diffusion em termos simples. Por que o forward process e fixo e o reverse e aprendido?

**ET-04**: O que e CLIP e por que e importante para modelos text-to-image? Como ele conecta texto e imagem?

**ET-05**: Compare Stable Diffusion, DALL-E e Midjourney em termos de arquitetura e acessibilidade.

---

## Exercicios Praticos

**EP-01 - GAN para MNIST**:
```python
import torch
import torch.nn as nn

# 1. Implemente Generator e Discriminator simples (MLPs)
# 2. Treine GAN adversarial no MNIST
# 3. Gere imagens a cada 10 epochs - observe a evolucao
# 4. Plote a loss do G e D ao longo do treino
# 5. O treino estabilizou ou colapsou?
```

**EP-02 - VAE para MNIST**:
```python
# 1. Implemente Encoder (input -> mu, sigma) e Decoder
# 2. Implemente reparameterization trick
# 3. Loss = MSE reconstrucao + KL divergence
# 4. Treine e gere imagens novas
# 5. Interpole no espaco latente entre dois digitos
# 6. Compare qualidade com GAN do EP-01
```

**EP-03 - Stable Diffusion**:
```python
from diffusers import StableDiffusionPipeline

# 1. Carregue Stable Diffusion (stabilityai/stable-diffusion-2-1)
# 2. Gere imagens a partir de 5 prompts diferentes
# 3. Experimente: guidance_scale (1, 5, 10, 20) - como muda?
# 4. Experimente: num_inference_steps (10, 25, 50) - qualidade vs velocidade
# 5. Use negative prompt para evitar artefatos
```

**EP-04 - ControlNet**:
```python
from diffusers import ControlNetModel, StableDiffusionControlNetPipeline

# 1. Use ControlNet com condicao de borda (Canny)
# 2. Extraia bordas de uma foto
# 3. Gere variacao da foto usando as bordas como guia
# 4. Compare com geracao sem ControlNet
```

**EP-05 - Multimodal**:
```python
from transformers import CLIPProcessor, CLIPModel

# 1. Carregue CLIP (openai/clip-vit-base-patch32)
# 2. Zero-shot classification:
#    - 10 imagens de categorias diferentes
#    - 10 descricoes textuais
#    - Calcule similaridade imagem-texto
# 3. CLIP classifica corretamente sem treino?
# 4. Teste com descricoes ambiguas ou criativas
```
